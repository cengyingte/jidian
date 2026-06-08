package task

import (
	"image"
	"math"
	"snpack/gcv"
	"yldetection/user/protocol"
)

// // 和矩形交叉

// type Rectangle struct {
// 	Min, Max mmmm.Area
// }

// type Polygon []mmmm.Area

// func (r Rectangle) ToPolygon() Polygon {
// 	return Polygon{
// 		{r.Min.X, r.Min.Y},
// 		{r.Max.X, r.Min.Y},
// 		{r.Max.X, r.Max.Y},
// 		{r.Min.X, r.Max.Y},
// 	}
// }

// func (p Polygon) GetEdges() []mmmm.Area {
// 	edges := make([]mmmm.Area, len(p))
// 	for i := 0; i < len(p); i++ {
// 		edges[i] = mmmm.Area{
// 			p[(i+1)%len(p)].X - p[i].X,
// 			p[(i+1)%len(p)].Y - p[i].Y,
// 		}
// 	}
// 	return edges
// }

// func perpendicular(p mmmm.Area) mmmm.Area {
// 	return mmmm.Area{-p.Y, p.X}
// }

// func dot(a, b mmmm.Area) float64 {
// 	return a.X*b.X + a.Y*b.Y
// }

// func project(axis mmmm.Area, points []mmmm.Area) (min, max float64) {
// 	min = math.Inf(1)
// 	max = math.Inf(-1)
// 	for _, p := range points {
// 		projection := dot(axis, p)
// 		if projection < min {
// 			min = projection
// 		}
// 		if projection > max {
// 			max = projection
// 		}
// 	}
// 	return
// }

// func overlap(min1, max1, min2, max2 float64) bool {
// 	return !(min1 > max2 || min2 > max1)
// }

// func IsIntersecting(rect Rectangle, poly Polygon) bool {
// 	rectPoly := rect.ToPolygon()
// 	axes := append(rectPoly.GetEdges(), poly.GetEdges()...)

// 	for _, axis := range axes {
// 		perpAxis := perpendicular(axis)
// 		rectMin, rectMax := project(perpAxis, rectPoly)
// 		polyMin, polyMax := project(perpAxis, poly)

// 		if !overlap(rectMin, rectMax, polyMin, polyMax) {
// 			return false
// 		}
// 	}

// 	return true
// }

func isContain(x1, y1, x2, y2, x, y float64) bool {
	var ok bool = false
	ctr := gcv.NewPointVectorFromPoints([]image.Point{
		image.Pt(int(x1), int(y1)),
		image.Pt(int(x2), int(y1)),
		image.Pt(int(x1), int(y2)),
		image.Pt(int(x2), int(y2)),
	})
	defer ctr.Close()

	pTest := image.Pt(int(x), int(y))
	r := gcv.PointPolygonTest(ctr, pTest, false)
	if r >= 0 {
		ok = true
	}
	return ok
}

func areSegmentsIntersecting(x1, y1, x2, y2, x3, y3, x4, y4 float64) bool {
	// 计算向量
	dx1 := x2 - x1
	dy1 := y2 - y1
	dx2 := x4 - x3
	dy2 := y4 - y3

	// 计算叉乘
	cross1 := dx1*(y3-y1) - dy1*(x3-x1)
	cross2 := dx1*(y4-y1) - dy1*(x4-x1)
	cross3 := dx2*(y1-y3) - dy2*(x1-x3)
	cross4 := dx2*(y2-y3) - dy2*(x2-x3)

	// 判断相交条件
	if cross1*cross2 < 0 && cross3*cross4 < 0 {
		return true
	}

	// 处理共线但不重叠的情况
	if cross1 == 0 && cross2 == 0 && cross3 == 0 && cross4 == 0 {
		// 检查线段2的端点是否在线段1上
		if isPointOnSegment(x1, y1, x2, y2, x3, y3) || isPointOnSegment(x1, y1, x2, y2, x4, y4) {
			return true
		}
	}

	return false
}

// 辅助函数：检查点是否在线段上
func isPointOnSegment(x1, y1, x2, y2, px, py float64) bool {
	if px >= math.Min(x1, x2) && px <= math.Max(x1, x2) &&
		py >= math.Min(y1, y2) && py <= math.Max(y1, y2) {
		return true
	}
	return false
}

// 和直线有交叉
// line是一条直线
// rectangle是两个矩形的点,4个数
func InIntersect(line []protocol.Area, rectangle []float64) bool {
	if len(rectangle) != 4 || len(line) != 2 {
		return false
	}

	rectX1, rectY1, rectX2, rectY2 := rectangle[0], rectangle[1], rectangle[2], rectangle[3]
	lineX1, lineY1, lineX2, lineY2 := line[0].X, line[0].Y, line[1].X, line[1].Y

	// Check if line segment intersects with any side of the rectangle
	if isContain(rectX1, rectY1, rectX2, rectY2, lineX1, lineY1) || isContain(rectX1, rectY1, rectX2, rectY2, lineX2, lineY2) {
		return true
	}
	// Check if any side of the rectangle intersects with the line segment
	if areSegmentsIntersecting(rectX1, rectY1, rectX2, rectY1, lineX1, lineY1, lineX2, lineY2) || // Top side of rectangle
		areSegmentsIntersecting(rectX2, rectY1, rectX2, rectY2, lineX1, lineY1, lineX2, lineY2) || // Right side of rectangle
		areSegmentsIntersecting(rectX1, rectY2, rectX2, rectY2, lineX1, lineY1, lineX2, lineY2) || // Bottom side of rectangle
		areSegmentsIntersecting(rectX1, rectY1, rectX1, rectY2, lineX1, lineY1, lineX2, lineY2) { // Left side of rectangle
		return true
	}

	return false
}

// 和直线有交叉
func InXianduan(line []protocol.Area, rectangle []float64) bool {
	if len(rectangle) != 4 || len(line) < 2 {
		return false
	}
	for i := 0; i < len(line)-1; i++ {
		ok := InIntersect(line[i:i+2], rectangle)
		if ok {
			return ok
		}
	}

	return false
}

func isContain2(area []protocol.Area, x, y float64) bool {
	var ok bool = false

	var points []image.Point
	for i := 0; i < len(area); i++ {
		points = append(points, image.Point{X: int(area[i].X), Y: int(area[i].Y)})
	}
	ctr := gcv.NewPointVectorFromPoints(points)
	defer ctr.Close()

	pTest := image.Pt(int(x), int(y))
	r := gcv.PointPolygonTest(ctr, pTest, false)
	if r >= 0 {
		ok = true
	}
	return ok
}

// 和四边型有交叉
func InDuobianxing(juxing []protocol.Area, rectangle []float64) bool {
	if len(rectangle) != 4 || len(juxing) < 2 {
		return false
	}
	for i := 0; i < len(juxing); i++ {
		if i+1 == len(juxing) {
			ok := InIntersect([]protocol.Area{juxing[i], juxing[0]}, rectangle)
			if ok {
				return ok
			}
			continue
		}
		ok := InIntersect(juxing[i:i+2], rectangle)
		if ok {
			return ok
		}
	}

	if isContain2(juxing, rectangle[0], rectangle[1]) || isContain2(juxing, rectangle[2], rectangle[1]) || isContain2(juxing, rectangle[2], rectangle[3]) || isContain2(juxing, rectangle[0], rectangle[3]) {
		return true
	}

	return false
}

// 和四边型有交叉
func InDuobianxingWPointT(juxing []protocol.PointT, rectangle []float64) bool {
	new_juxing := make([]protocol.Area, len(juxing))
	for i := 0; i < len(juxing); i++ {
		new_juxing[i] = protocol.Area{X: juxing[i].X, Y: juxing[i].Y}
	}
	return InDuobianxing(new_juxing, rectangle)
}
