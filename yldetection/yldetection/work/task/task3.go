package task

import (
	"fmt"
	"os"
	"snpack/gcv"
	"snpack/gdo/gall"
	"snpack/gdo/gall/gmubiaojiance"
	"snpack/gdo/gdata"
	"snpack/gdo/gfilterate"
	"snpack/gdo/ghttpreq"
	"snpack/gdo/gimage"
	"snpack/gdo/gimage/imagenormal"
	"snpack/gdo/gselect"
	"strconv"
	"strings"
	"time"
	"yldetection/internal/noqM"
	"yldetection/models/flow"
	"yldetection/models/mmmm"
	"yldetection/work/manage"
	"yldetection/work/savejpg"
	"yldetection/work/zlm"

	"gitee.com/wulalade/hwpack/loglog"
)

// 抓拍分析
func task3(index_num uint) {

	aiScene, err := mmmm.GetAiSceneByID((index_num), true)
	if err != nil {
		loglog.Handler.Info("scene[%d] GetAiSceneByID err : %v", index_num, err)
		return
	}
	if len(aiScene.AiModelLabel) == 0 {
		loglog.Handler.Info("scene[%d] AiModelLabel is 0", index_num)
		return
	}
	loglog.Handler.Info("task3 scene[%d] run %s", index_num, string(gall.EncodePackIndent(aiScene.AiModelLabel)))

	doTask := DoTask{
		aiTasks:   make(map[int]AiTask),
		index_num: index_num,
		cache:     map[string]Cache{},
		lastClean: time.Now(),
		deviceId:  aiScene.Code, //场景编码
	}

	var push_chan chan gimage.Gimage
	var sub_topic string
	var interval int = 1
	var connectType int = 0

	for i := 0; i < len(aiScene.AiModelLabel); i++ {
		aiTask := AiTask{
			aiModelLabel: &aiScene.AiModelLabel[i],
			aiAreas:      make([]AiArea, 0),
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
				// loglog.Handler.Info("GetAutoFoundAiModel aiModel %+v", aiModel)
				if strings.HasPrefix(aiModel.Code, "auto_filterate") {
					aiTask.aiModelLabel.Interval = 0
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
				doTask.stream = aiTask.aiModel.Rtsp
			} else if aiTask.aiModel.ConnectType == 1 {
				doTask.stream = aiTask.aiModel.Rtmp
			} else if aiTask.aiModel.ConnectType == 2 {
				doTask.stream = aiTask.aiModel.Hls
			} else if aiTask.aiModel.ConnectType == 5 {
				doTask.stream = aiTask.aiModel.OnvifUrl
			} else {
				doTask.stream = aiTask.aiModel.Rtsp
			}
			doTask.back_stream = aiTask.aiModel.BackStream
			push_chan = make(chan gimage.Gimage, gimage.Gimage_Cache)
			aiTask.dst = push_chan
			sub_topic = aiModel.Code
			interval = aiTask.aiModelLabel.Interval
			if interval < 1 {
				interval = 1
			}
			connectType = aiTask.aiModel.ConnectType
		} else {
			if aiTask.aiModel.BaseType == mmmm.BASETYPE_MODEL {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					//不进行跳帧
					newModel := gmubiaojiance.NewHandler(strconv.Itoa(num), aiTask.aiModel.AiModelType.Path, int(aiTask.aiModelLabel.ID), 0, last.dst, nil, 0, aiTask.aiModelLabel.ImageType)
					aiTask.dst = newModel.GetChan()
				}
			} else if aiTask.aiModel.BaseType == mmmm.BASETYPE_DATA {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					//数据处理逻辑,一般情况下一个场景只会有一个数据处理逻辑
					isOut := true
					if i+1 == len(aiScene.AiModelLabel) {
						isOut = false
					}
					// gdata_handler := gdata.NewHandler(strconv.Itoa(int(aiTask.aiModelLabel.ID)), last.dst, nil, isOut, &doTask, call)
					// gdata_handler := gdata.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, &doTask, func(id string, image gimage.Gimage, para any) {
					// 	// //这里去做操作,然后根据唯一标识符给应答
					// 	// value := image.GetValue()
					// 	// subobject, ok := value[sub_topic+"sub"]
					// 	// if ok {
					// 	// 	valueByte, _ := json.Marshal(value)
					// 	// 	go noqM.PubMsgStr(subobject.Object, string(valueByte))
					// 	// }
					// 	//如果需要额外处理
					// 	value := image.GetValue()
					// 	fmt.Printf("BASETYPE_DATA : %s\n", string(gall.EncodePackIndent(value)))
					// })
					gdata_handler := gdata.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, &doTask, call)
					if isOut {
						aiTask.dst = gdata_handler.GetChan()
					}
				}
			} else if aiTask.aiModel.BaseType == mmmm.BASETYPE_OUTRTMP {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					//视频流输出,一般情况下一个场景只会有一个视频流输出
					isOut := true
					if i+1 == len(aiScene.AiModelLabel) {
						isOut = false
					}
					//单纯用来传递数据
					gdata_handler := gdata.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, &doTask, nil)
					if isOut {
						aiTask.dst = gdata_handler.GetChan()
					}
					aiModelLabelParaWithStream := aiTask.aiModelLabel.GetAiModelLabelParaWithStream()
					if aiModelLabelParaWithStream.Stream_3 && doTask.stream != "" {
						flow.OneStream(index_num, aiTask.aiModel.ID, aiTask.aiModelLabel.ID, true, 3, "")
						go zlm.ZlmAddStreamProxy("live", fmt.Sprintf("%d03", index_num), doTask.stream, false, true)
					}
					if aiModelLabelParaWithStream.Stream_4 && doTask.back_stream != "" {
						flow.OneStream(index_num, aiTask.aiModel.ID, aiTask.aiModelLabel.ID, true, 4, "")
						go zlm.ZlmAddStreamProxy("live", fmt.Sprintf("%d04", index_num), doTask.back_stream, false, true)
					}

				}
			} else if aiTask.aiModel.BaseType == mmmm.BASETYPE_API {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					isOut := true
					if i+1 == len(aiScene.AiModelLabel) {
						isOut = false
					}
					//单纯用来传递数据
					gdata_handler := gdata.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, &doTask, nil)
					if isOut {
						aiTask.dst = gdata_handler.GetChan()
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

		//区域相关赋值
		aiModelTypeMapOneToOnes := aiTask.aiModel.Get()
		aiModelLabelParas := aiTask.aiModelLabel.Get(index_num)
		for j := 0; j < len(aiModelTypeMapOneToOnes); j++ {
			aiArea := AiArea{
				aiModelTypeMapOneToOne: aiModelTypeMapOneToOnes[j],
				aiModelLabelPara:       make([]mmmm.AiModelLabelPara, 0),
			}
			for k := 0; k < len(aiModelLabelParas); k++ {
				if !aiModelLabelParas[k].Disable && aiModelLabelParas[k].Key == aiArea.aiModelTypeMapOneToOne.Key {
					aiArea.aiModelLabelPara = append(aiArea.aiModelLabelPara, aiModelLabelParas[k])
					continue
				}
				if !aiModelLabelParas[k].Disable && aiModelLabelParas[k].Key == -1 {
					aiArea.aiModelLabelPara = append(aiArea.aiModelLabelPara, aiModelLabelParas[k])
					continue
				}
			}
			aiTask.aiAreas = append(aiTask.aiAreas, aiArea)
		}

		doTask.aiTasks[num] = aiTask
	}

	loglog.Handler.Info("task3 %s start", sub_topic)

	//退出的时候执行
	defer func() {
		if push_chan != nil {
			close(push_chan)
		}
	}()

	stop_index := manage.GetStopIndex(doTask.deviceId)
	stop_ch := noqM.GetChanStr(stop_index)
	defer noqM.DelChanStr(stop_index, stop_ch)

	intervalticker := time.Second * time.Duration(interval)
	ticker := time.NewTicker(intervalticker)
	defer ticker.Stop()

	lastCacheSave := time.Now().Add(-time.Minute * 5)
	// for {
	// 	if connectType == 5 {
	// 		//onvif方式的抓图,特殊处理

	// 	} else {
	// 		//其他方式采用zlm的抓图
	// 		// ok, res := zlm.ZlmSnap(url.QueryEscape(doTask.stream), 30, 0)
	// 		// ok, res := zlm.ZlmSnap(url.QueryEscape(doTask.stream), 30, 0)
	// 		ok, res := zlm.ZlmSnap(doTask.stream, 30, 0)
	// 		if ok && len(res) > 0 {
	// 			img, _ := gcv.IMDecode(res, gcv.IMReadUnchanged)
	// 			if !img.Empty() {
	// 				var send gimage.Gimage
	// 				// send = imagenormal.NewImageFromGcvWithdata(&img, -1, sub_topic+"sub", "")
	// 				send = imagenormal.NewImageFromGcv(&img, -1)

	// 				if lastCacheSave.Add(time.Minute * 3).Before(send.GetTime()) {
	// 					//删除图片
	// 					os.Remove(GetImagePath(doTask.index_num))
	// 					send.SaveImage(GetImagePath(doTask.index_num))
	// 					lastCacheSave = send.GetTime()
	// 				}
	// 				push_chan <- send
	// 			} else {
	// 				img.Close()
	// 			}
	// 		}
	// 	}
	// 	time.Sleep(time.Second * time.Duration(interval))
	// }

	//等待外部结束
	for {
		select {
		case v, ok := <-stop_ch:
			if ok {
				v.Result <- nil
				if r, ok2 := v.Obj.(bool); ok2 {
					if r {
						loglog.Handler.Info("scene[%d] GetAiSceneByID WaitIndexCmdAndStop stop", index_num)
						break
					} else {
						loglog.Handler.Info("scene[%d] GetAiSceneByID WaitIndexCmdAndStop reload", index_num)
						go func() {
							task3(index_num)
						}()
						break
					}
				}
			}
		case <-ticker.C:
			ticker.Reset(intervalticker)
			if connectType == 5 {
				//onvif方式的抓图,特殊处理
				ok, res := savejpg.GetHttpJpge(doTask.stream, 30)
				if ok && len(res) > 0 {
					img, _ := gcv.IMDecode(res, gcv.IMReadUnchanged)
					if !img.Empty() {
						var send gimage.Gimage
						send = imagenormal.NewImageFromGcv(&img, -1)
						if lastCacheSave.Add(time.Minute * 3).Before(send.GetTime()) {
							//删除图片
							os.Remove(GetImagePath(doTask.index_num))
							send.SaveImage(GetImagePath(doTask.index_num))
							lastCacheSave = send.GetTime()
						}
						push_chan <- send
					} else {
						img.Close()
						loglog.Handler.Info("scene[%d] ip[%s] img Empty", index_num, doTask.stream)
					}
				} else {
					loglog.Handler.Info("scene[%d] ip[%s] GetHttpJpge err", index_num, doTask.stream)
				}
				//os.WriteFile("test.jpg", res, 0x666)
			} else {
				//其他方式采用zlm的抓图
				ok, res := zlm.ZlmSnap(doTask.stream, 30, 0)
				if ok && len(res) > 0 {
					img, _ := gcv.IMDecode(res, gcv.IMReadUnchanged)
					if !img.Empty() {
						var send gimage.Gimage
						// send = imagenormal.NewImageFromGcvWithdata(&img, -1, sub_topic+"sub", "")
						send = imagenormal.NewImageFromGcv(&img, -1)

						if lastCacheSave.Add(time.Minute * 3).Before(send.GetTime()) {
							//删除图片
							os.Remove(GetImagePath(doTask.index_num))
							send.SaveImage(GetImagePath(doTask.index_num))
							lastCacheSave = send.GetTime()
						}
						push_chan <- send
					} else {
						img.Close()
					}
				}
			}
		}
	}

}
