// Command sample renders one day's problem and solution pages and one replay
// frame to PNG files, for checking the renderer by eye.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"time"

	"hjkl.vn/kindlego/internal/build"
	"hjkl.vn/kindlego/internal/kifu"
	"hjkl.vn/kindlego/internal/render"
	"hjkl.vn/kindlego/internal/schedule"
	"hjkl.vn/kindlego/internal/tsumego"
)

func main() {
	dataDir := flag.String("data", "data", "data directory with tsumego/ and pro_games/")
	outDir := flag.String("out", ".", "directory for the PNG files")
	displayLocation, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		log.Fatal(err)
	}
	dateText := flag.String("date", time.Now().In(displayLocation).Format(time.DateOnly), "content date, YYYY-MM-DD")
	gameID := flag.String("game", "1af1611bc262", "pro game id in pro_games/games")
	frameIndex := flag.Int("frame", -1, "replay frame 0-65; -1 picks the first frame with notes")
	flag.Parse()

	date, err := time.Parse(time.DateOnly, *dateText)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	for name, makePanel := range map[string]panelBuilder{"problem.png": build.Problem, "solution.png": build.Solution} {
		page, err := tsumegoPage(*dataDir, date, makePanel)
		if err != nil {
			log.Fatal(err)
		}
		writePNG(filepath.Join(*outDir, name), page)
	}

	frame, index, err := replayFrame(*dataDir, *gameID, date, *frameIndex)
	if err != nil {
		log.Fatal(err)
	}
	writePNG(filepath.Join(*outDir, fmt.Sprintf("replay_%02d.png", index)), render.DrawReplayFrame(frame))
}

type panelBuilder func(tsumego.Entry, string) (render.Problem, error)

func tsumegoPage(dataDir string, date time.Time, makePanel panelBuilder) (image.Image, error) {
	libraryDir := filepath.Join(dataDir, "tsumego")
	manifest, err := tsumego.LoadManifest(filepath.Join(libraryDir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	days, err := tsumego.LoadSchedule(filepath.Join(libraryDir, "schedule.json"))
	if err != nil {
		return nil, err
	}

	day := days[tsumego.DayIndex(date, len(days))]
	var problems []render.Problem
	for _, id := range day.Problems {
		sgfText, err := os.ReadFile(filepath.Join(libraryDir, "problems", id+".sgf"))
		if err != nil {
			return nil, err
		}
		problem, err := makePanel(manifest[id], string(sgfText))
		if err != nil {
			return nil, err
		}
		problems = append(problems, problem)
	}
	return render.DrawProblemPage(problems, day.LineSpacingPixels), nil
}

func replayFrame(dataDir, gameID string, date time.Time, frameIndex int) (render.ReplayFrame, int, error) {
	sgfText, err := os.ReadFile(filepath.Join(dataDir, "pro_games", "games", gameID+".sgf"))
	if err != nil {
		return render.ReplayFrame{}, 0, err
	}
	game, err := kifu.ParseSGF(string(sgfText))
	if err != nil {
		return render.ReplayFrame{}, 0, err
	}
	chunks, err := schedule.ReplayChunks(len(game.Moves), date)
	if err != nil {
		return render.ReplayFrame{}, 0, err
	}

	if frameIndex >= 0 {
		frame, err := build.ReplayFrame(game, chunks, frameIndex)
		return frame, frameIndex, err
	}
	for index := range chunks {
		frame, err := build.ReplayFrame(game, chunks, index)
		if err != nil {
			return render.ReplayFrame{}, 0, err
		}
		if len(frame.Notes) > 0 {
			return frame, index, nil
		}
	}
	frame, err := build.ReplayFrame(game, chunks, len(chunks)-1)
	return frame, len(chunks) - 1, err
}

func writePNG(path string, img image.Image) {
	file, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, img); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %s", path)
}
