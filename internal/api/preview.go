package api

import (
	"fmt"
	"html/template"
	"net/http"
	"slices"

	"hjkl.vn/kindlego/internal/schedule"
)

var previewTemplate = template.Must(template.New("preview").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Kindle preview {{.Date}}</title>
<style>
  body { font-family: system-ui, sans-serif; margin: 16px; background: #fff; color: #111; }
  h1 { font-size: 1.3rem; margin: 0 0 4px; }
  p { margin: 0 0 16px; color: #555; }
  .grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 12px; }
  figure { margin: 0; }
  img { width: 100%; height: auto; border: 1px solid #ccc; display: block; }
  figcaption { font-size: 0.8rem; margin-top: 4px; color: #555; }
  .current img { border: 3px solid #111; }
  .current figcaption { color: #111; font-weight: 600; }
</style>
</head>
<body>
<h1>{{.Date}}: {{.Black}} vs {{.White}}</h1>
<p>Built {{.BuiltAt}} · now showing {{.Current}}</p>
<div class="grid">
{{range .Frames}}<figure{{if eq . $.Current}} class="current"{{end}}>
  <a href="/frames/{{.}}"><img src="/frames/{{.}}" alt="{{.}}" loading="lazy"></a>
  <figcaption>{{.}}{{if eq . $.Current}} (now){{end}}</figcaption>
</figure>
{{end}}</div>
</body>
</html>
`))

// preview lists every frame of the live day, for checking from a phone.
func (s *Server) preview(w http.ResponseWriter, r *http.Request) {
	_, manifest, err := s.liveDay()
	if err != nil {
		http.Error(w, "no live day: "+err.Error(), http.StatusServiceUnavailable)
		return
	}

	frames := make([]string, 0, len(manifest.Files))
	for name := range manifest.Files {
		frames = append(frames, name)
	}
	slices.SortFunc(frames, func(a, b string) int { return frameOrder(a) - frameOrder(b) })

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	previewTemplate.Execute(w, map[string]any{
		"Date":    manifest.Date,
		"BuiltAt": manifest.BuiltAt.In(s.loc).Format("2006-01-02 15:04"),
		"Black":   manifest.Game.Black,
		"White":   manifest.Game.White,
		"Current": schedule.ScreenAt(s.now(), s.loc),
		"Frames":  frames,
	})
}

// frameOrder sorts frames in the order the day shows them.
func frameOrder(name string) int {
	switch name {
	case "problem.png":
		return -2
	case "solution.png":
		return 1000
	}
	var frameIndex int
	if _, err := fmt.Sscanf(name, "replay_%02d.png", &frameIndex); err == nil {
		return frameIndex
	}
	return 2000
}
