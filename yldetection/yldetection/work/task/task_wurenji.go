package task

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"os"
	"snpack/gdo/gall/gmubiaojiance"
	"snpack/gdo/gall/videowrite_normal"
	"snpack/gdo/gdata"
	"snpack/gdo/gfilterate"
	"snpack/gdo/ghttpreq"
	"snpack/gdo/gimage"
	"snpack/gdo/gselect"
	"snpack/gdo/gstate"
	"snpack/gdo/gvideo"
	"snpack/gdo/gvideo/videohkoneapi"
	"snpack/gdo/gvideo/videonormal"
	"snpack/gdo/gvideo/videossrpjcapi"
	"snpack/gdo/gvideo/videousb"
	"strconv"
	"strings"
	"time"
	"yldetection/models"
	"yldetection/models/flow"
	"yldetection/models/mmmm"
	"yldetection/user/globe"
	"yldetection/user/protocol"
	"yldetection/work/gps"
	"yldetection/work/manage"
	"yldetection/work/zlm"

	"gitee.com/wulalade/hwpack/loglog"
)

func models_wurenji(id string, img gimage.Gimage, para any) bool {
	if para == nil {
		return false
	}
	if img.IsBig() {
		return false
	}
	doTask, ok := para.(*DoTask)
	if !ok {
		return false
	}
	img_value := img.GetValue()
	reload := false

	//根据下发参数进行识别
	doTask.aihander_mu.Lock()
	for i := 0; i < len(doTask.nodeAiControl.ModelDetail); i++ {
		modelDetail := &doTask.nodeAiControl.ModelDetail[i]
		if modelDetail.Skip != 0 && doTask.add%modelDetail.Skip != 0 {
			// 如果有设置跳帧,按一定帧率过滤
			continue
		}
		code := modelDetail.ModelCode
		aihander, found := doTask.aihanders[code]
		if found {
			detection_value := aihander.DetectionWithBig(img, img.IsBig())
			img_value[code] = gstate.Image_Objetc{
				T:      time.Now(),
				Object: detection_value,
			}
			reload = true
		}
	}
	doTask.aihander_mu.Unlock()

	if reload {
		img.SetValue(img_value)
	}
	return false
}

func found_v_aiAreas_j(aiTask *AiTask, ClassID int) (int, string) {
	index := -1
	index_name := ""
	for i := 0; i < len(aiTask.aiAreas); i++ {
		if ClassID == aiTask.aiAreas[i].aiModelTypeMapOneToOne.Key {
			index = i
			index_name = aiTask.aiAreas[i].aiModelTypeMapOneToOne.Value
			break
		}
	}
	return index, index_name
}

func found_modelDetail_l(modelDetail *protocol.ModelDetail_t, name string) int {
	index := -1
	for i := 0; i < len(modelDetail.ModelTag); i++ {
		if name == modelDetail.ModelTag[i].Name {
			index = i
		}
	}
	return index
}

func when_report_select(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, whenReport mmmm.WHENREPORTTYPE, when_report *protocol.WhenReport_t, l int) {
	//组织
	ccc := k + "_" + strconv.Itoa(TargetInfos.ClassID) + "_" + strconv.Itoa(TargetInfos.Id) + "_" + string(whenReport) + "_" + strconv.Itoa(l)
	//选择处理节点
	if whenReport == mmmm.WHENREPORTTYPE_FIRST {
		when_report_first(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec, ccc, when_report)
	} else if whenReport == mmmm.WHENREPORTTYPE_STOP {
		when_report_stop(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec, ccc, when_report)
	} else if whenReport == mmmm.WHENREPORTTYPE_BEST {
		when_report_best(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec, ccc, when_report)
	} else if whenReport == mmmm.WHENREPORTTYPE_SPORT {
		when_report_sport(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec, ccc)
	} else if whenReport == mmmm.WHENREPORTTYPE_ASSOCIATION_CACHE {

	} else if whenReport == mmmm.WHENREPORTTYPE_STOP2PLATENO {
		when_report_stop2plateno(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec, ccc, when_report)
	} else if whenReport == mmmm.WHENREPORTTYPE_FIRST2LAST {
		when_report_first2last(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec, ccc, when_report)
	} else if whenReport == mmmm.WHENREPORTTYPE_CAR {
		when_report_car(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec, ccc, when_report)
	} else {
		when_report_first(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec, ccc, when_report)
	}

}

func call_wurenji(id string, img gimage.Gimage, para any) bool {
	if para == nil {
		return false
	}
	if img.IsBig() {
		return false
	}
	doTask, ok := para.(*DoTask)
	if !ok {
		return false
	}
	if doTask.add == 0 {
		doTask.t = time.Now()
	}

	//帧数统计
	doTask.add++
	second := int(time.Since(doTask.t).Seconds())
	if second != 0 {
		doTask.fps = doTask.add / second
		fmt.Printf("camera[%d] : fps %d ,expend\n", doTask.index_num, doTask.fps)
	}

	doTask.aihander_mu.Lock()
	nodeAiControl := doTask.nodeAiControl
	doTask.aihander_mu.Unlock()

	//这里做处理
	value := img.GetValue()
	if value == nil {
		return false
	}
	imgtime := img.GetTime()

	var full_name string
	var draw_arry []Draw

	for modelDetail_num := 0; modelDetail_num < len(nodeAiControl.ModelDetail); modelDetail_num++ {
		modelDetail := &nodeAiControl.ModelDetail[modelDetail_num]
		object, ok := value[modelDetail.ModelCode]
		if !ok {
			continue
		}
		u := protocol.TargetRec{}
		err := json.Unmarshal([]byte(object.Object), &u)
		if err == nil {
			doTask.aihander_mu.Lock()
			v := doTask.aiTasksWithCode[modelDetail.ModelCode]
			doTask.aihander_mu.Unlock()
			for i := 0; i < u.Num; i++ {
				aiAreas_index, j_name := found_v_aiAreas_j(&v, u.TargetInfos[i].ClassID)
				if aiAreas_index < 0 {
					continue
				}
				//反查和modelDetail有没有对应上的关系是在哪里
				// modelTag_index := found_modelDetail_l(modelDetail, j_name)
				modelTag_index := found_modelDetail_l(modelDetail, v.aiModel.Code+"_"+j_name)
				if modelTag_index < 0 {
					continue
				}
				//绘制
				// if !modelDetail.ModelTag[modelTag_index].DisableDraw {
				if v.aiAreas[aiAreas_index].aiModelTypeMapOneToOne.Draw {
					draw_arry = append(draw_arry, Draw{
						Rectangle: image.Rectangle{
							Min: image.Point{X: int(u.TargetInfos[i].Box[0]), Y: int(u.TargetInfos[i].Box[1])},
							Max: image.Point{X: int(u.TargetInfos[i].Box[2]), Y: int(u.TargetInfos[i].Box[3])},
						},
						Wcolor: color.RGBA{0xff, 0x00, 0x00, 0xff},
						Point:  image.Point{X: int(u.TargetInfos[i].Box[2]), Y: int(u.TargetInfos[i].Box[3])},
						Text:   fmt.Sprintf("%s,%.2f", v.aiAreas[aiAreas_index].aiModelTypeMapOneToOne.Value, u.TargetInfos[i].Score),
						//Text: fmt.Sprintf("%s,%.2f", j_name, u.TargetInfos[i].Score),
						Code: v.aiModel.Code + "_" + j_name,
					})
				}
				whenReport := mmmm.WHENREPORTTYPE("")
				if len(modelDetail.ModelTag[modelTag_index].WhenReport) == 0 {
					// 上报方式切换
					whenReport = v.aiAreas[aiAreas_index].aiModelTypeMapOneToOne.WhenReport
					when_report_select(img, doTask, &u.TargetInfos[i], modelDetail.ModelCode, &v, aiAreas_index, &imgtime, &full_name, &u, whenReport, nil, 0)

				} else {
					for l := 0; l < len(modelDetail.ModelTag[modelTag_index].WhenReport); l++ {
						// 上报方式切换
						whenReport = mmmm.WHENREPORTTYPE(modelDetail.ModelTag[modelTag_index].WhenReport[l].Name)
						when_report_select(img, doTask, &u.TargetInfos[i], modelDetail.ModelCode, &v, aiAreas_index, &imgtime, &full_name, &u, whenReport, &modelDetail.ModelTag[modelTag_index].WhenReport[l], l)
					}

				}

			}
		}
	}
	//画框
	for i := 0; i < len(draw_arry); i++ {
		//xqm 修改框的大小
		img.Rectangle(draw_arry[i].Rectangle, draw_arry[i].Wcolor, 2)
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

func found_code(code string, nodeAiControl *protocol.NodeAiControl) bool {
	for i := 0; i < len(nodeAiControl.ModelDetail); i++ {
		if nodeAiControl.ModelDetail[i].ModelCode == code {
			return true
		}
	}
	return false
}

func autoload(doTask *DoTask, nodeAiControl *protocol.NodeAiControl) {
	//模型预加载
	doTask.aihander_mu.Lock()
	//先遍历模型，关掉没有使用的模型
	for codekey, hander := range doTask.aihanders {
		found := found_code(codekey, nodeAiControl)
		loglog.Handler.Info("codekey %s found %v", codekey, found)
		if !found {
			//没找到对应模型 关闭
			hander.Close()
			hander = nil
			delete(doTask.aihanders, codekey)
			loglog.Handler.Info("codekey %s found close", codekey)
		}
	}
	//加载对应未加载的模型
	for i := 0; i < len(nodeAiControl.ModelDetail); i++ {
		modelDetail := &nodeAiControl.ModelDetail[i]
		code := modelDetail.ModelCode
		_, found := doTask.aihanders[code]
		if !found {
			aiModel, err := flow.GetAutoFoundAiModel(0, code)

			if err == nil && aiModel.AiModelType.Path != "" {
				loglog.Handler.Info("codekey %s loading", code)

				//初始化对应的算法模型
				doTask.aihander_mu.Unlock() //临时把锁解开

				if modelDetail.UnuseTracker == 0 {
					//默认追踪是飞行器
					modelDetail.UnuseTracker = 2
				} else if modelDetail.UnuseTracker == 65535 {
					//65535是禁止追踪
					modelDetail.UnuseTracker = 0
				}
				newModel := gmubiaojiance.OneHandler(code, aiModel.AiModelType.Path, int(doTask.index_num), modelDetail.UnuseTracker, 0)
				doTask.aihander_mu.Lock() //重新把锁锁上
				doTask.aihanders[code] = newModel

				//map添加
				var aiTask AiTask
				aiModelTypeMapOneToOnes := aiModel.Get()
				for j := 0; j < len(aiModelTypeMapOneToOnes); j++ {
					//查找对应模型的阈值,并设置
					modelTag_index := found_modelDetail_l(modelDetail, code+"_"+aiModelTypeMapOneToOnes[j].Value)
					if modelTag_index >= 0 && modelDetail.ModelTag[modelTag_index].Confidence > 0 && modelDetail.ModelTag[modelTag_index].Confidence < 1 {
						aiModelTypeMapOneToOnes[j].Score = modelDetail.ModelTag[modelTag_index].Confidence
					}
					//添加到汇总
					aiArea := AiArea{
						aiModelTypeMapOneToOne: aiModelTypeMapOneToOnes[j],
					}
					aiTask.aiAreas = append(aiTask.aiAreas, aiArea)
				}
				aiTask.aiModel = aiModel
				doTask.aiTasksWithCode[code] = aiTask

				loglog.Handler.Info("codekey %s loading end", code)
			}
		}
	}
	doTask.aihander_mu.Unlock()
}

func autoclose(doTask *DoTask) {
	doTask.aihander_mu.Lock()
	//先遍历模型，关掉没有使用的模型
	for codekey, hander := range doTask.aihanders {
		hander.Close()
		hander = nil
		delete(doTask.aihanders, codekey)
		loglog.Handler.Info("codekey %s found close", codekey)
	}
	doTask.aihander_mu.Unlock()
}

// 视频分析
func task_wurenji(index_num uint) {

	aiScene, err := mmmm.GetAiSceneByID((index_num), true)
	if err != nil {
		loglog.Handler.Info("scene[%d] GetAiSceneByID err : %v", index_num, err)
		return
	}
	if len(aiScene.AiModelLabel) == 0 {
		loglog.Handler.Info("scene[%d] AiModelLabel is 0", index_num)
		return
	}

	loglog.Handler.Info("task!!!!")

	var g gvideo.Gvideo
	doTask := DoTask{
		aiTasks:         make(map[int]AiTask),
		index_num:       index_num,
		cache:           map[string]Cache{},
		lastClean:       time.Now(),
		clientId:        globe.GetMqttClientId(),
		deviceId:        aiScene.Code, //场景编码
		lastCacheSave:   time.Now().Add(-time.Hour),
		aihanders:       make(map[string]*gmubiaojiance.Handler),
		aiTasksWithCode: make(map[string]AiTask),
	}

	for i := 0; i < len(aiScene.AiModelLabel); i++ {
		aiTask := AiTask{
			aiModelLabel: &aiScene.AiModelLabel[i],
			aiAreas:      make([]AiArea, 0),
			areas:        make([]mmmm.AiModelLabelPara, 0),
		}
		aiModel, err := mmmm.GetAiModelByID(aiTask.aiModelLabel.AiModelID)
		if err != nil {
			if aiTask.aiModelLabel.AiModelID == 0 {
				//如果等于0的时候做特殊处理
				aiModel, err = flow.GetAutoFoundAiModel(aiTask.aiModelLabel.Num, aiTask.aiModelLabel.Code)
				if err != nil {
					loglog.Handler.Info("GetAutoFoundAiModel err %v", err)
					continue
				}
				if strings.HasPrefix(aiModel.Code, "auto_filterate") {
					aiTask.aiModelLabel.Interval = 0
					loglog.Handler.Info("scene[%d] GetAutoFoundAiModel aiModel %+v", index_num, aiModel)
				}
			} else {
				continue
			}
		}
		aiTask.aiModel = aiModel
		num := aiTask.aiModelLabel.Num

		if num == 1 {
			//视频分析的第一个必须是mmmm.BASETYPE_CAMERA
			if aiTask.aiModel.BaseType != mmmm.BASETYPE_CAMERA {
				loglog.Handler.Info("scene[%d] aiModel BaseType is not BASETYPE_CAMERA", index_num)
				return
			}

			if aiTask.aiModel.ConnectType == 0 {
				g = videonormal.NewVideo(aiTask.aiModel.Rtsp, nil)
				aiTask.dst = g.GetChan()
				doTask.stream = aiTask.aiModel.Rtsp
			} else if aiTask.aiModel.ConnectType == 1 {
				g = videonormal.NewVideo(aiTask.aiModel.Rtmp, nil)
				aiTask.dst = g.GetChan()
				doTask.stream = aiTask.aiModel.Rtmp
			} else if aiTask.aiModel.ConnectType == 2 {
				g = videonormal.NewVideo(aiTask.aiModel.Hls, nil)
				aiTask.dst = g.GetChan()
				doTask.stream = aiTask.aiModel.Hls
			} else if aiTask.aiModel.ConnectType == 3 {
				g = esdk_NewVideo(aiTask.aiModel.Edgsdk)
				//g = videonormal.NewVideo(aiTask.aiModel.Hls, nil)
				aiTask.dst = g.GetChan()

				// doTask.stream = aiTask.aiModel.Edgsdk
			} else if aiTask.aiModel.ConnectType == 4 {
				g = videousb.NewVideo(aiTask.aiModel.Usb, nil)
				aiTask.dst = g.GetChan()
				g.SetOther(gstate.Video_SOURCEWIDTH, aiTask.aiModel.Width)
				g.SetOther(gstate.Video_SOURCEHEIGHT, aiTask.aiModel.Height)
				g.SetOther(gstate.Video_SOURCEFPS, aiTask.aiModel.Fps)
				doTask.stream = aiTask.aiModel.Usb
			} else if aiTask.aiModel.ConnectType == 6 {
				g = videohkoneapi.NewVideo(aiTask.aiModel.HikOpenApiUrl, nil)
				aiTask.dst = g.GetChan()
				doTask.stream = aiTask.aiModel.HikOpenApiUrl
			} else if aiTask.aiModel.ConnectType == 7 {
				g = videossrpjcapi.NewVideo(aiTask.aiModel.SsrpjcApiUrl, nil)
				aiTask.dst = g.GetChan()
				doTask.stream = aiTask.aiModel.SsrpjcApiUrl
			} else {
				g = videonormal.NewVideo(aiTask.aiModel.Rtsp, nil)
				aiTask.dst = g.GetChan()
				doTask.stream = aiTask.aiModel.Rtsp
			}
			//loglog.Handler.Info("aiTask.aiModel.ConnectType %d !!!!", aiTask.aiModel.ConnectType)
			if aiTask.aiModel.NoAuto {
				g.SetOther(gstate.Video_AUTORECONNECT, false)
			}
			doTask.back_stream = aiTask.aiModel.BackStream
			doTask.addGps = aiTask.aiModel.AddGps
			doTask.addArea = aiTask.aiModel.AddArea
			doTask.connectType = aiTask.aiModel.ConnectType
			doTask.addTime = aiTask.aiModel.AddTime
		} else {
			if aiTask.aiModel.BaseType == mmmm.BASETYPE_CLOUDMODEL {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					//云端算法处理
					isOut := true
					if i+1 == len(aiScene.AiModelLabel) {
						isOut = false
					}
					gdata_handler := gdata.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, &doTask, models_wurenji)
					if isOut {
						aiTask.dst = gdata_handler.GetChan()
					}
				}
			} else if aiTask.aiModel.BaseType == mmmm.BASETYPE_DATA {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					//数据处理逻辑,一般情况下一个场景只会有一个数据处理逻辑
					isOut := true
					if i+1 == len(aiScene.AiModelLabel) {
						isOut = false
					}
					gdata_handler := gdata.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, &doTask, call_wurenji)
					if isOut {
						aiTask.dst = gdata_handler.GetChan()
					}
					doTask.mqttSwitch = aiTask.aiModel.MqttSwitch
				}
			} else if aiTask.aiModel.BaseType == mmmm.BASETYPE_OUTRTMP {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					//视频流输出,一般情况下一个场景只会有一个视频流输出
					isOut := true
					if i+1 == len(aiScene.AiModelLabel) {
						isOut = false
					}
					// imei := ""
					// if index_num != 1 {
					// 	imei = strconv.Itoa(int(index_num))
					// }
					// out_handler := videowrite_normal.NewHandler(strconv.Itoa(num), rtmppipe("", imei), "", float64(aiTask.aiModelLabel.Interval), last.dst, nil, isOut)
					if (doTask.connectType == 3 || doTask.connectType == 4) && last.aiModel.BaseType != mmmm.BASETYPE_DATA {
						//只有ESDK,USB才会有直接录制原始视频的需求
						aiModelLabelParaWithStream := aiTask.aiModelLabel.GetAiModelLabelParaWithStream()
						out_handler := videowrite_normal.NewHandler(strconv.Itoa(num), creat_pipe_esdk_source("", int(index_num), &aiModelLabelParaWithStream), "", float64(aiTask.aiModelLabel.Interval), last.dst, nil, isOut)
						if aiModelLabelParaWithStream.Stream_3 || aiModelLabelParaWithStream.Stream_4 {
							if aiModelLabelParaWithStream.Stream_3 {
								flow.OneStream(index_num, aiTask.aiModel.ID, aiTask.aiModelLabel.ID, true, 3, "")
							}
							if aiModelLabelParaWithStream.Stream_4 {
								flow.OneStream(index_num, aiTask.aiModel.ID, aiTask.aiModelLabel.ID, true, 4, "")
							}
							out_handler.Start()
						}
						if isOut {
							aiTask.dst = out_handler.GetChan()
						}
						// loglog.Handler.Info("!!!!!!!!!!!!!!!!esdk原始视频保存")
					} else {
						// loglog.Handler.Info("!!!!!!!!!!!!!!!!推理视频保存")
						aiModelLabelParaWithStream := aiTask.aiModelLabel.GetAiModelLabelParaWithStream()
						pipe_stream := creat_pipe("", int(index_num), &aiModelLabelParaWithStream)
						out_handler := videowrite_normal.NewHandler(strconv.Itoa(num), pipe_stream, "", float64(aiTask.aiModelLabel.Interval), last.dst, nil, isOut)
						if aiModelLabelParaWithStream.Stream_1 || aiModelLabelParaWithStream.Stream_2 {
							out_handler.Start()
							//loglog.Handler.Info("!!!!!!!!!!!!!!!!推理视频保存 开始保存")
							loglog.Handler.Info("!!!!!!!!!!!!!!!!推理视频保存 开始保存 %s", pipe_stream)
						}
						// loglog.Handler.Info("!!!!!!!!!!!!!!!!推理视频保存 out_handler %v,src %s", out_handler, aiTask.aiModelLabel.Paras)
						if aiModelLabelParaWithStream.Stream_3 && doTask.stream != "" {
							go zlm.ZlmAddStreamProxy("live", fmt.Sprintf("%d03", index_num), doTask.stream, false, true)
						}
						if aiModelLabelParaWithStream.Stream_4 && doTask.back_stream != "" {
							go zlm.ZlmAddStreamProxy("live", fmt.Sprintf("%d04", index_num), doTask.back_stream, false, true)
						}
						if isOut {
							aiTask.dst = out_handler.GetChan()
						}
					}
				}
			} else if aiTask.aiModel.BaseType == mmmm.BASETYPE_HTTP {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					isOut := true
					if i+1 == len(aiScene.AiModelLabel) {
						isOut = false
					}
					//http请求
					ghttpreq_handler := ghttpreq.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, aiTask.aiModelLabel.Paras, aiTask.aiModelLabel.Interval, aiTask.aiModel.Code)
					if isOut {
						aiTask.dst = ghttpreq_handler.GetChan()
					}
				}
			} else if aiTask.aiModel.BaseType == mmmm.BASETYPE_DECISION {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					isOut := true
					if i+1 == len(aiScene.AiModelLabel) {
						isOut = false
					}
					//选择器
					gselect_handler := gselect.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, aiTask.aiModelLabel.Paras, aiTask.aiModelLabel.Interval, aiTask.aiModel.Code)
					if isOut {
						aiTask.dst = gselect_handler.GetChan()
					}
				}
			} else if aiTask.aiModel.BaseType == mmmm.BASETYPE_FILTERATE {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					isOut := true
					if i+1 == len(aiScene.AiModelLabel) {
						isOut = false
					}
					//选择器
					gfilterate_handler := gfilterate.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, aiTask.aiModelLabel.Paras, aiTask.aiModelLabel.Interval, aiTask.aiModel.Code)
					if isOut {
						aiTask.dst = gfilterate_handler.GetChan()
					}
				}
			} else if aiTask.aiModel.BaseType == mmmm.BASETYPE_ADDTIME {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					isOut := true
					if i+1 == len(aiScene.AiModelLabel) {
						isOut = false
					}
					if doTask.addTime {
						doTask.addTime = false
					}
					gdata_handler_2 := gdata.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, &doTask, call_draw)
					if isOut {
						aiTask.dst = gdata_handler_2.GetChan()
					}
				}
			} else if aiTask.aiModel.BaseType == mmmm.BASETYPE_SAVEIMAGE {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					isOut := true
					if i+1 == len(aiScene.AiModelLabel) {
						isOut = false
					}
					gdata_handler_2 := gdata.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, &doTask, call_save)
					if isOut {
						aiTask.dst = gdata_handler_2.GetChan()
					}

					gdata_handler_2.SetBig(aiTask.aiModelLabel.ImageType)
					gdata_handler_2.SetInterval(aiTask.aiModelLabel.Interval)
				}
			}
		}

		doTask.aiTasks[num] = aiTask
	}

	//赋值给外部
	doTask.g = g

	//退出的时候执行
	defer func() {
		if g != nil {
			g.Close()
		}
	}()

	//开始启动识别
	go g.Start()

	//等待外部结束
	for {
		ch_type, ch_value := manage.WaitIndexCmdAndStop(doTask.deviceId)
		loglog.Handler.Info("scene[%d] GetAiSceneByID WaitIndexCmdAndStop ch_type:%v,ch_value:%+v", index_num, ch_type, ch_value)
		switch ch_type {
		case manage.VALUETYPE_STOP:
			break
		case manage.VALUETYPE_RELOAD:
			go func() {
				task_wurenji(index_num)
			}()
			break
		case manage.VALUETYPE_CMD:
			if found_value, found := ch_value["start"]; found {
				var nodeAiControl protocol.NodeAiControl
				err := protocol.DecodeCmd([]byte(found_value), &nodeAiControl)
				if err == nil {
					doTask.taskId = nodeAiControl.TaskId

					models.AddNewTask(uint(index_num), time.Now().UnixMilli(), doTask.taskId)

					//模型预加载
					autoload(&doTask, &nodeAiControl)
					//开始识别
					doTask.nodeAiControl = nodeAiControl
				}

			} else if found_value, found := ch_value["stop"]; found {
				var nodeAiControl protocol.NodeAiControl
				err := protocol.DecodeCmd([]byte(found_value), &nodeAiControl)
				if err == nil {
					doTask.taskId = nodeAiControl.TaskId

					models.AddNewTask(uint(index_num), time.Now().UnixMilli(), doTask.taskId)

					//模型加载删除
					autoclose(&doTask)
					//关闭识别
					doTask.nodeAiControl = nodeAiControl
				}
			} else if found_value, found := ch_value["edit"]; found {
				var nodeAiControl protocol.NodeAiControl
				err := protocol.DecodeCmd([]byte(found_value), &nodeAiControl)
				if err == nil {
					//模型预加载
					autoload(&doTask, &nodeAiControl)
				}
			}
		}
	}
}
