package manage

import (
	"image"
	"snpack/gcv"

	"gitee.com/wulalade/hwpack/lpr/aiApiT"
)

// (x1y2-x1y3+x2y3-x2y1+x3y1-x2y2)
func IsContain(o *aiApiT.Quad, x, y float64) bool {
	var ok bool = false
	ctr := gcv.NewPointVectorFromPoints([]image.Point{
		image.Pt(int(o.A.X), int(o.A.Y)),
		image.Pt(int(o.B.X), int(o.B.Y)),
		image.Pt(int(o.C.X), int(o.C.Y)),
		image.Pt(int(o.D.X), int(o.D.Y)),
	})
	defer ctr.Close()

	pTest := image.Pt(int(x), int(y))
	r := gcv.PointPolygonTest(ctr, pTest, false)
	if r >= 0 {
		ok = true
	}
	return ok
}
