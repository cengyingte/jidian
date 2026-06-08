package main

import (
	"image"
	"image/color"
	"snpack/gcv"
)

func main() {

	mat := gcv.IMRead("./1.jpg", gcv.IMReadUnchanged)
	defer mat.Close()

	freeType := gcv.NewFreeType2()
	defer freeType.Close()
	freeType.LoadFontData("./simsun.ttc", 0)

	freeType.PutText(&mat, "你好",
		// image.Pt(10, 150), 32, color.RGBA{0xff, 0x00, 0x00, 0xff}, 1, gcv.LineAA, true)
		image.Pt(10, 150), 40, color.RGBA{0xff, 0x00, 0x00, 0xff}, 2, gcv.LineAA, true)

	gcv.IMWrite("2.jpg", mat)

	select {}
}
