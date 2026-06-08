package protocol

import (
	"fmt"
	"math"
)

// 接收
type MqRec struct {
	CameraID             string                   `json:"cameraId"`      //摄像头id
	SceneCameraId        string                   `json:"sceneCameraId"` //场景摄像头id
	SceneCode            string                   `json:"sceneCode"`     //场景名称
	LineCode             string                   `json:"lineCode"`      //
	StationCode          string                   `json:"stationCode"`   //
	Screenshot           int                      `json:"screenshot"`    //抓拍频率
	CollectDate          string                   `json:"collectDate"`   //检索时间
	FileDate             int64                    `json:"fileDate"`      //文件时间
	Path                 string                   `json:"path"`          //文件地址
	CreateDate           int64                    `json:"createDate"`    //创建时间
	Extend               string                   `json:"extend"`        //扩展字段
	CameraSceneLabelList []CameraSceneLabelList_t `json:"cameraSceneLabelList"`
}

type CameraSceneLabelList_t struct {
	CameraID   string `json:"cameraId"` //摄像头唯一标识符
	CameraName string `json:"cameraName"`
	ModelID    string `json:"modelId"`   //模型id
	ModelCode  string `json:"modelCode"` //code内容 CZKL
	Labels     string `json:"labels"`    //区域

	GateCode string `json:"gateCode"` //gateCode
	LabelId  string `json:"labelId"`  //labelId
}

type MqRecFile struct {
	Path                 string                   `json:"path"`                 //文件地址
	Extend               string                   `json:"extend"`               //扩展字段
	CameraSceneLabelList []CameraSceneLabelList_t `json:"cameraSceneLabelList"` //用来判断有哪几种需要识别的场景
}

type MqRecExtern struct {
	Frame int `json:"frame"` //1秒几帧  1000/Frame 等于要延迟的时间
}

type MqRecFileV2 struct {
	Path []string `json:"path"` //文件地址
}

// 发送
type MqSend struct {
	CameraID      string `json:"cameraId"`      //摄像头id
	SceneCameraId string `json:"sceneCameraId"` //场景摄像头id
	SceneCode     string `json:"sceneCode"`     //场景名称
	LineCode      string `json:"lineCode"`      //原样
	StationCode   string `json:"stationCode"`   //原样
	Screenshot    int    `json:"screenshot"`    //原样
	CollectDate   string `json:"collectDate"`   //原样
	FileDate      int64  `json:"fileDate"`      //原样
	Path          string `json:"path"`          //原样
	CreateDate    int64  `json:"createDate"`    //原样
	Extend        string `json:"extend"`        //原样

	GateCode string `json:"gateCode"` //gateCode 原样
	LabelId  string `json:"labelId"`  //labelId 原样

	ModelID      string `json:"modelId"`
	ModelCode    string `json:"modelCode"`
	Labels       string `json:"labels"` //识别后的区域
	Result       string `json:"result"` //识别结果
	TimeLocation int64  `json:"timeLocation"`

	Results string `json:"results"` //识别结果  多识别结果
	// FaceFeature []float64 `json:"face_feature,omitempty"` //人脸特征
}

type PointT struct {
	X float64
	Y float64
}

type TargetAttr struct {
	Num         int          `json:"num"`
	TargetInfos []TargetInfo `json:"list"`
}

func IsContain(points []PointT, points2 []float64) bool {
	if len(points) != 4 || len(points2) != 4 {
		return false
	}
	if math.Max(points[0].X, points2[0]) < math.Min(points[2].X, points2[2]) &&
		math.Max(points[0].Y, points2[1]) < math.Min(points[2].Y, points2[3]) {
		return true
	}
	return false
}

func IsStop(old []float64, new []float64, w, h int) bool {
	if len(old) != 4 || len(new) != 4 {
		return false
	}
	old_x := (old[0] + old[2]) / 2
	new_x := (new[0] + new[2]) / 2

	old_y := (old[1] + old[3]) / 2
	new_y := (new[1] + new[3]) / 2

	// if math.Abs(new_x-old_x) < float64(w)/10 && math.Abs(old_y-new_y) < float64(h)/10 {
	if math.Abs(new_x-old_x) < float64(w)/100 && math.Abs(old_y-new_y) < float64(h)/100 {
		return true
	}

	return false
}

// DotProduct 计算两个向量的点积
func DotProduct(v1 *PointT, v2 *PointT) float64 {
	return v1.X*v2.X + v1.Y*v2.Y
}

// Magnitude 计算向量的模长
func Magnitude(v *PointT) float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

// Normalize 归一化向量（返回单位向量）
func Normalize(v *PointT) (PointT, error) {
	mag := Magnitude(v)
	if mag == 0 {
		return PointT{}, fmt.Errorf("zero vector cannot be normalized")
	}
	return PointT{v.X / mag, v.Y / mag}, nil
}

// IsWithin90Degrees 判断两向量方向偏差是否在90度以内
func IsWithin90Degrees(v1, v2 *PointT) bool {
	// 归一化向量
	u1, err1 := Normalize(v1)
	u2, err2 := Normalize(v2)
	if err1 != nil || err2 != nil {
		return false // 处理零向量
	}

	// 计算点积
	dotProduct := DotProduct(&u1, &u2)

	// 允许微小计算误差（如1e-6）
	const threshold = 1e-6
	return dotProduct >= -threshold
}

// 计算线段的中点
func MidPoint(a, b PointT) PointT {
	return PointT{(a.X + b.X) / 2, (a.Y + b.Y) / 2}
}

// 构造通过中点的垂直线方程 (Ax + By + C = 0)
func PerpendicularBisector(a, b PointT) (A, B, C float64) {
	dx := b.X - a.X
	dy := b.Y - a.Y
	mid := MidPoint(a, b)
	// fmt.Printf("dx %v\n", dx)
	// fmt.Printf("dy %v\n", dy)
	// fmt.Printf("mid %v\n", mid)

	// 特殊情况：垂直线（dx=0），垂直平分线是水平线 y = mid.Y
	if dx == 0 {
		A = 0
		B = 1
		C = -mid.Y // 0*x + 1*y - mid.Y = 0 => y = mid.Y
		return
	}

	// 特殊情况：水平线（dy=0），垂直平分线是垂直线 x = mid.X
	if dy == 0 {
		A = 1
		B = 0
		C = -mid.X // 1*x + 0*y - mid.X = 0 => x = mid.X
		return
	}

	// 一般情况：斜线，计算 Ax + By + C = 0
	A = dx
	B = dy
	C = -(dx*mid.X + dy*mid.Y)
	return
}

// 获取垂直线
func GetBisector(v []PointT, w, h int) []PointT {
	var intersections []PointT

	if len(v) == 2 {
		A, B, C := PerpendicularBisector(v[0], v[1])
		// fmt.Printf("a:%.2f,b:%.2f,c:%.2f\n", A, B, C)
		// //Ax + By + C = 0

		// 检查直线与矩形四条边的交点
		checkIntersection := func(x, y float64, isVertical bool) {
			if isVertical {
				// 检查是否在垂直边 (x = 0 或 x = w) 上
				if y >= 0 && y <= float64(h) {
					intersections = append(intersections, PointT{x, y})
				}
			} else {
				// 检查是否在水平边 (y = 0 或 y = h) 上
				if x >= 0 && x <= float64(w) {
					intersections = append(intersections, PointT{x, y})
				}
			}
		}
		// 与底边 y = 0 的交点
		if B != 0 {
			x := -C / A
			checkIntersection(x, 0, false)
		}

		// 与右边 x = w 的交点
		if B != 0 {
			y := (-A*float64(w) - C) / B
			checkIntersection(float64(w), y, true)
		}

		// 与顶边 y = h 的交点
		if A != 0 {
			x := (-B*float64(h) - C) / A
			checkIntersection(x, float64(h), false)
		}

		// 与左边 x = 0 的交点
		if B != 0 {
			y := -C / B
			checkIntersection(0, y, true)
		}

	}
	if len(intersections) < 2 {
		//模拟一个
		new := make([]PointT, 2)
		return new
	}
	if len(intersections) > 2 {
		//intersections去掉重复
		new := make([]PointT, 0)
		for i := 0; i < len(intersections); i++ {
			for j := 0; j < len(new); j++ {
				if intersections[i].X == new[j].X && intersections[i].Y == new[j].Y {
					break
				}
				if j+1 == len(new) {
					new = append(new, PointT{X: intersections[i].X, Y: intersections[i].Y})
					break
				}
			}
			if len(new) == 0 {
				new = append(new, PointT{X: intersections[i].X, Y: intersections[i].Y})
			}
		}
		if len(new) == 2 {
			return new
		}
		//模拟一个
		news := make([]PointT, 2)
		return news
	}
	return intersections
}

func mianji(r1 []float64, r2 []float64) float64 {
	if len(r1) != 4 || len(r2) != 4 {
		return 0
	}
	// 计算矩形相交的左下角和右上角
	leftBottom := PointT{
		X: math.Max(r1[0], r2[0]),
		Y: math.Max(r1[1], r2[1]),
	}
	rightTop := PointT{
		X: math.Min(r1[2], r2[2]),
		Y: math.Min(r1[3], r2[3]),
	}

	// 如果不存在相交，返回0
	if leftBottom.X >= rightTop.X || leftBottom.Y >= rightTop.Y {
		return 0
	}

	// 计算相交面积
	width := rightTop.X - leftBottom.X
	height := rightTop.Y - leftBottom.Y
	return width * height
}

func FindAttr(event *TargetInfo, event2 *TargetRec) (TargetInfo, bool) {
	var find TargetInfo
	index := -1
	// area := float64(-1)
	area := float64(0.001)
	for i := 0; i < event2.Num; i++ {
		new := mianji(event.Box, event2.TargetInfos[i].Box)
		if area < new {
			area = new
			index = i
		}
	}
	if index != -1 {
		find = event2.TargetInfos[index]
		return find, true
	}
	return find, false
}

func AreSegmentsIntersecting(x1, y1, x2, y2, x3, y3, x4, y4 float64) bool {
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
