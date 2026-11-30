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
	fontsMutex  sync.Mutex
	parsedFonts = map[Weight]*opentype.Font{}
	cachedFaces = map[faceKey]font.Face{}
)

// fontFace returns Inter at the given em size in screen pixels, scaled for
// the supersampled canvas. Like the prototype, the scaled size is truncated
// to whole pixels.
func fontFace(weight Weight, sizePixels float64) font.Face {
	fontsMutex.Lock()
	defer fontsMutex.Unlock()

	key := faceKey{weight, float64(int(sizePixels * supersample))}
	if face, ok := cachedFaces[key]; ok {
		return face
	}

	parsed, ok := parsedFonts[weight]
	if !ok {
		data, err := fontFiles.ReadFile(fmt.Sprintf("fonts/Inter-%s.ttf", weight))
		if err != nil {
			panic(fmt.Sprintf("render: font %s: %v", weight, err))
		}
		parsed, err = opentype.Parse(data)
		if err != nil {
			panic(fmt.Sprintf("render: font %s: %v", weight, err))
		}
		parsedFonts[weight] = parsed
	}

	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{
		Size:    key.sizeSuperPixels,
		DPI:     72,
		Hinting: font.HintingNone,
	})
	if err != nil {
		panic(fmt.Sprintf("render: font %s at %v px: %v", weight, key.sizeSuperPixels, err))
	}
	cachedFaces[key] = face
	return face
}
