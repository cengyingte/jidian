package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"strconv"
	"time"

	// _ "snpack/gcv"

	"snpack/gcv"
	"snpack/gdo/gall/gmubiaojiance"
	"snpack/gdo/gimage"

	"github.com/xuri/excelize/v2"
)

type ViewPoint struct {
	X1 int `json:"x1"`
	Y1 int `json:"y1"`
	X2 int `json:"x2"`
	Y2 int `json:"y2"`
	X3 int `json:"x3"`
	Y3 int `json:"y3"`
	X4 int `json:"x4"`
	Y4 int `json:"y4"`
	X5 int `json:"x5"`
	Y5 int `json:"y5"`
	X6 int `json:"x6"`
	Y6 int `json:"y6"`
	X7 int `json:"x7"`
	Y7 int `json:"y7"`
	X8 int `json:"x8"`
	Y8 int `json:"y8"`
}

type ViewRoi struct {
	RoiName    string    `json:"roiName"`   //事件类型
	PointsNum  uint      `json:"pointsNum"` //是否启用
	ViewPoints ViewPoint `json:"points"`
}

type ViewEvent struct {
	EventName string    `json:"eventName"` //事件类型 anjian baojie xingren
	Enable    bool      `json:"enable"`    //是否启用
	Rois      []ViewRoi `json:"rois"`      //点位信息
}

type ViewInfos struct {
	CameraID string      `json:"cameraID"` //摄像头名称
	Uri      string      `json:"uri"`      //url地址
	Events   []ViewEvent `json:"events"`   //事件类型数组
}

func (v *ViewInfos) ToString() string {
	b, _ := json.Marshal(v)
	return string(b)
}

type TargetInfo struct {
	Id      int       `json:"id"`      //识别id
	ClassID int       `json:"classID"` //种类
	Box     []float64 `json:"box"`     //位置信息
	Score   float32   `json:"score"`   //置信度
}

type TargetRec struct {
	Num         int          `json:"num"`
	TargetInfos []TargetInfo `json:"targetInfo"`
	Time        string       `json:"time,omitempty"`
}

// func rtmppipe(serverip string, imei string) string {
// 	if serverip == "" {
// 		serverip = "127.0.0.1:1935"
// 	}
// 	if imei == "" {
// 		imei = "test"
// 	}
// 	capParams := []string{
// 		"appsrc",
// 		"! videoconvert ",
// 		// "! videoscale",
// 		// "! video/x-raw,width=640,height=480",
// 		// "! video/x-raw,format=BGRx",
// 		// "! nvvidconv",
// 		// "! nvv4l2h264enc bitrate=1500000",
// 		// "! avenc_h264_omx",
// 		"! x264enc",
// 		// "! avenc_h264_omx",
// 		// "! nvv4l2h264enc bitrate=4000000",
// 		// "! nvv4l2h264enc",
// 		// "! video/x-h264,stream-format=(string)byte-stream,alignment=(string)au",
// 		"! h264parse",
// 		// "! queue",
// 		// "! flvmux streamable=true",
// 		// "! flvmux",
// 		// fmt.Sprintf("! rtmpsink sync=false location=rtmp://%s/live/%s", serverip, imei),

// 		"! mpegtsmux",
// 		// "! matroskamux",
// 		fmt.Sprintf("! filesink location=%s/%s", serverip, imei), //路径、名字
// 	}
// 	return strings.Join(capParams, " ")
// }

// func work(id int, name string, ch chan gai.GResult) {
// 	fmt.Println("name ai:", name)

//		g, err := gai.NewGai(name)
//		if err != nil {
//			fmt.Println("open err")
//			return
//		}
//		var p profile.Gd
//		p.Draw = 1
//		p.Id = id
//		// g.SetFps(2)
//		g.SetParas(p)
//		g.SetSunfa("gd")
//		// g.SetSunfa("jiaotong")
//		// g0.SetSunfa("yongdu")
//		g.PushSet(true, rtmppipe(".", "test.mp4"), "", 0, 0, 0)
//		// g.PushSet(true, rtmppipe("", "test"), "", 0, 0, 0)
//		// g.PushSet(true, "./test.avi", "", 0, 0, 0)
//		g.SetOutChan(ch, false)
//		g.Start()
//		time.Sleep(20 * time.Second)
//	}
type PointT struct {
	X float64
	Y float64
}

func IsContain3(x1, y1, x2, y2, x, y float64) bool {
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

// 判断两条线段是否相交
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
		if IsPointOnSegment(x1, y1, x2, y2, x3, y3) || IsPointOnSegment(x1, y1, x2, y2, x4, y4) {
			return true
		}
	}

	return false
}

// 辅助函数：检查点是否在线段上
func IsPointOnSegment(x1, y1, x2, y2, px, py float64) bool {
	if px >= math.Min(x1, x2) && px <= math.Max(x1, x2) &&
		py >= math.Min(y1, y2) && py <= math.Max(y1, y2) {
		return true
	}
	return false
}

func IsIntersect2(line []PointT, rectangle []float64) bool {
	if len(rectangle) != 4 || len(line) != 2 {
		return false
	}

	rectX1, rectY1, rectX2, rectY2 := rectangle[0], rectangle[1], rectangle[2], rectangle[3]
	lineX1, lineY1, lineX2, lineY2 := line[0].X, line[0].Y, line[1].X, line[1].Y

	// Check if line segment intersects with any side of the rectangle
	if IsContain3(rectX1, rectY1, rectX2, rectY2, lineX1, lineY1) || IsContain3(rectX1, rectY1, rectX2, rectY2, lineX2, lineY2) {
		return true
	}
	// Check if any side of the rectangle intersects with the line segment
	if AreSegmentsIntersecting(rectX1, rectY1, rectX2, rectY1, lineX1, lineY1, lineX2, lineY2) || // Top side of rectangle
		AreSegmentsIntersecting(rectX2, rectY1, rectX2, rectY2, lineX1, lineY1, lineX2, lineY2) || // Right side of rectangle
		AreSegmentsIntersecting(rectX1, rectY2, rectX2, rectY2, lineX1, lineY1, lineX2, lineY2) || // Bottom side of rectangle
		AreSegmentsIntersecting(rectX1, rectY1, rectX1, rectY2, lineX1, lineY1, lineX2, lineY2) { // Left side of rectangle
		return true
	}

	return false
}

type Cache struct {
	save  bool
	t     time.Time
	arrys [][]float64
}
type Draw struct {
	// rectangle image.Rectangle
	// w_color   color.RGBA
	// text      string
	// point     image.Point
	Rectangle image.Rectangle
	Wcolor    color.RGBA
	Text      string
	Point     image.Point
	Code      string
}

func main() {
	fmt.Println("guidao work:")
	pub_chan := make(chan gimage.Gimage, 5)

	ghandler := gmubiaojiance.NewHandler("2", "./qat_0.8822_yolov9-c-metro-converted.transd.INT8.B8.trtmodel", 0, 0, pub_chan, nil, 1)
	defer ghandler.Close()

	// start := time.Now()
	// mat := gcv.IMRead("./1.jpg", gcv.IMReadColor)
	// defer mat.Close()
	// res, _ := ghandler.Do(&mat, 0)
	// fmt.Printf("res [%d]\n", time.Since(start).Milliseconds())
	// var u TargetRec
	// json.Unmarshal(res, &u)
	// for i := 0; i < u.Num; i++ {
	// 	if u.TargetInfos[i].ClassID == 2 {
	// 		gcv.Rectangle(&mat, image.Rectangle{
	// 			Min: image.Point{X: int(u.TargetInfos[i].Box[0]), Y: int(u.TargetInfos[i].Box[1])},
	// 			Max: image.Point{X: int(u.TargetInfos[i].Box[2]), Y: int(u.TargetInfos[i].Box[3])},
	// 		}, color.RGBA{255, 0, 0, 0}, 2)
	// 	} else if u.TargetInfos[i].ClassID == 1 {
	// 		gcv.Rectangle(&mat, image.Rectangle{
	// 			Min: image.Point{X: int(u.TargetInfos[i].Box[0]), Y: int(u.TargetInfos[i].Box[1])},
	// 			Max: image.Point{X: int(u.TargetInfos[i].Box[2]), Y: int(u.TargetInfos[i].Box[3])},
	// 		}, color.RGBA{0, 255, 0, 0}, 2)
	// 	} else if u.TargetInfos[i].ClassID == 0 {
	// 		gcv.Rectangle(&mat, image.Rectangle{
	// 			Min: image.Point{X: int(u.TargetInfos[i].Box[0]), Y: int(u.TargetInfos[i].Box[1])},
	// 			Max: image.Point{X: int(u.TargetInfos[i].Box[2]), Y: int(u.TargetInfos[i].Box[3])},
	// 		}, color.RGBA{0, 0, 255, 0}, 2)
	// 	}
	// }
	// fmt.Printf("res [%d]: %s\n", time.Since(start).Milliseconds(), res)
	// gcv.IMWrite("./2.jpg", mat)

	exefile := excelize.NewFile()
	defer exefile.Close()
	r1 := []interface{}{
		"id",
		"安保",
		"保洁",
		"人流",
		"识别后地址",
	}
	// exefile.NewSheet("1122")
	// exefile.SetSheetRow("1122", "A1", &r1)
	// exefile.SetColWidth("1122", "A", (string)('A'+len(r1)), 20)
	// if err := exefile.SaveAs("./out.xlsx"); err != nil {
	// 	return
	// }
	// return
	var LabelByte []PointT = []PointT{
		{X: 0, Y: 260},
		{X: 1920, Y: 260},
	}
	cache := make(map[int]Cache)
	bufcache := make(map[int]Cache)
	srcPath := "../detection/src/"
	dstPath := "../detection/dst/"
	srcfiles, err := os.ReadDir(srcPath)
	if err != nil {
		fmt.Printf("ReadDir err %v\n", err)
		return
	}
	for i := 0; i < len(srcfiles); i++ {
		if srcfiles[i].IsDir() {
			namesfiles, err := os.ReadDir(srcPath + srcfiles[i].Name())
			if err != nil {
				continue
			}
			//新建表单和第一行
			exefile.NewSheet(srcfiles[i].Name())
			exefile.SetSheetRow(srcfiles[i].Name(), "A1", &r1)
			exefile.SetColWidth(srcfiles[i].Name(), "A", (string)('A'+len(r1)), 20)

			outFile := dstPath + srcfiles[i].Name()
			if _, err := os.Stat(outFile); os.IsNotExist(err) {
				//创建目录
				os.MkdirAll(outFile, os.ModePerm)
			}
			for j := 0; j < len(namesfiles); j++ {
				if !namesfiles[j].IsDir() {
					mat := gcv.IMRead(srcPath+srcfiles[i].Name()+"/"+namesfiles[j].Name(), gcv.IMReadColor)
					if namesfiles[j].Name() == "m5" {
						time.Sleep(time.Millisecond * 200)
					} else if namesfiles[j].Name() == "m10" {
						time.Sleep(time.Millisecond * 100)
					}
					res, _ := ghandler.Do(&mat, 0)
					//安检员：0；保洁员：1；乘客：2；遗落物：3
					anbao_num := 0
					baojie_num := 0
					keliu := 0
					nowtime := time.Now()
					var draw_arry []Draw
					var u TargetRec
					json.Unmarshal(res, &u)
					for k := 0; k < u.Num; k++ {
						//算法计算
						if u.TargetInfos[k].ClassID != 2 {
							continue
						}
						// if u.TargetInfos[k].Score < 0.55 {
						if u.TargetInfos[k].Score < 0.35 {
							continue
						}
						_, foud_ok := cache[u.TargetInfos[k].Id]
						if foud_ok {
							continue
						}
						if IsIntersect2(LabelByte, u.TargetInfos[k].Box) {
							keliu++
							cache[u.TargetInfos[k].Id] = Cache{save: true, t: nowtime}
							draw_arry = append(draw_arry, Draw{
								Rectangle: image.Rectangle{
									Min: image.Point{X: int(u.TargetInfos[k].Box[0]), Y: int(u.TargetInfos[k].Box[1])},
									Max: image.Point{X: int(u.TargetInfos[k].Box[2]), Y: int(u.TargetInfos[k].Box[3])},
								},
								Wcolor: color.RGBA{0xff, 0x00, 0x00, 0xff},
								Point:  image.Point{X: int(u.TargetInfos[k].Box[2]), Y: int(u.TargetInfos[k].Box[3])},
								// Text:   fmt.Sprintf("%s,%.2f", v.aiAreas[j].aiModelTypeMapOneToOne.Value, u.TargetInfos[i].Score),
								// Code:   v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value,
							})
						} else {
							tempbuf, foud_ok := bufcache[u.TargetInfos[k].Id]
							if foud_ok {
								//添加队列
								tempbuf.arrys = append(tempbuf.arrys, u.TargetInfos[k].Box)
								bufcache[u.TargetInfos[k].Id] = tempbuf
							} else {
								tempbuf.arrys = make([][]float64, 0)
								tempbuf.arrys = append(tempbuf.arrys, u.TargetInfos[k].Box)
								bufcache[u.TargetInfos[k].Id] = tempbuf
							}
							if len(tempbuf.arrys) > 1 {
								//有轨迹才执行轨迹的判断
								//AreSegmentsIntersecting 判断两条线段是否相交
								// for l := 0; l < len(tempbuf.arrys); l++ {
								for l := 0; l < len(tempbuf.arrys)-1; l++ {
									if AreSegmentsIntersecting(
										u.TargetInfos[k].Box[0], u.TargetInfos[k].Box[1],
										u.TargetInfos[k].Box[2], u.TargetInfos[k].Box[3],
										// tempbuf.arrys[l][0], tempbuf.arrys[l][1],
										// tempbuf.arrys[l][2], tempbuf.arrys[l][3],
										(tempbuf.arrys[l][0]+tempbuf.arrys[l][1])/2, (tempbuf.arrys[l][2]+tempbuf.arrys[l][3])/2,
										(tempbuf.arrys[l+1][0]+tempbuf.arrys[l+1][1])/2, (tempbuf.arrys[l+1][2]+tempbuf.arrys[l+1][3])/2,
									) {
										//记录成一个人
										keliu++
										cache[u.TargetInfos[k].Id] = Cache{save: true, t: nowtime}
										draw_arry = append(draw_arry, Draw{
											Rectangle: image.Rectangle{
												Min: image.Point{X: int(u.TargetInfos[k].Box[0]), Y: int(u.TargetInfos[k].Box[1])},
												Max: image.Point{X: int(u.TargetInfos[k].Box[2]), Y: int(u.TargetInfos[k].Box[3])},
											},
											Wcolor: color.RGBA{0xff, 0x00, 0x00, 0xff},
											Point:  image.Point{X: int(u.TargetInfos[k].Box[2]), Y: int(u.TargetInfos[k].Box[3])},
											// Text:   fmt.Sprintf("%s,%.2f", v.aiAreas[j].aiModelTypeMapOneToOne.Value, u.TargetInfos[i].Score),
											// Code:   v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value,
										})
										break
									}
									if l+1 == len(tempbuf.arrys) {
										break
									}
								}
							}
						}
					}
					for k := 0; k < keliu; k++ {
						gcv.Rectangle(&mat, image.Rectangle{
							Min: draw_arry[k].Rectangle.Min,
							Max: draw_arry[k].Rectangle.Max,
						}, color.RGBA{255, 0, 0, 0}, 2)
					}
					if keliu != 0 {
						gcv.IMWrite(dstPath+srcfiles[i].Name()+"/"+namesfiles[j].Name(), mat)
					}
					mat.Close()
					axis := "A" + strconv.Itoa(j+2)
					row := []string{strconv.Itoa(j + 1), strconv.Itoa(anbao_num), strconv.Itoa(baojie_num), strconv.Itoa(keliu), dstPath + srcfiles[i].Name() + "/" + namesfiles[j].Name()}
					exefile.SetSheetRow(srcfiles[i].Name(), axis, &row)
					exefile.SetCellHyperLink(srcfiles[i].Name(), axis, row[4], "External", excelize.HyperlinkOpts{
						Display: &row[4],
						Tooltip: &row[4],
					})
				}
			}
		}
	}

	if err := exefile.SaveAs("./out.xlsx"); err != nil {
		return
	}
	fmt.Printf("ok\n")

	// ghandler.Do()

	// gai.AddFuncHandler("gd", gd.Handle_Callback)
	// files, err := os.ReadDir(filePath)
	// if err == nil {
	// 	biaoshipai.Init(osPath)
	// 	gai.AddFuncHandler("biaoshipai", biaoshipai.Handle_Callback)
	// 	for _, file := range files {
	// 		if !file.IsDir() {
	// 			work(filePath+file.Name(), ch)
	// 		}
	// 	}
	// }
	// jiaotong.Init("/home/xmrbi/jt/yldetection_gd/etc/bank/snpack/sun/jiaotong/model/yolov6n_v2_reopt_qat_35.0_bnone.INT8.B1.trtmodel", "", "")
	// gai.AddFuncHandler("jiaotong", jiaotong.Handle_Callback)
	// jiaotong.SetOneVideo(`{"cameraID":"1","uri":"","events":[{"eventName":"nixing","enable":true,"rois":[{"roiName":"default nixing","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"xingrenchuangru","enable":true,"rois":[{"roiName":"default xingrenchuangru","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"feijidongche","enable":true,"rois":[{"roiName":"default feijidongche","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"biandao","enable":true,"rois":[{"roiName":"变道","pointsNum":2,"points":{"x1":477,"y1":368,"x2":701,"y2":870,"x3":0,"y3":0,"x4":0,"y4":0,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"weiting","enable":true,"rois":[{"roiName":"default weiting","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"yongdu","enable":true,"rois":[{"roiName":"default yongdu","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]}]}`)
	// jiaotong.SetOneVideo(`{"cameraID":"2","uri":"","events":[{"eventName":"nixing","enable":true,"rois":[{"roiName":"default nixing","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"xingrenchuangru","enable":true,"rois":[{"roiName":"default xingrenchuangru","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"feijidongche","enable":true,"rois":[{"roiName":"default feijidongche","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"biandao","enable":true,"rois":[{"roiName":"变道","pointsNum":2,"points":{"x1":477,"y1":368,"x2":701,"y2":870,"x3":0,"y3":0,"x4":0,"y4":0,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"weiting","enable":true,"rois":[{"roiName":"default weiting","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"yongdu","enable":true,"rois":[{"roiName":"default yongdu","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]}]}`)
	// jiaotong.SetOneVideo(`{"cameraID":"3","uri":"","events":[{"eventName":"nixing","enable":true,"rois":[{"roiName":"default nixing","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"xingrenchuangru","enable":true,"rois":[{"roiName":"default xingrenchuangru","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"feijidongche","enable":true,"rois":[{"roiName":"default feijidongche","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"biandao","enable":true,"rois":[{"roiName":"变道","pointsNum":2,"points":{"x1":477,"y1":368,"x2":701,"y2":870,"x3":0,"y3":0,"x4":0,"y4":0,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"weiting","enable":true,"rois":[{"roiName":"default weiting","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"yongdu","enable":true,"rois":[{"roiName":"default yongdu","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]}]}`)
	// jiaotong.SetOneVideo(`{"cameraID":"4","uri":"","events":[{"eventName":"nixing","enable":true,"rois":[{"roiName":"default nixing","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"xingrenchuangru","enable":true,"rois":[{"roiName":"default xingrenchuangru","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"feijidongche","enable":true,"rois":[{"roiName":"default feijidongche","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"biandao","enable":true,"rois":[{"roiName":"变道","pointsNum":2,"points":{"x1":477,"y1":368,"x2":701,"y2":870,"x3":0,"y3":0,"x4":0,"y4":0,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"weiting","enable":true,"rois":[{"roiName":"default weiting","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"yongdu","enable":true,"rois":[{"roiName":"default yongdu","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]}]}`)
	// jiaotong.SetOneVideo(`{"cameraID":"5","uri":"","events":[{"eventName":"nixing","enable":true,"rois":[{"roiName":"default nixing","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"xingrenchuangru","enable":true,"rois":[{"roiName":"default xingrenchuangru","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"feijidongche","enable":true,"rois":[{"roiName":"default feijidongche","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"biandao","enable":true,"rois":[{"roiName":"变道","pointsNum":2,"points":{"x1":477,"y1":368,"x2":701,"y2":870,"x3":0,"y3":0,"x4":0,"y4":0,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"weiting","enable":true,"rois":[{"roiName":"default weiting","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]},{"eventName":"yongdu","enable":true,"rois":[{"roiName":"default yongdu","pointsNum":4,"points":{"x1":0,"y1":0,"x2":1920,"y2":0,"x3":1920,"y3":1080,"x4":0,"y4":1080,"x5":0,"y5":0,"x6":0,"y6":0,"x7":0,"y7":0,"x8":0,"y8":0}}]}]}`)

	//go work(0, "/dev/video0", ch)
	//go work(1, "rtspsrc location=rtsp://192.168.1.11:48554/live/stream latency=20 ! rtph264depay ! queue ! h264parse ! nvv4l2decoder ! nvvidconv ! video/x-raw, format=(string)BGRx ! videoconvert ! video/x-raw, format=(string)BGR ! appsink", ch)
	// go work(1, "rtspsrc location=rtsp://admin:xmrbi123@192.168.175.232:554/Streaming/Channels/101 latency=20 ! rtph264depay ! queue ! h264parse ! nvv4l2decoder ! nvvidconv ! video/x-raw, format=(string)BGRx ! videoconvert ! video/x-raw, format=(string)BGR ! appsink", ch)
	// go work(2, "rtspsrc location=rtsp://127.0.0.1:48554/record/test2.mp4 latency=20 ! rtph264depay ! queue ! h264parse ! nvv4l2decoder ! nvvidconv ! video/x-raw, format=(string)BGRx ! videoconvert ! video/x-raw, format=(string)BGR ! appsink", ch)
	// go work(3, "rtspsrc location=rtsp://127.0.0.1:48554/record/test3.mp4 latency=20 ! rtph264depay ! queue ! h264parse ! nvv4l2decoder ! nvvidconv ! video/x-raw, format=(string)BGRx ! videoconvert ! video/x-raw, format=(string)BGR ! appsink", ch)
	// go work(4, "rtspsrc location=rtsp://127.0.0.1:48554/record/test4.mp4 latency=20 ! rtph264depay ! queue ! h264parse ! nvv4l2decoder ! nvvidconv ! video/x-raw, format=(string)BGRx ! videoconvert ! video/x-raw, format=(string)BGR ! appsink", ch)
	// go work(5, "rtspsrc location=rtsp://127.0.0.1:48554/record/test5.mp4 latency=20 ! rtph264depay ! queue ! h264parse ! nvv4l2decoder ! nvvidconv ! video/x-raw, format=(string)BGRx ! videoconvert ! video/x-raw, format=(string)BGR ! appsink", ch)
	// err := gst.CheckPlugins([]string{"flv", "rtmp", "x264"})
	// fmt.Printf("CheckPlugins : %v\n", err)
	// go work(5, "rtspsrc location=rtsp://127.0.0.1:554/record/test5.mp4 latency=20 ! rtph264depay ! queue ! h264parse ! nvv4l2decoder ! nvvidconv ! video/x-raw, format=(string)BGRx ! videoconvert ! video/x-raw, format=(string)BGR ! appsink", ch)
	// go work(1, "/cangku_workspace/project/yldetection_gd/test5.mp4", ch)

	select {}
	fmt.Println("cangku successful")
}
