package render

import "image"

// DrawChargeScreen is shown instead of the scheduled screen when the
// Kindle reports a low battery.
func DrawChargeScreen() *image.Gray {
	canvas := NewCanvas()

	const (
		bodyWidthPixels      = 360
		bodyHeightPixels     = 180
		outlinePixels        = 14
		terminalWidthPixels  = 30
		terminalHeightPixels = 80
		levelWidthPixels     = 48
		gapPixels            = 14
	)
	centreX, centreY := ScreenWidth/2.0, ScreenHeight/2.0-80
	left := centreX - bodyWidthPixels/2
	top := centreY - bodyHeightPixels/2
	right := left + bodyWidthPixels
	bottom := top + bodyHeightPixels

	canvas.Rect(left, top, right, bottom, Ink)
	canvas.Rect(left+outlinePixels, top+outlinePixels, right-outlinePixels, bottom-outlinePixels, Paper)
	canvas.Rect(right, centreY-terminalHeightPixels/2, right+terminalWidthPixels, centreY+terminalHeightPixels/2, Ink)
	levelInset := float64(outlinePixels + gapPixels)
	canvas.Rect(left+levelInset, top+levelInset, left+levelInset+levelWidthPixels, bottom-levelInset, Ink)

	canvas.Text(centreX, bottom+150, "Please charge me", canvas.Face(Bold, 64), Ink, AnchorMiddle)
	canvas.Text(centreX, bottom+240, "The schedule resumes once the battery is at 15% or more.", canvas.Face(Regular, 34), Mid, AnchorMiddle)

	return canvas.Image()
}
