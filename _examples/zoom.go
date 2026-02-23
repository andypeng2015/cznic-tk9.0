package main

import . "modernc.org/tk9.0"

func main() {
	// A simple inline SVG string (100x100 circle)
	svgData := `<svg width="100" height="100" xmlns="http://www.w3.org/2000/svg">
		<circle cx="50" cy="50" r="45" stroke="blue" stroke-width="5" fill="orange" />
	</svg>`
	
	// 1. Original SVG (should render at default 100x100)
	imgOriginal := NewPhoto(Data(svgData))
	
	// 2. Scaled SVG using the Format option
	// Tk 9.0 supports "-scale" (multiplier) or "-scaleto" (fixed pixel size) for SVGs
	imgScaled := NewPhoto(Data(svgData), Format("svg -scale 0.5"))
	
	// Pack them into the window to verify visually
	Pack(
		Label(Txt("Original SVG (100x100):")),
		Label(Image(imgOriginal)),
		Label(Txt("Scaled SVG via Format (50x50):")),
		Label(Image(imgScaled)),
		Button(Txt("Close"), Command(func() { Destroy(App) })),
		Padx("2m"), Pady("2m"),
	)
	
	App.Wait()
}
