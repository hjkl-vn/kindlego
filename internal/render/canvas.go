package render

import (
	"image"
	"image/color"
	"math"

	"github.com/fogleman/gg"
	"golang.org/x/image/draw"
	"golang.org/x/image/font"
)

const (
	ScreenWidth  = 1072
	ScreenHeight = 1448
	supersample  = 4
	greyLevels   = 16
)

// The four greys used on screen.
const (
	Ink   uint8 = 0
	Mid   uint8 = 102
	Light uint8 = 187
	Paper uint8 = 255
)

type Anchor int

const (
	// AnchorLeftAscender puts the point at the left end of the text, level
	// with the font's ascender (Pillow's "la").
	AnchorLeftAscender Anchor = iota
	// AnchorMiddle centres the text on the point, vertically halfway between
	// ascender and descender (Pillow's "mm").
	AnchorMiddle
	// AnchorLeftMiddle and AnchorRightMiddle are Pillow's "lm" and "rm".
	AnchorLeftMiddle
	AnchorRightMiddle
)

// Canvas draws in screen pixels on a supersampled image; Image downscales it
// for anti-aliasing.
type Canvas struct {
	context *gg.Context
	faces   map[faceKey]font.Face
}

func NewCanvas() *Canvas {
	context := gg.NewContext(ScreenWidth*supersample, ScreenHeight*supersample)
	context.SetColor(color.Gray{Paper})
	context.Clear()
	context.SetLineCap(gg.LineCapButt)
	return &Canvas{context: context, faces: map[faceKey]font.Face{}}
}

func (c *Canvas) Line(x1, y1, x2, y2, widthPixels float64, grey uint8) {
	c.context.SetColor(color.Gray{grey})
	c.context.SetLineWidth(math.Round(widthPixels * supersample))
	c.context.DrawLine(x1*supersample, y1*supersample, x2*supersample, y2*supersample)
	c.context.Stroke()
}

func (c *Canvas) Rect(x1, y1, x2, y2 float64, grey uint8) {
	c.context.SetColor(color.Gray{grey})
	c.context.DrawRectangle(x1*supersample, y1*supersample, (x2-x1)*supersample, (y2-y1)*supersample)
	c.context.Fill()
}

func (c *Canvas) Circle(x, y, radiusPixels float64, grey uint8) {
	c.context.SetColor(color.Gray{grey})
	c.context.DrawCircle(x*supersample, y*supersample, radiusPixels*supersample)
	c.context.Fill()
}

// OutlinedCircle fills a circle and strokes its outline inside the radius,
// like Pillow's ellipse outline.
func (c *Canvas) OutlinedCircle(x, y, radiusPixels float64, fill, outline uint8, outlineWidthPixels float64) {
	c.Circle(x, y, radiusPixels, fill)
	outlineSuperPixels := math.Round(outlineWidthPixels * supersample)
	c.context.SetColor(color.Gray{outline})
	c.context.SetLineWidth(outlineSuperPixels)
	c.context.DrawCircle(x*supersample, y*supersample, radiusPixels*supersample-outlineSuperPixels/2)
	c.context.Stroke()
}

func (c *Canvas) Text(x, y float64, text string, face font.Face, grey uint8, anchor Anchor) {
	metrics := face.Metrics()
	ascentSuperPixels := float64(metrics.Ascent) / 64
	descentSuperPixels := float64(metrics.Descent) / 64

	widthSuperPixels := float64(font.MeasureString(face, text)) / 64
	left, baseline := x*supersample, y*supersample+(ascentSuperPixels-descentSuperPixels)/2
	switch anchor {
	case AnchorLeftAscender:
		baseline = y*supersample + ascentSuperPixels
	case AnchorMiddle:
		left -= widthSuperPixels / 2
	case AnchorRightMiddle:
		left -= widthSuperPixels
	}

	c.context.SetFontFace(face)
	c.context.SetColor(color.Gray{grey})
	c.context.DrawString(text, left, baseline)
}

// TextWidth returns the advance width of text in screen pixels.
func TextWidth(text string, face font.Face) float64 {
	return float64(font.MeasureString(face, text)) / 64 / supersample
}

// Image downscales the canvas to screen size and quantises it to the
// Kindle's grey levels.
func (c *Canvas) Image() *image.Gray {
	screen := image.NewGray(image.Rect(0, 0, ScreenWidth, ScreenHeight))
	draw.CatmullRom.Scale(screen, screen.Bounds(), c.context.Image(), c.context.Image().Bounds(), draw.Src, nil)
	for i, value := range screen.Pix {
		screen.Pix[i] = quantise(value)
	}
	return screen
}

func quantise(value uint8) uint8 {
	const step = 255.0 / (greyLevels - 1)
	return uint8(math.Round(math.Round(float64(value)/step) * step))
}
