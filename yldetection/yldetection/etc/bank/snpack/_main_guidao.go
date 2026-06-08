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
	"yldetection/user/protocol"

	// _ "snpack/gcv"

	"snpack/gcv"
	"snpack/gdo/gall"
	"snpack/gdo/gall/gmubiaojiance"
	"snpack/gdo/gimage"
	"snpack/gdo/gimage/imagenormal"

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

func find_attr(event *protocol.TargetInfo, event2 *protocol.TargetRec) (protocol.TargetInfo, bool) {
	var find protocol.TargetInfo
	index := -1
	area := float64(-1)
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
func getmiaoshu(targetInfo *protocol.TargetInfo) string {
	var text string
	if targetInfo.Attribute.Age != "" {
		text = text + " " + targetInfo.Attribute.Age
	}
	if targetInfo.Attribute.Gender != "" {
		text = text + " " + targetInfo.Attribute.Gender
	}
	if targetInfo.Attribute.HairLength != "" {
		text = text + " 头发:" + targetInfo.Attribute.HairLength
	}
	if targetInfo.Attribute.ColorOfUpBodyClothing != "" {
		text = text + " 上颜:" + targetInfo.Attribute.ColorOfUpBodyClothing
	}
	if targetInfo.Attribute.LengthOfSleeve != "" {
		text = text + " 袖子:" + targetInfo.Attribute.LengthOfSleeve
	}
	if targetInfo.Attribute.WearingGlasses != "" {
		text = text + " 眼睛:" + targetInfo.Attribute.WearingGlasses
	}
	if targetInfo.Attribute.WearingTrousers != "" {
		text = text + " 裤子:" + targetInfo.Attribute.WearingTrousers
	}
	if targetInfo.Attribute.ColorOfLowerBodyClothing != "" {
		text = text + " 下颜:" + targetInfo.Attribute.ColorOfLowerBodyClothing
	}
	if targetInfo.Attribute.CarryingBag != "" {
		text = text + " 提包:" + targetInfo.Attribute.CarryingBag
	}
	if targetInfo.Attribute.WearingHat != "" {
		text = text + " 帽:" + targetInfo.Attribute.WearingHat
	}
	if targetInfo.Attribute.UpperClothType != "" {
		text = text + " 上类:" + targetInfo.Attribute.UpperClothType
	}
	if targetInfo.Attribute.LowerClothType != "" {
		text = text + " 下类:" + targetInfo.Attribute.LowerClothType
	}
	if targetInfo.Attribute.WearingShorts != "" {
		text = text + " 短裤:" + targetInfo.Attribute.WearingShorts
	}
	if targetInfo.Attribute.WearingLongCoat != "" {
		text = text + " 长外:" + targetInfo.Attribute.WearingLongCoat
	}
	if targetInfo.Attribute.WearingBoots != "" {
		text = text + " 靴子:" + targetInfo.Attribute.WearingBoots
	}
	if targetInfo.Attribute.WearingDress != "" {
		text = text + " 裙:" + targetInfo.Attribute.WearingDress
	}
	return text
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
	Text2     string
	Point     image.Point
	Code      string
	Box       []float64 `json:"box"`
}
type FileDefind struct {
	SrcFilename string
	DstFilename string
	DstPathname string
}

func push_task(src_path string, dst_path string, ch chan gimage.Gimage) {

	srcfiles, err := os.ReadDir(src_path)
	if err != nil {
		fmt.Printf("ReadDir err %v\n", err)
	} else {
		for i := 0; i < len(srcfiles); i++ {
			if srcfiles[i].IsDir() {
				namesfiles, err := os.ReadDir(src_path + srcfiles[i].Name())
				if err != nil {
					continue
				}
				for j := 0; j < len(namesfiles); j++ {
					if !namesfiles[j].IsDir() {
						src_filename := src_path + "/" + srcfiles[i].Name() + "/" + namesfiles[j].Name()
						dst_filename := dst_path + "/" + srcfiles[i].Name() + "/" + namesfiles[j].Name()

						fmt.Printf("read file %v\n", dst_filename)
						mat := gcv.IMRead(src_filename, gcv.IMReadUnchanged)
						img := imagenormal.NewImageFromGcvWithdata(&mat, -1, "1", string(gall.EncodePack(FileDefind{
							SrcFilename: src_filename,
							DstFilename: dst_filename,
							DstPathname: dst_path + "/" + srcfiles[i].Name(),
						})))
						ch <- img
					}
				}
			}
		}
	}

	close(ch)
}

func rec_task(ch chan gimage.Gimage) {

	r1 := []interface{}{
		"id",
		"离开",
		"进入",
		"人流",
		"识别后地址",
	}
	var LabelByte []PointT = []PointT{
		// {X: 0, Y: 260},
		// {X: 1920, Y: 260},
		{X: 232, Y: 499},
		// {X: 1600, Y: 458},
		{X: 1741, Y: 447},
	}
	cache := make(map[int]Cache)
	bufcache := make(map[int]Cache)

	exefile := excelize.NewFile()
	defer exefile.Close()
	// exefile.NewSheet(srcfiles[i].Name())
	exefile.SetSheetRow("Sheet1", "A1", &r1)
	exefile.SetColWidth("Sheet1", "A", (string)('A'+len(r1)), 20)

	rec_count := 0
	for {
		img, ok := <-ch
		if ok {
			//这里做识别处理
			value := img.GetValue()
			object_1, ok_1 := value["1"]
			object_2, ok_2 := value["2"]
			object_3, _ := value["3"]
			if ok_1 && ok_2 {
				var u1 FileDefind
				gall.DecodeCmd([]byte(object_1.Object), &u1)
				// if _, err := os.Stat(u1.DstPathname); os.IsNotExist(err) {
				// 	//创建目录
				// 	os.MkdirAll(u1.DstPathname, os.ModePerm)
				// }
				var event1 protocol.TargetRec
				gall.DecodeCmd([]byte(object_2.Object), &event1)
				fmt.Printf("event1 :%+v\n", event1)
				var event2 protocol.TargetRec
				gall.DecodeCmd([]byte(object_3.Object), &event2)
				// fmt.Printf("event2 :%+v\n", event2)
				//安检员：0；保洁员：1；乘客：2；遗落物：3
				// anbao_num := 0
				// baojie_num := 0
				keliu := 0

				keliu_chu := 0
				keliu_jin := 0

				var draw_arry []Draw
				for k := 0; k < event1.Num; k++ {
					//算法计算
					if event1.TargetInfos[k].ClassID != 2 {
						continue
					}
					// if u.TargetInfos[k].Score < 0.55 {
					if event1.TargetInfos[k].Score < 0.35 {
						continue
					}
					_, foud_ok := cache[event1.TargetInfos[k].Id]
					if foud_ok {
						continue
					}
					tempbuf, foud_ok := bufcache[event1.TargetInfos[k].Id]
					if foud_ok {
						//添加队列
						tempbuf.arrys = append(tempbuf.arrys, event1.TargetInfos[k].Box)
						bufcache[event1.TargetInfos[k].Id] = tempbuf
					} else {
						tempbuf.arrys = make([][]float64, 0)
						tempbuf.arrys = append(tempbuf.arrys, event1.TargetInfos[k].Box)
						bufcache[event1.TargetInfos[k].Id] = tempbuf
					}
					tempbuf_arrys_len := len(tempbuf.arrys)
					// fmt.Printf("result:%d\n", tempbuf_arrys_len)
					if tempbuf_arrys_len > 1 {
						//有轨迹才执行轨迹的判断
						//AreSegmentsIntersecting 判断两条线段是否相交
						for l := 0; l < tempbuf_arrys_len-1; l++ {
							if AreSegmentsIntersecting(
								LabelByte[0].X, LabelByte[0].Y,
								LabelByte[1].X, LabelByte[1].Y,
								// (tempbuf.arrys[l][0]+tempbuf.arrys[l][2])/2, (tempbuf.arrys[l][1]+tempbuf.arrys[l][3])/2,
								// (tempbuf.arrys[l+1][0]+tempbuf.arrys[l+1][2])/2, (tempbuf.arrys[l+1][1]+tempbuf.arrys[l+1][3])/2,
								(tempbuf.arrys[l][0]+tempbuf.arrys[l][2])/2, tempbuf.arrys[l][1],
								(tempbuf.arrys[l+1][0]+tempbuf.arrys[l+1][2])/2, tempbuf.arrys[l+1][3],
							) {
								//记录成一个人
								keliu++
								jinru := false
								text := "出"
								text2 := ""
								if tempbuf.arrys[0][1]+tempbuf.arrys[0][3] > tempbuf.arrys[tempbuf_arrys_len-1][1]+tempbuf.arrys[tempbuf_arrys_len-1][3] {
									jinru = true
									text = "进"
								}
								if jinru {
									keliu_jin++
								} else {
									keliu_chu++
								}
								cache[event1.TargetInfos[k].Id] = Cache{save: true, t: img.GetTime()}
								attr_info, ok100 := find_attr(&event1.TargetInfos[k], &event2)
								if ok100 {
									// text = text + " " + getmiaoshu(&attr_info)
									text = text + getmiaoshu(&attr_info)
									// fmt.Printf("attr_info %v\n", attr_info)
									if len(text) > 30 {
										text2 = text[32:]
										text = text[:32]
									}
								}
								draw_arry = append(draw_arry, Draw{
									Rectangle: image.Rectangle{
										Min: image.Point{X: int(event1.TargetInfos[k].Box[0]), Y: int(event1.TargetInfos[k].Box[1])},
										Max: image.Point{X: int(event1.TargetInfos[k].Box[2]), Y: int(event1.TargetInfos[k].Box[3])},
									},
									Wcolor: color.RGBA{0xff, 0x00, 0x00, 0xff},
									Point:  image.Point{X: int(event1.TargetInfos[k].Box[2]), Y: int(event1.TargetInfos[k].Box[3])},
									// Text:   fmt.Sprintf("%s,%.2f", v.aiAreas[j].aiModelTypeMapOneToOne.Value, u.TargetInfos[i].Score),
									// Code:   v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value,
									Text:  text,
									Text2: text2,
									Box:   event1.TargetInfos[k].Box,
								})
								//把轨迹画出来
								for m := 0; m < tempbuf_arrys_len-1; m++ {
									img.Line(
										image.Point{X: int((tempbuf.arrys[m][0] + tempbuf.arrys[m][2]) / 2), Y: int((tempbuf.arrys[m][1] + tempbuf.arrys[m][3]) / 2)},
										image.Point{X: int((tempbuf.arrys[m+1][0] + tempbuf.arrys[m][2]) / 2), Y: int((tempbuf.arrys[m+1][1] + tempbuf.arrys[m+1][3]) / 2)},
										// image.Point{X: int((tempbuf.arrys[m][0] + tempbuf.arrys[m][2]) / 2), Y: int(tempbuf.arrys[m][1])},
										// image.Point{X: int((tempbuf.arrys[m+1][0] + tempbuf.arrys[m+1][2]) / 2), Y: int(tempbuf.arrys[m+1][3])},
										color.RGBA{255, 0, 0, 0}, 2,
									)
								}
								break
							}
							if l+1 == tempbuf_arrys_len {
								break
							}
						}
						for k := 0; k < keliu; k++ {
							img.Rectangle(image.Rectangle{
								Min: draw_arry[k].Rectangle.Min,
								Max: draw_arry[k].Rectangle.Max,
							}, color.RGBA{255, 0, 0, 0}, 2)
							img.PutText(draw_arry[k].Text, draw_arry[k].Point, 1, 2, color.RGBA{255, 0, 0, 0}, 2, 40)
							if draw_arry[k].Text2 != "" {
								img.PutText(draw_arry[k].Text2, image.Point{X: draw_arry[k].Point.X, Y: draw_arry[k].Point.Y + 40}, 1, 2, color.RGBA{255, 0, 0, 0}, 2, 40)
							}
						}
						if keliu != 0 {
							img.Line(
								image.Point{X: int(LabelByte[0].X), Y: int(LabelByte[0].Y)},
								image.Point{X: int(LabelByte[1].X), Y: int(LabelByte[1].Y)},
								color.RGBA{255, 0, 0, 0}, 2,
							)
							if _, err := os.Stat(u1.DstPathname); os.IsNotExist(err) {
								//创建目录
								os.MkdirAll(u1.DstPathname, os.ModePerm)
							}
							img.SaveImage(u1.DstFilename)
							fmt.Printf("write %s \n", u1.DstFilename)
						}
					}
				}
				axis := "A" + strconv.Itoa(rec_count+2)
				row := []string{strconv.Itoa(rec_count + 1), strconv.Itoa(keliu_chu), strconv.Itoa(keliu_jin), strconv.Itoa(keliu), u1.DstFilename}
				exefile.SetSheetRow("Sheet1", axis, &row)
				exefile.SetCellHyperLink("Sheet1", axis, row[4], "External", excelize.HyperlinkOpts{
					Display: &row[4],
					Tooltip: &row[4],
				})
			}
			rec_count++
			img.Close()
		} else {
			break
		}
	}
	if err := exefile.SaveAs("./out.xlsx"); err != nil {
		return
	}
}

func main() {
	fmt.Println("guidao work:")
	pub_chan := make(chan gimage.Gimage, 5)

	// ghandler_1 := gmubiaojiance.NewHandler("2", "./qat_0.8822_yolov9-c-metro-converted.transd.INT8.B8.onnx", 0, 0, pub_chan, nil, 1)
	ghandler_1 := gmubiaojiance.NewHandler("2", "./yolo11x-metro_fixed_fujing.transd.onnx", 0, 0, pub_chan, nil, 1)
	defer ghandler_1.Close()

	ghandler_2 := gmubiaojiance.NewHandler("3", "./attr", 0, 0, ghandler_1.GetChan(), nil, 0)
	defer ghandler_2.Close()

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
	srcPath := "../detection/src/"
	dstPath := "../detection/dst/"
	go push_task(srcPath, dstPath, pub_chan)

	//接收线程
	rec_task(ghandler_2.GetChan())

	fmt.Printf("ok\n")

	select {}
}
