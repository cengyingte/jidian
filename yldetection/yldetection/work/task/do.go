package task

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"os"
	"snpack/gdo/gall"
	"snpack/gdo/gimage"
	"snpack/gdo/gstate"
	"strconv"
	"strings"
	"time"
	"yldetection/internal/noqM"
	"yldetection/models/mmmm"
	"yldetection/user/globe"
	"yldetection/user/protocol"
	"yldetection/work/gps"
)

func auto_name(doTask *DoTask, nowtime *time.Time) string {
	path := all_path
	path2 := fmt.Sprintf("/%s_%02d%02d/%d", nowtime.Format("20060102"), nowtime.Hour(), nowtime.Minute()-nowtime.Minute()%5, doTask.index_num)
	if _, err := os.Stat(path + path2); os.IsNotExist(err) {
		//创建目录
		os.MkdirAll(path+path2, os.ModePerm)
	}
	name := strings.Replace(nowtime.Format("20060102_150405.000"), ".", "_", -1)
	return fmt.Sprintf("%s/%s.jpg", path+path2, name)
}
func auto_name_big(doTask *DoTask, nowtime *time.Time) string {
	path := all_path
	path2 := fmt.Sprintf("/%s_%02d%02d/%d", nowtime.Format("20060102"), nowtime.Hour(), nowtime.Minute()-nowtime.Minute()%5, doTask.index_num)
	if _, err := os.Stat(path + path2); os.IsNotExist(err) {
		//创建目录
		os.MkdirAll(path+path2, os.ModePerm)
	}
	name := strings.Replace(nowtime.Format("20060102_150405.000"), ".", "_", -1)
	return fmt.Sprintf("%s/%s_big.jpg", path+path2, name)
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

func call(id string, img gimage.Gimage, para any) bool {
	if para == nil {
		return false
	}
	if img.IsBig() {
		return call_big(id, img, para)
		//return false
	}
	doTask, ok := para.(*DoTask)
	if !ok {
		return false
	}
	if doTask.add == 0 {
		doTask.t = time.Now()
	}
	doTask.add++
	second := int(time.Since(doTask.t).Seconds())
	if second != 0 {
		doTask.fps = doTask.add / second
		fmt.Printf("camera[%d] : fps %d ,expend\n", doTask.index_num, doTask.fps)
	}
	//这里做处理
	value := img.GetValue()
	if value == nil {
		return false
	}
	imgtime := img.GetTime()
	var full_name string
	var draw_arry []Draw
	for k, v := range doTask.aiTasks {
		// order := v.aiModelLabel.Order
		// object, ok := value[strconv.Itoa(order)]
		object, ok := value[strconv.Itoa(k)]
		if !ok {
			continue
		}
		// fmt.Printf("value[%s] : %s\n", v.aiModel.Name, object.Object)
		u := protocol.TargetRec{}
		err := json.Unmarshal([]byte(object.Object), &u)
		if err == nil {
			//识别的数据内容
			for i := 0; i < u.Num; i++ {
				for j := 0; j < len(v.aiAreas); j++ {
					if u.TargetInfos[i].ClassID != v.aiAreas[j].aiModelTypeMapOneToOne.Key {
						continue
					}
					//记录需要画框的
					if v.aiAreas[j].aiModelTypeMapOneToOne.Draw {
						draw_arry = append(draw_arry, Draw{
							Rectangle: image.Rectangle{
								Min: image.Point{X: int(u.TargetInfos[i].Box[0]), Y: int(u.TargetInfos[i].Box[1])},
								Max: image.Point{X: int(u.TargetInfos[i].Box[2]), Y: int(u.TargetInfos[i].Box[3])},
							},
							Wcolor: color.RGBA{0xff, 0x00, 0x00, 0xff},
							Point:  image.Point{X: int(u.TargetInfos[i].Box[2]), Y: int(u.TargetInfos[i].Box[3])},
							//Text:   fmt.Sprintf("%s,%.2f", v.aiAreas[j].aiModelTypeMapOneToOne.Value, u.TargetInfos[i].Score),
							// Text: fmt.Sprintf("%s,%d,%.2f", v.aiAreas[j].aiModelTypeMapOneToOne.Remarks, u.TargetInfos[i].Id, u.TargetInfos[i].Score),
							Text: fmt.Sprintf("%s,%.2f", v.aiAreas[j].aiModelTypeMapOneToOne.Remarks, u.TargetInfos[i].Score),
							Code: v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value,
						})
					}
					if v.aiAreas[j].aiModelTypeMapOneToOne.Disable {
						continue
					}

					ccc := strconv.Itoa(k) + "_" + strconv.Itoa(u.TargetInfos[i].ClassID) + "_" + strconv.Itoa(u.TargetInfos[i].Id) + "_" + string(v.aiAreas[j].aiModelTypeMapOneToOne.WhenReport)

					if v.aiAreas[j].aiModelTypeMapOneToOne.WhenReport == mmmm.WHENREPORTTYPE_FIRST {
						when_report_first(img, doTask, &u.TargetInfos[i], strconv.Itoa(k), &v, j, &imgtime, &full_name, &u, ccc, nil)
					} else if v.aiAreas[j].aiModelTypeMapOneToOne.WhenReport == mmmm.WHENREPORTTYPE_STOP {
						when_report_stop(img, doTask, &u.TargetInfos[i], strconv.Itoa(k), &v, j, &imgtime, &full_name, &u, ccc, nil)
					} else if v.aiAreas[j].aiModelTypeMapOneToOne.WhenReport == mmmm.WHENREPORTTYPE_BEST {
						when_report_best(img, doTask, &u.TargetInfos[i], strconv.Itoa(k), &v, j, &imgtime, &full_name, &u, ccc, nil)
					} else if v.aiAreas[j].aiModelTypeMapOneToOne.WhenReport == mmmm.WHENREPORTTYPE_SPORT {
						when_report_sport(img, doTask, &u.TargetInfos[i], strconv.Itoa(k), &v, j, &imgtime, &full_name, &u, ccc)
					} else if v.aiAreas[j].aiModelTypeMapOneToOne.WhenReport == mmmm.WHENREPORTTYPE_ASSOCIATION_CACHE {

					} else if v.aiAreas[j].aiModelTypeMapOneToOne.WhenReport == mmmm.WHENREPORTTYPE_STOP2PLATENO {
						when_report_stop2plateno(img, doTask, &u.TargetInfos[i], strconv.Itoa(k), &v, j, &imgtime, &full_name, &u, ccc, nil)
					} else if v.aiAreas[j].aiModelTypeMapOneToOne.WhenReport == mmmm.WHENREPORTTYPE_FIRST2LAST {
						when_report_first2last(img, doTask, &u.TargetInfos[i], strconv.Itoa(k), &v, j, &imgtime, &full_name, &u, ccc, nil)
					} else if v.aiAreas[j].aiModelTypeMapOneToOne.WhenReport == mmmm.WHENREPORTTYPE_CAR {
						when_report_car(img, doTask, &u.TargetInfos[i], strconv.Itoa(k), &v, j, &imgtime, &full_name, &u, ccc, nil)
					} else {
						when_report_first(img, doTask, &u.TargetInfos[i], strconv.Itoa(k), &v, j, &imgtime, &full_name, &u, ccc, nil)
					}
				}
			}

		}
	}

	//画框
	for i := 0; i < len(draw_arry); i++ {
		// img.Rectangle(draw_arry[i].Rectangle, draw_arry[i].Wcolor, 1)
		//xqm 修改框的大小
		img.Rectangle(draw_arry[i].Rectangle, draw_arry[i].Wcolor, 2)
		// img.PutText(draw_arry[i].text, draw_arry[i].point,
		// 	1, 3, draw_arry[i].w_color, 2)
		// img.PutText(draw_arry[i].Text, draw_arry[i].Point,
		// 	1, 1.5, draw_arry[i].Wcolor, 1)
		img.PutText(draw_arry[i].Text, draw_arry[i].Point,
			1, 2, draw_arry[i].Wcolor, 2, 40)
	}

	//字符叠加
	if doTask.addTime {
		img.PutText(img.GetTime().Format("2006-01-02 15:04:05.000"), image.Pt(10, 50),
			1, 3, color.RGBA{0xff, 0x00, 0x00, 0xff}, 2, 40)
	}
	if doTask.addGps {
		/*gps*/
		rmc := gps.GetRMC()
		img.PutText(fmt.Sprintf("lat:%3.6f lon:%3.6f", rmc.Latitude, rmc.Longitude), image.Pt(10, 100),
			1, 3, color.RGBA{0xff, 0x00, 0x00, 0xff}, 2, 40)
		img.PutText(fmt.Sprintf("%3.2fkm/h", rmc.Speed*1.852), image.Pt(10, 150),
			1, 3, color.RGBA{0xff, 0x00, 0x00, 0xff}, 2, 40)
	}
	if doTask.addArea {
		// fmt.Printf("doTask.addArea\n")
		// start_time := time.Now()
		//绘制识别区域
		for _, v := range doTask.aiTasks {
			if len(v.areas) == 0 {
				continue
			}
			// fmt.Printf("doTask.addArea len(v.aiAreas) %d,%v\n", len(v.areas), v.areas)
			for j := 0; j < len(v.areas); j++ {
				SetArea(v.areas[j], img.GetWidth(), img.GetHeight(), img)
				// fmt.Printf("doTask.addArea k[%v][%d] %d\n", k, j, time.Since(start_time).Milliseconds())
			}
			// fmt.Printf("doTask.addArea k[%v]end %d\n", k, time.Since(start_time).Milliseconds())
		}
	}
	//mqtt推送开关
	if doTask.mqttSwitch {
		if len(draw_arry) != 0 || len(draw_arry) != doTask.detection_num {
			doTask.detection_num = len(draw_arry)
			draw_arry_byte, _ := protocol.EncodeCmd(draw_arry)
			go func() {
				var nodeCon_Data protocol.NodeCon_Data
				nodeCon_Data.ClientId = doTask.clientId
				nodeCon_Data.DeviceId = doTask.deviceId
				nodeCon_Data.CmdType = protocol.D_Node_Data
				nodeCon_Data.Data = string(draw_arry_byte)
				//nodeCon_Data.Data = draw_arry_byte
				nodeCon_Data.ProductId = globe.GetProductId()
				nodeCon_Data_buf, _ := protocol.EncodeCmd(nodeCon_Data)
				noqM.PubMsgStr(noqM.GetNoQmsg(noqM.PLATFORM_SEND), nodeCon_Data_buf)
			}()
		}
	}

	if doTask.lastClean.Add(time.Minute * 3).Before(img.GetTime()) {
		for temp_k, temp_v := range doTask.cache {
			//删除不必要的数据
			if temp_v.t.Add(time.Minute * 2).Before(img.GetTime()) {
				if temp_v.whenReport == mmmm.WHENREPORTTYPE_BEST {
					temp_v.savebest_remove(int(doTask.index_num), img.GetWidth(), img.GetHeight(), doTask.taskId)
				} else if temp_v.whenReport == mmmm.WHENREPORTTYPE_FIRST2LAST {
					temp_v.savefirst2last_remove(int(doTask.index_num), img.GetWidth(), img.GetHeight(), doTask.taskId)
				} else if temp_v.whenReport == mmmm.WHENREPORTTYPE_CAR {
					temp_v.savefirst2last_remove(int(doTask.index_num), img.GetWidth(), img.GetHeight(), doTask.taskId)
				}
				delete(doTask.cache, temp_k)
			}
		}
		doTask.lastClean = img.GetTime()
	}

	if doTask.lastCacheSave.Add(time.Minute * 3).Before(img.GetTime()) {
		//删除图片
		os.Remove(GetImagePath(doTask.index_num))
		img.SaveImage(GetImagePath(doTask.index_num))
		doTask.lastCacheSave = img.GetTime()
	}
	return false
}

func call_big(id string, img gimage.Gimage, para any) bool {
	doTask, ok := para.(*DoTask)
	if !ok {
		return false
	}
	//这里做处理
	value := img.GetValue()
	if value == nil {
		return false
	}
	// var dj_callback gstate.DJ_MediaCallBackType
	var dj_callback gstate.DJ_Description
	dj_object, dj_ok := value["dj"]
	if dj_ok {
		gall.DecodeCmd([]byte(dj_object.Object), &dj_callback)
	}
	imgtime := img.GetTime()
	var full_name string
	for k, v := range doTask.aiTasks {
		// order := v.aiModelLabel.Order
		// object, ok := value[strconv.Itoa(order)]
		object, ok := value[strconv.Itoa(k)]
		if !ok {
			continue
		}
		// fmt.Printf("value[%s] : %s\n", v.aiModel.Name, object.Object)

		// if full_name == "" {
		// 	full_name = auto_name_big(doTask, &object.T)
		// 	img.SaveImage(full_name)
		// 	loglog.Handler.Info("name %s ,object %s", full_name, object.Object)
		// }
		u := protocol.TargetRec{}
		err := json.Unmarshal([]byte(object.Object), &u)
		if err == nil {
			//识别的数据内容
			for i := 0; i < u.Num; i++ {
				for j := 0; j < len(v.aiAreas); j++ {
					if u.TargetInfos[i].ClassID != v.aiAreas[j].aiModelTypeMapOneToOne.Key {
						continue
					}
					if v.aiAreas[j].aiModelTypeMapOneToOne.Disable {
						continue
					}
					if v.aiAreas[j].aiModelTypeMapOneToOne.WhenReport == mmmm.WHENREPORTTYPE_FIRST {
						// when_report_first_big(img, doTask, &u.TargetInfos[i], k, &v, j, &object.T, &full_name, &u, &dj_callback)
						when_report_first_big(img, doTask, &u.TargetInfos[i], k, &v, j, &imgtime, &full_name, &u, &dj_callback)
					}
				}
			}
		}
	}

	if doTask.lastClean_2.Add(time.Minute * 2).Before(img.GetTime()) {
		doTask.lastClean_2 = img.GetTime()
	}

	return false
}
