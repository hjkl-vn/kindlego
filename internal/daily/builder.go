// Package daily builds one day of screens into its own folder and makes it
// live by swapping the days/current symlink.
package daily

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"hjkl.vn/kindlego/internal/build"
	"hjkl.vn/kindlego/internal/kifu"
	"hjkl.vn/kindlego/internal/render"
	"hjkl.vn/kindlego/internal/schedule"
	"hjkl.vn/kindlego/internal/tsumego"
)

const (
	CurrentLink  = "current"
	ManifestName = "manifest.json"
)

type Manifest struct {
	Date     string            `json:"date"`
	BuiltAt  time.Time         `json:"built_at"`
	Problems []string          `json:"problems"`
	Game     GameInfo          `json:"game"`
	Files    map[string]string `json:"files"` // file name -> SHA-256 hex
}

type GameInfo struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Black  string `json:"black"`
	White  string `json:"white"`
	Result string `json:"result"`
	Moves  int    `json:"moves"`
	Chunks []int  `json:"chunks"`
	OGSID  int64  `json:"ogs_id,omitempty"`
}

// screen is one PNG to render; draw is called on a worker goroutine.
type screen struct {
	name string
	draw func() image.Image
}

type Builder struct {
	dataDir      string
	log          *slog.Logger
	now          func() time.Time
	renderers    int
	weekendGames WeekendGames
	buildMutex   sync.Mutex
	prepareSetup func(date time.Time) ([]screen, Manifest, error)
}

// NewBuilder returns a builder; weekendGames may be nil to always use the
// pro library.
func NewBuilder(dataDir string, log *slog.Logger, weekendGames WeekendGames) *Builder {
	builder := &Builder{
		dataDir:      dataDir,
		log:          log,
		now:          time.Now,
		renderers:    min(runtime.NumCPU(), 4),
		weekendGames: weekendGames,
	}
	builder.prepareSetup = builder.prepare
	return builder
}

func (b *Builder) daysDir() string { return filepath.Join(b.dataDir, "days") }

func (b *Builder) dayFolderExists(folderName string) bool {
	_, err := os.Lstat(filepath.Join(b.daysDir(), folderName))
	return err == nil
}

// Build renders date's screens and makes them live. date carries the
// display time zone, which also names the day folder. Builds run one at a
// time; on any error, a panic included, the previously live day stays in
// place.
func (b *Builder) Build(date time.Time) (built Manifest, err error) {
	b.buildMutex.Lock()
	defer b.buildMutex.Unlock()
	defer func() {
		if recovered := recover(); recovered != nil {
			built, err = Manifest{}, fmt.Errorf("daily: build %s panicked: %v", date.Format(time.DateOnly), recovered)
		}
	}()

	started := b.now().In(date.Location())
	screens, manifest, err := b.prepareSetup(date)
	if err != nil {
		return Manifest{}, fmt.Errorf("daily: prepare %s: %w", date.Format(time.DateOnly), err)
	}
	manifest.Date = date.Format(time.DateOnly)
	manifest.BuiltAt = started

	folderName := fmt.Sprintf("%s_%s", manifest.Date, started.Format("150405"))
	for suffix := 2; b.dayFolderExists(folderName); suffix++ {
		folderName = fmt.Sprintf("%s_%s-%d", manifest.Date, started.Format("150405"), suffix)
	}
	if err := b.writeDay(folderName, screens, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("daily: build %s: %w", manifest.Date, err)
	}
	if manifest.Game.OGSID != 0 {
		if err := b.recordShownGame(manifest.Game.OGSID, manifest.Date); err != nil {
			b.log.Error("recording shown OGS game; it may be shown again", "game", manifest.Game.OGSID, "err", err)
		}
	}
	b.log.Info("day built", "date", manifest.Date, "folder", folderName,
		"game", manifest.Game.ID, "screens", len(manifest.Files), "took", b.now().Sub(started).Round(time.Millisecond))
	return manifest, nil
}

func (b *Builder) writeDay(folderName string, screens []screen, manifest *Manifest) error {
	if err := os.MkdirAll(b.daysDir(), 0o755); err != nil {
		return err
	}
	partialDir := filepath.Join(b.daysDir(), folderName+".partial")
	if err := os.RemoveAll(partialDir); err != nil {
		return err
	}
	if err := os.Mkdir(partialDir, 0o755); err != nil {
		return err
	}

	hashes, err := b.renderAll(partialDir, screens)
	if err != nil {
		os.RemoveAll(partialDir)
		return err
	}
	manifest.Files = hashes

	manifestJSON, err := json.MarshalIndent(manifest, "", "  ")
	if err == nil {
		err = os.WriteFile(filepath.Join(partialDir, ManifestName), manifestJSON, 0o644)
	}
	if err == nil {
		err = os.Rename(partialDir, filepath.Join(b.daysDir(), folderName))
	}
	if err != nil {
		os.RemoveAll(partialDir)
		return err
	}

	if err := b.swapCurrent(folderName); err != nil {
		os.RemoveAll(filepath.Join(b.daysDir(), folderName))
		return err
	}
	b.removeOldDays(folderName)
	return nil
}

func (b *Builder) renderAll(dir string, screens []screen) (map[string]string, error) {
	type result struct {
		name, hash string
		err        error
	}
	jobs := make(chan screen)
	results := make(chan result)

	var workers sync.WaitGroup
	for range max(b.renderers, 1) {
		workers.Go(func() {
			for job := range jobs {
				hash, err := drawAndWrite(filepath.Join(dir, job.name), job.draw)
				results <- result{job.name, hash, err}
			}
		})
	}
	go func() {
		for _, job := range screens {
			jobs <- job
		}
		close(jobs)
		workers.Wait()
		close(results)
	}()

	hashes := map[string]string{}
	var errs []error
	for result := range results {
		if result.err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", result.name, result.err))
			continue
		}
		hashes[result.name] = result.hash
	}
	return hashes, errors.Join(errs...)
}

// drawAndWrite turns a panic in draw into an error: it runs on a worker
// goroutine, where an unrecovered panic would stop the whole server.
func drawAndWrite(path string, draw func() image.Image) (hash string, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("render panicked: %v", recovered)
		}
	}()
	return writePNG(path, draw())
}

func writePNG(path string, img image.Image) (string, error) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, encoded.Bytes(), 0o644); err != nil {
		return "", err
	}
	sum := sha256.Sum256(encoded.Bytes())
	return hex.EncodeToString(sum[:]), nil
}

// swapCurrent points days/current at folderName in one rename, so readers
// see either the old day or the new one, never a mix.
func (b *Builder) swapCurrent(folderName string) error {
	temporaryLink := filepath.Join(b.daysDir(), CurrentLink+".new")
	os.Remove(temporaryLink)
	if err := os.Symlink(folderName, temporaryLink); err != nil {
		return err
	}
	return os.Rename(temporaryLink, filepath.Join(b.daysDir(), CurrentLink))
}

func (b *Builder) removeOldDays(keep string) {
	entries, err := os.ReadDir(b.daysDir())
	if err != nil {
		b.log.Warn("listing days", "err", err)
		return
	}
	for _, entry := range entries {
		if name := entry.Name(); name != keep && name != CurrentLink {
			if err := os.RemoveAll(filepath.Join(b.daysDir(), name)); err != nil {
				b.log.Warn("removing old day", "folder", name, "err", err)
			}
		}
	}
}

// ReadCurrentManifest returns the live day's manifest.
func ReadCurrentManifest(dataDir string) (Manifest, error) {
	return ReadManifest(filepath.Join(dataDir, "days", CurrentLink))
}

// ReadManifest returns the manifest of the day folder dayDir.
func ReadManifest(dayDir string) (Manifest, error) {
	data, err := os.ReadFile(filepath.Join(dayDir, ManifestName))
	if err != nil {
		return Manifest{}, err
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("daily: %s: %w", ManifestName, err)
	}
	return manifest, nil
}

// prepare loads date's content and returns the screens to render.
func (b *Builder) prepare(date time.Time) ([]screen, Manifest, error) {
	problemPanels, solutionPanels, day, err := b.tsumegoPanels(date)
	if err != nil {
		return nil, Manifest{}, err
	}
	game, gameInfo, err := b.replayGame(date)
	if err != nil {
		return nil, Manifest{}, err
	}
	chunks, err := schedule.ReplayChunks(len(game.Moves), date)
	if err != nil {
		return nil, Manifest{}, err
	}
	gameInfo.Chunks = chunks

	screens := []screen{
		{"problem.png", func() image.Image { return render.DrawProblemPage(problemPanels, day.LineSpacingPixels) }},
		{"solution.png", func() image.Image { return render.DrawProblemPage(solutionPanels, day.LineSpacingPixels) }},
	}
	for frameIndex := range chunks {
		frame, err := build.ReplayFrame(game, chunks, frameIndex)
		if err != nil {
			return nil, Manifest{}, err
		}
		screens = append(screens, screen{
			fmt.Sprintf("replay_%02d.png", frameIndex),
			func() image.Image { return render.DrawReplayFrame(frame) },
		})
	}

	return screens, Manifest{Problems: day.Problems, Game: gameInfo}, nil
}

func (b *Builder) tsumegoPanels(date time.Time) (problems, solutions []render.Problem, day tsumego.Day, err error) {
	libraryDir := filepath.Join(b.dataDir, "tsumego")
	manifest, err := tsumego.LoadManifest(filepath.Join(libraryDir, "manifest.json"))
	if err != nil {
		return nil, nil, tsumego.Day{}, err
	}
	days, err := tsumego.LoadSchedule(filepath.Join(libraryDir, "schedule.json"))
	if err != nil {
		return nil, nil, tsumego.Day{}, err
	}

	day = days[tsumego.DayIndex(date, len(days))]
	for _, id := range day.Problems {
		entry, ok := manifest[id]
		if !ok {
			return nil, nil, tsumego.Day{}, fmt.Errorf("problem %s not in manifest", id)
		}
		sgfText, err := os.ReadFile(filepath.Join(libraryDir, "problems", id+".sgf"))
		if err != nil {
			return nil, nil, tsumego.Day{}, err
		}
		problem, err := build.Problem(entry, string(sgfText))
		if err != nil {
			return nil, nil, tsumego.Day{}, err
		}
		solution, err := build.Solution(entry, string(sgfText))
		if err != nil {
			return nil, nil, tsumego.Day{}, err
		}
		problems = append(problems, problem)
		solutions = append(solutions, solution)
	}
	return problems, solutions, day, nil
}

// proGame loads the scheduled library game, moving on to the next index
// when one fails to load.
func (b *Builder) proGame(date time.Time) (*kifu.Game, GameInfo, error) {
	libraryDir := filepath.Join(b.dataDir, "pro_games")
	data, err := os.ReadFile(filepath.Join(libraryDir, "schedule.json"))
	if err != nil {
		return nil, GameInfo{}, err
	}
	var gameSchedule struct {
		Games []string `json:"games"`
	}
	if err := json.Unmarshal(data, &gameSchedule); err != nil {
		return nil, GameInfo{}, fmt.Errorf("pro_games/schedule.json: %w", err)
	}
	if len(gameSchedule.Games) == 0 {
		return nil, GameInfo{}, errors.New("pro_games/schedule.json: no games")
	}

	source := "pro"
	if isWeekend(date) {
		source = "pro-weekend-fallback"
	}
	for _, index := range proGameOrder(date, len(gameSchedule.Games)) {
		id := gameSchedule.Games[index]
		game, err := loadGame(filepath.Join(libraryDir, "games", id+".sgf"))
		if err != nil {
			b.log.Warn("skipping game", "id", id, "err", err)
			continue
		}
		return game, GameInfo{
			ID: id, Source: source,
			Black: game.Black.Name, White: game.White.Name,
			Result: game.Result, Moves: len(game.Moves),
		}, nil
	}
	return nil, GameInfo{}, errors.New("no pro game could be loaded")
}

func loadGame(path string) (*kifu.Game, error) {
	sgfText, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	game, err := kifu.ParseSGF(string(sgfText))
	if err != nil {
		return nil, err
	}
	if len(game.Moves) < schedule.ReplayFrameCount {
		return nil, fmt.Errorf("%d moves: %w", len(game.Moves), schedule.ErrTooFewMoves)
	}
	return game, nil
}
