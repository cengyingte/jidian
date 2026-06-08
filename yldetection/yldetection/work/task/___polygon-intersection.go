package task

import "math"

// Point 表示二维平面上的点
type Point struct {
	X, Y float64
}

// Polygon 表示由点构成的多边形
type Polygon struct {
	Vertices []Point
}

// Vector 表示向量
type Vector struct {
	X, Y float64
}

// 判断两个线段是否相交
func segmentsIntersect(p1, p2, q1, q2 Point) bool {
	// 快速检测边界框是否重叠
	if !boundingBoxesIntersect(p1, p2, q1, q2) {
		return false
	}

	// 使用跨立实验法判断两条线段是否相交
	o1 := orientation(p1, p2, q1)
	o2 := orientation(p1, p2, q2)
	o3 := orientation(q1, q2, p1)
	o4 := orientation(q1, q2, p2)

	// 一般情况下的相交
	if o1 != o2 && o3 != o4 {
		return true
	}

	// 特殊情况：共线
	if o1 == 0 && onSegment(p1, q1, p2) {
		return true
	}
	if o2 == 0 && onSegment(p1, q2, p2) {
		return true
	}
	if o3 == 0 && onSegment(q1, p1, q2) {
		return true
	}
	if o4 == 0 && onSegment(q1, p2, q2) {
		return true
	}

	return false
}

// 判断边界框是否重叠
func boundingBoxesIntersect(p1, p2, q1, q2 Point) bool {
	return math.Min(p1.X, p2.X) <= math.Max(q1.X, q2.X) &&
		math.Min(q1.X, q2.X) <= math.Max(p1.X, p2.X) &&
		math.Min(p1.Y, p2.Y) <= math.Max(q1.Y, q2.Y) &&
		math.Min(q1.Y, q2.Y) <= math.Max(p1.Y, p2.Y)
}

// 判断三点方向
func orientation(p, q, r Point) int {
	val := (q.Y-p.Y)*(r.X-q.X) - (q.X-p.X)*(r.Y-q.Y)
	if math.Abs(val) < 1e-10 {
		return 0 // 共线
	}
	if val > 0 {
		return 1 // 顺时针
	}
	return 2 // 逆时针
}

// 判断点q是否在线段pr上
func onSegment(p, q, r Point) bool {
	return q.X <= math.Max(p.X, r.X) && q.X >= math.Min(p.X, r.X) &&
		q.Y <= math.Max(p.Y, r.Y) && q.Y >= math.Min(p.Y, r.Y)
}

// IsPointInPolygon 判断点是否在多边形内部
func IsPointInPolygon(point Point, polygon Polygon) bool {
	if len(polygon.Vertices) < 3 {
		return false
	}

	extreme := Point{X: math.MaxFloat64, Y: point.Y}
	count := 0
	j := len(polygon.Vertices) - 1

	for i := 0; i < len(polygon.Vertices); i++ {
		if segmentsIntersect(polygon.Vertices[i], polygon.Vertices[j], point, extreme) {
			if orientation(polygon.Vertices[i], point, polygon.Vertices[j]) == 0 {
				return onSegment(polygon.Vertices[i], point, polygon.Vertices[j])
			}
			count++
		}
		j = i
	}

	return count%2 == 1
}

// PolygonsIntersect 判断两个多边形是否相交
func PolygonsIntersect(poly1, poly2 Polygon) bool {
	// 检查任意一个多边形的顶点是否在另一个多边形内部
	for _, p := range poly1.Vertices {
		if IsPointInPolygon(p, poly2) {
			return true
		}
	}

	for _, p := range poly2.Vertices {
		if IsPointInPolygon(p, poly1) {
			return true
		}
	}

	// 检查是否有边相交
	n1 := len(poly1.Vertices)
	n2 := len(poly2.Vertices)

	for i := 0; i < n1; i++ {
		for j := 0; j < n2; j++ {
			if segmentsIntersect(
				poly1.Vertices[i],
				poly1.Vertices[(i+1)%n1],
				poly2.Vertices[j],
				poly2.Vertices[(j+1)%n2],
			) {
				return true
			}
		}
	}

	return false
}
