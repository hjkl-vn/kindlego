package render

import (
	"embed"
	"fmt"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

//go:embed fonts/*.ttf
var fontFiles embed.FS

type Weight string

const (
	Regular  Weight = "Regular"
	Medium   Weight = "Medium"
	SemiBold Weight = "SemiBold"
	Bold     Weight = "Bold"
)

type faceKey struct {
	weight          Weight
	sizeSuperPixels float64
}

var (
	parseMutex  sync.Mutex
	parsedFonts = map[Weight]*opentype.Font{}
)

func parsedFont(weight Weight) *opentype.Font {
	parseMutex.Lock()
	defer parseMutex.Unlock()

	if parsed, ok := parsedFonts[weight]; ok {
		return parsed
	}
	data, err := fontFiles.ReadFile(fmt.Sprintf("fonts/Inter-%s.ttf", weight))
	if err != nil {
		panic(fmt.Sprintf("render: font %s: %v", weight, err))
	}
	parsed, err := opentype.Parse(data)
	if err != nil {
		panic(fmt.Sprintf("render: font %s: %v", weight, err))
	}
	parsedFonts[weight] = parsed
	return parsed
}

// Face returns Inter at the given em size in screen pixels, scaled for the
// supersampled canvas. Like the prototype, the scaled size is truncated to
// whole pixels. Faces hold scratch buffers, so each canvas keeps its own
// and screens can render on separate goroutines.
func (c *Canvas) Face(weight Weight, sizePixels float64) font.Face {
	key := faceKey{weight, float64(int(sizePixels * supersample))}
	if face, ok := c.faces[key]; ok {
		return face
	}

	face, err := opentype.NewFace(parsedFont(weight), &opentype.FaceOptions{
		Size:    key.sizeSuperPixels,
		DPI:     72,
		Hinting: font.HintingNone,
	})
	if err != nil {
		panic(fmt.Sprintf("render: font %s at %v px: %v", weight, key.sizeSuperPixels, err))
	}
	c.faces[key] = face
	return face
}
