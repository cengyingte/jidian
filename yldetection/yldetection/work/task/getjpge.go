package task

import (
	"crypto/tls"
	"image"
	"image/color"
	"snpack/gdo/gimage"
	"time"
	"yldetection/models/mmmm"
	"yldetection/user/protocol"

	"github.com/astaxie/beego/httplib"
)

func GetJpegByte(url string) ([]byte, error) {
	req := httplib.Get(url)
	req.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
	req.SetTimeout(time.Minute, time.Minute*2)
	return req.Bytes()
}

func FoundArea(TargetInfos *protocol.TargetInfo, aiArea AiArea, real_width, real_height int) int {
	for index := 0; index < len(aiArea.aiModelLabelPara); index++ {
		aiModelLabelPara_one := &aiArea.aiModelLabelPara[index]
		if aiModelLabelPara_one.Key != -1 && aiModelLabelPara_one.Key != TargetInfos.ClassID {
			//区域不匹配
			continue
		}
		if aiModelLabelPara_one.AreasMax > 8 {
			continue
		}
		//参考宽和高,转换长宽的比例
		refer_width := aiModelLabelPara_one.Width
		refer_height := aiModelLabelPara_one.Height
		// ws := float64(refer_width) / float64(real_width)
		// hs := float64(refer_height) / float64(real_height)
		ws := float64(real_width) / float64(refer_width)
		hs := float64(real_height) / float64(refer_height)
		areas := aiModelLabelPara_one.Areas
		// for areas_i := 0; areas_i < len(areas); areas_i++ {
		for areas_i := 0; areas_i < aiModelLabelPara_one.AreasMax; areas_i++ {
			// fmt.Printf("src[%d].x %.02f\n", areas_i, areas[areas_i].X)
			// fmt.Printf("src[%d].y %.02f\n", areas_i, areas[areas_i].X)
			areas[areas_i].X = areas[areas_i].X * ws
			areas[areas_i].Y = areas[areas_i].Y * hs
			// fmt.Printf("dst[%d].x %.02f\n", areas_i, areas[areas_i].X)
			// fmt.Printf("dst[%d].y %.02f\n", areas_i, areas[areas_i].X)
		}
		if aiModelLabelPara_one.AreasType == "line" {
			//line 折线
			//跟实线有交错
			//TargetInfos.Box
			//areas
			if InXianduan(areas[:aiModelLabelPara_one.AreasMax], TargetInfos.Box) {
				return index
			}
		} else if aiModelLabelPara_one.AreasType == "quadrilateral" {
			//quadrilateral 多边形
			//跟多边形有交错
			//TargetInfos.Box

			// fmt.Printf("!!!area %v\n", areas[:aiModelLabelPara_one.AreasMax])
			// fmt.Printf("!!!detection %v\n\n", TargetInfos.Box)
			//areas
			if InDuobianxing(areas[:aiModelLabelPara_one.AreasMax], TargetInfos.Box) {
				// fmt.Printf("!!!index %d\n", index)
				return index
			}
		}
	}
	return -1
}

func SetArea(aiArea mmmm.AiModelLabelPara, real_width, real_height int, img gimage.Gimage) (real_rectangle []image.Rectangle) {
	if aiArea.AreasMax > 8 {
		return
	}
	// aiArea.Points = ""

	//参考宽和高,转换长宽的比例
	refer_width := aiArea.Width
	refer_height := aiArea.Height
	ws := float64(real_width) / float64(refer_width)
	hs := float64(real_height) / float64(refer_height)

	// fmt.Printf("ws %.02f\n", ws)
	// fmt.Printf("hs %.02f\n", hs)
	areas := aiArea.Areas
	// for areas_i := 0; areas_i < len(areas); areas_i++ {
	for areas_i := 0; areas_i < aiArea.AreasMax; areas_i++ {
		// fmt.Printf("src[%d].x %.02f\n", areas_i, areas[areas_i].X)
		// fmt.Printf("src[%d].y %.02f\n", areas_i, areas[areas_i].X)
		areas[areas_i].X = areas[areas_i].X * ws
		areas[areas_i].Y = areas[areas_i].Y * hs
		// fmt.Printf("dst[%d].x %.02f\n", areas_i, areas[areas_i].X)
		// fmt.Printf("dst[%d].y %.02f\n", areas_i, areas[areas_i].X)
	}

	if aiArea.AreasType == "line" {
		for i := 0; i < aiArea.AreasMax-1; i++ {
			if i == 0 {
				//区域名字打印
				img.PutText(aiArea.Region, image.Point{X: int(areas[i].X), Y: int(areas[i].Y)}, 1, 3, color.RGBA{0xff, 0x00, 0x00, 0xff}, 2, 40)
			}
			img.Line(image.Point{X: int(areas[i].X), Y: int(areas[i].Y)}, image.Point{X: int(areas[i+1].X), Y: int(areas[i+1].Y)}, color.RGBA{0xff, 0x00, 0x00, 0xff}, 2)
		}
	} else if aiArea.AreasType == "quadrilateral" {
		for i := 0; i < aiArea.AreasMax; i++ {
			if i == 0 {
				//区域名字打印
				img.PutText(aiArea.Region, image.Point{X: int(areas[i].X), Y: int(areas[i].Y)}, 1, 3, color.RGBA{0xff, 0x00, 0x00, 0xff}, 2, 40)
			}
			if i+1 == aiArea.AreasMax {
				//最后一个点,要和第一个点连线
				img.Line(image.Point{X: int(areas[i].X), Y: int(areas[i].Y)}, image.Point{X: int(areas[0].X), Y: int(areas[0].Y)}, color.RGBA{0xff, 0x00, 0x00, 0xff}, 2)
			} else {
				//和下一个点进行连线
				img.Line(image.Point{X: int(areas[i].X), Y: int(areas[i].Y)}, image.Point{X: int(areas[i+1].X), Y: int(areas[i+1].Y)}, color.RGBA{0xff, 0x00, 0x00, 0xff}, 2)
			}
		}
	}

	return
}

func FoundIsArea(TargetInfos *protocol.TargetInfo, when_report protocol.WhenReport_t, real_width, real_height int) bool {

	if when_report.AreasMax != len(when_report.Areas) {
		return false
	}

	//参考宽和高,转换长宽的比例
	refer_width := when_report.AreasWidth
	refer_height := when_report.AreasHeight

	ws := float64(real_width) / float64(refer_width)
	hs := float64(real_height) / float64(refer_height)
	areas := when_report.Areas
	// for areas_i := 0; areas_i < len(areas); areas_i++ {
	for areas_i := 0; areas_i < when_report.AreasMax; areas_i++ {
		// fmt.Printf("src[%d].x %.02f\n", areas_i, areas[areas_i].X)
		// fmt.Printf("src[%d].y %.02f\n", areas_i, areas[areas_i].X)
		areas[areas_i].X = areas[areas_i].X * ws
		areas[areas_i].Y = areas[areas_i].Y * hs
		// fmt.Printf("dst[%d].x %.02f\n", areas_i, areas[areas_i].X)
		// fmt.Printf("dst[%d].y %.02f\n", areas_i, areas[areas_i].X)
	}
	if when_report.AreasType == "line" {
		//line 折线
		//跟实线有交错
		//TargetInfos.Box
		//areas
		if InXianduan(areas[:when_report.AreasMax], TargetInfos.Box) {
			return true
		}
	} else if when_report.AreasType == "quadrilateral" {
		//quadrilateral 多边形
		//跟多边形有交错
		//TargetInfos.Box

		// fmt.Printf("!!!area %v\n", areas[:aiModelLabelPara_one.AreasMax])
		// fmt.Printf("!!!detection %v\n\n", TargetInfos.Box)
		//areas
		if InDuobianxing(areas[:when_report.AreasMax], TargetInfos.Box) {
			// fmt.Printf("!!!index %d\n", index)
			return true
		}
	}

	return false
}
