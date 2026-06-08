package task

import (
	"snpack/gcv"
	"snpack/gdo/gall"
	"snpack/gdo/gall/gmubiaojiance"
	"snpack/gdo/gdata"
	"snpack/gdo/gimage"
	"snpack/gdo/gimage/imagenormal"
	"snpack/gdo/gmq"
	"snpack/gdo/gstate"
	"strconv"
	"strings"
	"time"
	"yldetection/models/flow"
	"yldetection/models/mmmm"
	"yldetection/user/globe"
	"yldetection/user/protocol"
	"yldetection/work/manage"

	"gitee.com/wulalade/hwpack/loglog"
	"github.com/streadway/amqp"
)

func xianwangji_do_yhp(id string, image gimage.Gimage, para any, para2 any, queue string) bool {
	//loglog.Handler.Info("xianwangji_do")
	value := image.GetValue()
	//获取输入的mq数据
	object1, ok := value["1"]
	if !ok {
		return true
	}
	var u protocol.MqRec
	err := gall.DecodeCmd([]byte(object1.Object), &u)
	if err != nil {
		return true
	}
	//获取识别结果
	object3, ok := value["3"]
	if !ok {
		return true
	}
	loglog.Handler.Info("object3.Object %s", object3.Object)

	var ch *amqp.Channel

	var setvalue map[string]string = make(map[string]string)
	err = gall.DecodeCmd([]byte(object3.Object), &setvalue)

	for i := 0; i < len(u.CameraSceneLabelList); i++ {
		if u.CameraSceneLabelList[i].ModelCode != "YHK" {
			loglog.Handler.Info("ModelCode != YHK", u.CameraSceneLabelList[i].ModelCode)
			continue
		}
		var LabelByte []protocol.PointT
		if u.CameraSceneLabelList[i].Labels != "" {
			gall.DecodeCmd([]byte(u.CameraSceneLabelList[i].Labels), &LabelByte)
		}
		if len(LabelByte) <= 2 {
			loglog.Handler.Info("len(LabelByte) = %d, %v,LabelByte:%v", len(LabelByte), u.CameraSceneLabelList[i].Labels, LabelByte)
			//理论上只有一个区域
			continue
		}

		//每张图都要找一个结果
		resultsmap := make(map[string]protocol.TargetInfo, 0)
		for key, value := range setvalue {
			events := protocol.TargetRec{}
			err = gall.DecodeCmd([]byte(value), &events)
			if err != nil {
				continue
			}

			//找到图片中最大可能性的那个点
			for j := 0; j < len(events.TargetInfos); j++ {

				//判断是否在区域内
				if !InDuobianxingWPointT(LabelByte, events.TargetInfos[j].Box) {
					continue
				}

				// 模拟 临时调试
				if j == 0 {
					resultsmap[key] = events.TargetInfos[j]
					break
				}
			}
		}
		var selectpath string
		var selectrec protocol.TargetInfo

		resultTypes := make(map[string]float64)

		var percentage float64
		//计算resultsmap最大的值
		for _, value := range resultsmap {
			percentage = 1
			//老年人阈值加高
			if value.Attribute.Age == "older" {
				percentage = 1.3
			}
			//统计所有的数据出现最多的次数
			resultType, ok := resultTypes[value.Attribute.Age]
			if ok {
				resultTypes[value.Attribute.Age] = resultType + percentage
			} else {
				resultTypes[value.Attribute.Age] = percentage
			}
		}

		//确定出现最多的类型
		temp := float64(0)
		realType := ""
		for key := range resultTypes {
			if resultTypes[key] > temp {
				realType = key
				temp = resultTypes[key]
			}
		}
		if realType != "" {
			for key, value := range resultsmap {
				if value.Attribute.Age == realType {
					selectpath = key
					selectrec = value
				}
			}
		}

		//组包发送
		if ch == nil {
			ch = gmq.ToMqchan(para2)
		}
		var pushmessage protocol.MqSend
		pushmessage.CameraID = u.CameraID
		pushmessage.SceneCameraId = u.SceneCameraId
		pushmessage.SceneCode = u.SceneCode
		pushmessage.LineCode = u.LineCode
		pushmessage.StationCode = u.StationCode
		pushmessage.Screenshot = u.Screenshot
		pushmessage.CollectDate = u.CollectDate
		pushmessage.FileDate = u.FileDate
		// pushmessage.Path = u.Path
		pushmessage.CreateDate = u.CreateDate
		pushmessage.Extend = u.Extend

		pushmessage.GateCode = u.CameraSceneLabelList[i].GateCode
		pushmessage.LabelId = u.CameraSceneLabelList[i].LabelId
		pushmessage.ModelID = u.CameraSceneLabelList[i].ModelID
		pushmessage.ModelCode = u.CameraSceneLabelList[i].ModelCode

		//最准的结果
		pushmessage.Path = selectpath                                           //最准那张
		pushmessage.Labels = "[" + string(gall.EncodePack(selectrec.Box)) + "]" //最准的那张的区域
		// pushmessage.Labels = fmt.Sprintf("[]")
		pushmessage.Result = string(gall.EncodePack(selectrec)) //特征值

		//所有结果
		// pushmessage.Results = string(gall.EncodePack(resultsmap))
		pushmessage.TimeLocation = object3.T.Unix()
		if ch != nil {
			err = ch.Publish("", queue, false, false, amqp.Publishing{
				Body: []byte(gall.EncodePack(pushmessage)),
			})
		}

	}

	return false
}

// 线网级分析
func task_xianwang_yhp(index_num uint) {

	aiScene, err := mmmm.GetAiSceneByID((index_num), true)
	if err != nil {
		loglog.Handler.Info("scene[%d] GetAiSceneByID err : %v", index_num, err)
		return
	}
	if len(aiScene.AiModelLabel) == 0 {
		loglog.Handler.Info("scene[%d] AiModelLabel is 0", index_num)
		return
	}

	loglog.Handler.Info("task_xianwang!!!!")

	var g *gmq.Handler
	doTask := DoTask{
		aiTasks:       make(map[int]AiTask),
		index_num:     index_num,
		cache:         map[string]Cache{},
		lastClean:     time.Now(),
		clientId:      globe.GetMqttClientId(),
		deviceId:      aiScene.Code, //场景编码
		lastCacheSave: time.Now().Add(-time.Hour),
	}

	var newModel *gmubiaojiance.Handler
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
		//loglog.Handler.Info("aiTask.aiModel[%d] %+v", i, aiTask.aiModel)

		if num == 1 {
			//视频分析的第一个必须是mmmm.BASETYPE_AMQP
			if aiTask.aiModel.BaseType != mmmm.BASETYPE_AMQP {
				loglog.Handler.Info("scene[%d] aiModel BaseType is not BASETYPE_CAMERA", index_num)
				return
			}
			g = gmq.NewHandler(strconv.Itoa(num), false, string(gall.EncodePack(aiTask.aiModel.AiRmqType)), nil, nil, true, func(id string, image gimage.Gimage, para any, para2 any, queue string) bool {
				// delivery.Body mq的数据
				delivery := gmq.ToMqDelivery(para2)
				if delivery != nil {
					//fmt.Printf("body %s\n", string(delivery.Body))
					loglog.Handler.Info("rec body %s\n", string(delivery.Body))
					var value gstate.Image_Value = make(gstate.Image_Value)
					value[id] = gstate.Image_Objetc{
						T:      time.Now(),
						Object: string(delivery.Body),
					}
					// para  chan gimage.Gimage 写入后续用
					// ch获取
					ch := gmq.ToImageChan(para)
					if ch != nil {
						// 发送
						var send gimage.Gimage
						send = imagenormal.NewImageNoPoint(0, 0, -1)
						send.SetValue(value)
						ch <- send
					}
				}
				return false
			})
			aiTask.dst = g.GetChan()
		} else {
			if aiTask.aiModel.BaseType == mmmm.BASETYPE_MODEL {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					use_tracker := 1
					if aiTask.aiModelLabel.NoTrack {
						use_tracker = 0
					}
					newModel = gmubiaojiance.OneHandler(strconv.Itoa(num), aiTask.aiModel.AiModelType.Path, int(aiTask.aiModelLabel.ID), use_tracker, aiTask.aiModelLabel.ImageType)

					gdata_do_handler := gdata.NewHandler(strconv.Itoa(num), last.dst, nil, true, nil, func(id string, image gimage.Gimage, para any) bool {

						value := image.GetValue()
						object, ok := value["1"]
						if !ok {
							//loglog.Handler.Info("message 1")
							return true
						}
						var u_temp protocol.MqRecFile
						err := protocol.DecodeCmd([]byte(object.Object), &u_temp)
						if err != nil {
							loglog.Handler.Info("message 2 err %v", err)
							return true
						}
						var u []string
						err = protocol.DecodeCmd([]byte(u_temp.Path), &u)
						if err != nil {
							loglog.Handler.Info("message 3,u_temp.Path:%s err %v", u_temp.Path, err)
							return true
						}
						var setvalue map[string]string = make(map[string]string)
						//多个识别结果
						for ki := 0; ki < len(u); ki++ {

							if strings.HasPrefix(u[ki], "http") {
								//http直接获取
								jpegByte, err := GetJpegByte(u[ki])
								if err != nil {
									loglog.Handler.Warn("GetJpegByte get %s ,err :%v", u[ki], err)
									continue
								}
								img, err := gcv.IMDecode(jpegByte, gcv.IMReadUnchanged)
								if err != nil {
									loglog.Handler.Warn("GetJpegByte IMDecode %s ,err :%v", u[ki], err)
									continue
								}
								if img.Empty() {
									img.Close()
									loglog.Handler.Warn("GetJpegByte Empty %s ,err :%v", u[ki], err)
									continue
								}
								newimg := imagenormal.NewImageFromGcv(&img, -1)
								//识别
								detection := newModel.Detection(newimg)
								newimg.Close()

								//结果赋值
								setvalue[u[ki]] = detection
							}

						}

						value[id] = gstate.Image_Objetc{
							T:      time.Now(),
							Object: string(gall.EncodePack(setvalue)),
						}
						image.SetValue(value)

						return false
					})
					aiTask.dst = gdata_do_handler.GetChan()
				}

				// //区域相关赋值
				// aiModelTypeMapOneToOnes := aiTask.aiModel.Get()
				// aiModelLabelParas := aiTask.aiModelLabel.Get(index_num)
				// for j := 0; j < len(aiModelTypeMapOneToOnes); j++ {
				// 	aiArea := AiArea{
				// 		aiModelTypeMapOneToOne: aiModelTypeMapOneToOnes[j],
				// 		aiModelLabelPara:       make([]mmmm.AiModelLabelPara, 0),
				// 	}
				// 	for k := 0; k < len(aiModelLabelParas); k++ {
				// 		if !aiModelLabelParas[k].Disable && aiModelLabelParas[k].Key == aiArea.aiModelTypeMapOneToOne.Key {
				// 			aiArea.aiModelLabelPara = append(aiArea.aiModelLabelPara, aiModelLabelParas[k])
				// 			continue
				// 		}
				// 		if !aiModelLabelParas[k].Disable && aiModelLabelParas[k].Key == -1 {
				// 			aiArea.aiModelLabelPara = append(aiArea.aiModelLabelPara, aiModelLabelParas[k])
				// 			continue
				// 		}
				// 	}
				// 	aiTask.aiAreas = append(aiTask.aiAreas, aiArea)
				// }
			} else if aiTask.aiModel.BaseType == mmmm.BASETYPE_DATA {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					//数据处理逻辑,一般情况下一个场景只会有一个数据处理逻辑
					isOut := true
					if i+1 == len(aiScene.AiModelLabel) {
						isOut = false
					}
					gdata_handler := gdata.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, nil, nil)
					if isOut {
						aiTask.dst = gdata_handler.GetChan()
					}
				}
			} else if aiTask.aiModel.BaseType == mmmm.BASETYPE_AMQP {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					//数据处理逻辑,一般情况下一个场景只会有一个数据处理逻辑
					isOut := true
					if i+1 == len(aiScene.AiModelLabel) {
						isOut = false
					}
					gmq_handler := gmq.NewHandler(strconv.Itoa(num), true, string(gall.EncodePack(aiTask.aiModel.AiRmqType)), last.dst, nil, isOut, xianwangji_do_yhp)
					if isOut {
						aiTask.dst = gmq_handler.GetChan()
					}
					gmq_handler.Start()
				}
			}
		}
		doTask.aiTasks[num] = aiTask
	}

	//退出的时候执行
	defer func() {
		if g != nil {
			g.Close()
		}
		if newModel != nil {
			newModel.Close()
		}
	}()

	//开始启动识别
	g.Start()

	//等待外部结束
	reload := manage.WaitIndexStop(doTask.deviceId)
	if reload {
		loglog.Handler.Info("scene[%d] GetAiSceneByID WaitIndexStop", index_num)
		task_xianwang_yhp(index_num)
	}

}
