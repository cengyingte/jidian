package task

import (
	"os"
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

func xianwangji_do_quchong(targetInfos []protocol.TargetInfo, boxs []float64) bool {
	ret := false
	for j := 0; j < len(targetInfos); j++ {
		if targetInfos[j].ClassID == 0 || targetInfos[j].ClassID == 1 {
			if protocol.IsContain([]protocol.PointT{
				protocol.PointT{X: boxs[0], Y: boxs[1]},
				protocol.PointT{X: boxs[2], Y: boxs[1]},
				protocol.PointT{X: boxs[2], Y: boxs[3]},
				protocol.PointT{X: boxs[0], Y: boxs[3]},
			}, targetInfos[j].Box) {
				ret = true
				break
			}
		}
	}
	return ret
}

func xianwangji_do(id string, image gimage.Gimage, para any, para2 any, queue string) bool {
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
	var ch *amqp.Channel
	events := protocol.TargetRec{}
	err = gall.DecodeCmd([]byte(object3.Object), &events)
	for i := 0; i < len(u.CameraSceneLabelList); i++ {
		//场景
		if u.CameraSceneLabelList[i].ModelCode == "RYTJ" {
			//人员统计
			detection_num := 0
			labels := [][]float64{}
			var LabelByte [][]protocol.PointT
			if u.CameraSceneLabelList[i].Labels != "" {
				gall.DecodeCmd([]byte(u.CameraSceneLabelList[i].Labels), &LabelByte)
			}
			//遍历
			for j := 0; j < len(events.TargetInfos); j++ {
				if events.TargetInfos[j].Score > 0.35 {
				} else {
					continue
				}
				if events.TargetInfos[j].ClassID != 2 {
					continue
				}
				if len(LabelByte) < 1 {
					//空的区域,默认直接添加
					detection_num++
					labels = append(labels, events.TargetInfos[j].Box)
					continue
				}
				//一个区域满足即可
			loopren:
				for k := 0; k < len(LabelByte); k++ {
					// if protocol.IsContain(LabelByte[k], events.TargetInfos[j].Box) {
					if InDuobianxingWPointT(LabelByte[k], events.TargetInfos[j].Box) {
						//添加
						detection_num++
						labels = append(labels, events.TargetInfos[j].Box)
						break loopren
					}
				}
			}
			if detection_num < 0 {
				detection_num = 0
			}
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
			pushmessage.Path = u.Path
			pushmessage.CreateDate = u.CreateDate
			pushmessage.Extend = u.Extend

			pushmessage.ModelID = u.CameraSceneLabelList[i].ModelID
			pushmessage.ModelCode = u.CameraSceneLabelList[i].ModelCode
			pushmessage.Labels = string(gall.EncodePack(labels))
			pushmessage.Result = strconv.Itoa(detection_num)
			pushmessage.TimeLocation = object3.T.Unix()
			if ch != nil {
				err = ch.Publish("", queue, false, false, amqp.Publishing{
					Body: []byte(gall.EncodePack(pushmessage)),
				})
			}
		} else if u.CameraSceneLabelList[i].ModelCode == "CZKL" {
			//出站客流
		} else if u.CameraSceneLabelList[i].ModelCode == "JZKL" {
			//进站客流
		} else if u.CameraSceneLabelList[i].ModelCode == "ANBAO" {
			//安保/安检员
			detection_num := 0
			labels := [][]float64{}
			var LabelByte [][]protocol.PointT
			if u.CameraSceneLabelList[i].Labels != "" {
				gall.DecodeCmd([]byte(u.CameraSceneLabelList[i].Labels), &LabelByte)
			}
			//遍历
			for j := 0; j < len(events.TargetInfos); j++ {
				if events.TargetInfos[j].Score > 0.45 {
				} else {
					continue
				}
				if events.TargetInfos[j].ClassID != 0 {
					continue
				}
				if len(LabelByte) < 1 {
					//空的区域,默认直接添加
					detection_num++
					labels = append(labels, events.TargetInfos[j].Box)
					continue
				}
				//一个区域满足即可
			loopan:
				for k := 0; k < len(LabelByte); k++ {
					// if protocol.IsContain(LabelByte[k], events.TargetInfos[j].Box) {
					if InDuobianxingWPointT(LabelByte[k], events.TargetInfos[j].Box) {
						//添加
						detection_num++
						labels = append(labels, events.TargetInfos[j].Box)
						break loopan
					}
				}
			}
			if detection_num < 0 {
				detection_num = 0
			}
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
			pushmessage.Path = u.Path
			pushmessage.CreateDate = u.CreateDate
			pushmessage.Extend = u.Extend

			pushmessage.ModelID = u.CameraSceneLabelList[i].ModelID
			pushmessage.ModelCode = u.CameraSceneLabelList[i].ModelCode
			pushmessage.Labels = string(gall.EncodePack(labels))
			pushmessage.Result = strconv.Itoa(detection_num)
			pushmessage.TimeLocation = object3.T.Unix()
			if ch != nil {
				err = ch.Publish("", queue, false, false, amqp.Publishing{
					Body: []byte(gall.EncodePack(pushmessage)),
				})
			}
		} else if u.CameraSceneLabelList[i].ModelCode == "BAOJIE" {
			//保洁
			detection_num := 0
			labels := [][]float64{}
			var LabelByte [][]protocol.PointT
			if u.CameraSceneLabelList[i].Labels != "" {
				gall.DecodeCmd([]byte(u.CameraSceneLabelList[i].Labels), &LabelByte)
			}
			//遍历
			for j := 0; j < len(events.TargetInfos); j++ {
				if events.TargetInfos[j].Score > 0.45 {
				} else {
					continue
				}
				if events.TargetInfos[j].ClassID != 1 {
					continue
				}
				if len(LabelByte) < 1 {
					//空的区域,默认直接添加
					detection_num++
					labels = append(labels, events.TargetInfos[j].Box)
					continue
				}
				//一个区域满足即可
			loopbao:
				for k := 0; k < len(LabelByte); k++ {
					// if protocol.IsContain(LabelByte[k], events.TargetInfos[j].Box) {
					if InDuobianxingWPointT(LabelByte[k], events.TargetInfos[j].Box) {
						//添加
						detection_num++
						labels = append(labels, events.TargetInfos[j].Box)
						break loopbao
					}
				}
			}
			if detection_num < 0 {
				detection_num = 0
			}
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
			pushmessage.Path = u.Path
			pushmessage.CreateDate = u.CreateDate
			pushmessage.Extend = u.Extend

			pushmessage.ModelID = u.CameraSceneLabelList[i].ModelID
			pushmessage.ModelCode = u.CameraSceneLabelList[i].ModelCode
			pushmessage.Labels = string(gall.EncodePack(labels))
			pushmessage.Result = strconv.Itoa(detection_num)
			pushmessage.TimeLocation = object3.T.Unix()
			if ch != nil {
				err = ch.Publish("", queue, false, false, amqp.Publishing{
					Body: []byte(gall.EncodePack(pushmessage)),
				})
			}
		} else if u.CameraSceneLabelList[i].ModelCode == "KELIU" {
			//客流
			detection_num := 0
			labels := [][]float64{}
			var LabelByte [][]protocol.PointT
			if u.CameraSceneLabelList[i].Labels != "" {
				gall.DecodeCmd([]byte(u.CameraSceneLabelList[i].Labels), &LabelByte)
				// loglog.Handler.Info("CameraID Labels err: %v", err)
			}
			// loglog.Handler.Info("CameraID :%s, src: %s, Labels: %s", u.CameraID, u.CameraSceneLabelList[i].Labels, gall.EncodePackIndent(LabelByte))
			// loglog.Handler.Info("CameraID :%s, TargetInfos: %s", u.CameraID, gall.EncodePackIndent(events.TargetInfos))
			// //遍历
			// for j := 0; j < len(events.TargetInfos); j++ {
			// 	if events.TargetInfos[j].Score > 0.55 {
			// 	} else {
			// 		continue
			// 	}
			// 	if events.TargetInfos[j].ClassID != 2 {
			// 		if events.TargetInfos[j].ClassID == 0 || events.TargetInfos[j].ClassID == 1 {
			// 			//计算是否在区域内,直接减少
			// 			if len(LabelByte) < 1 {
			// 				detection_num--
			// 				continue
			// 			}
			// 			// if protocol.IsContain(LabelByte[0], events.TargetInfos[j].Box) {
			// 			if InDuobianxingWPointT(LabelByte[0], events.TargetInfos[j].Box) {
			// 				detection_num--
			// 				continue
			// 			}
			// 		}
			// 		continue
			// 	}
			// 	if len(LabelByte) < 1 {
			// 		//空的区域,默认直接添加
			// 		detection_num++
			// 		labels = append(labels, events.TargetInfos[j].Box)
			// 		continue
			// 	}
			// 	//一个区域满足即可
			// loopke:
			// 	for k := 0; k < len(LabelByte); k++ {
			// 		// if protocol.IsContain(LabelByte[k], events.TargetInfos[j].Box) {
			// 		if InDuobianxingWPointT(LabelByte[k], events.TargetInfos[j].Box) {
			// 			//添加
			// 			detection_num++
			// 			labels = append(labels, events.TargetInfos[j].Box)
			// 			break loopke
			// 		}
			// 	}
			// }
			//遍历
			//先统计所有人头
			for j := 0; j < len(events.TargetInfos); j++ {
				if events.TargetInfos[j].Score < 0.35 {
					continue
				}
				if events.TargetInfos[j].ClassID != 2 {
					continue
				}
				if len(LabelByte) < 1 {
					if !xianwangji_do_quchong(events.TargetInfos, events.TargetInfos[j].Box) { //去掉可能是安保和保洁的框
						//空的区域,默认直接添加
						detection_num++
						labels = append(labels, events.TargetInfos[j].Box)
					}
					continue
				}
				//一个区域满足即可
			loopke:
				for k := 0; k < len(LabelByte); k++ {
					// if protocol.IsContain(LabelByte[k], events.TargetInfos[j].Box) {
					if InDuobianxingWPointT(LabelByte[k], events.TargetInfos[j].Box) {
						if !xianwangji_do_quchong(events.TargetInfos, events.TargetInfos[j].Box) { //去掉可能是安保和保洁的框
							//添加
							detection_num++
							labels = append(labels, events.TargetInfos[j].Box)
						}
						break loopke
					}
				}
			}

			// //去扣掉人头
			// for j := 0; j < len(events.TargetInfos); j++ {
			// 	// if events.TargetInfos[j].ClassID != 2 {
			// 	// 	continue
			// 	// }
			// 	// if events.TargetInfos[j].Score < 0.40 {
			// 	// 	continue
			// 	// }
			// 	if events.TargetInfos[j].ClassID == 0 || events.TargetInfos[j].ClassID == 1 {
			// 		//判断人头与该矩形是否有交叉,有就扣掉这部分
			// 	loopke2:
			// 		for k := 0; k < len(labels); k++ {
			// 			if protocol.IsContain([]protocol.PointT{
			// 				protocol.PointT{X: labels[k][0], Y: labels[k][1]},
			// 				protocol.PointT{X: labels[k][2], Y: labels[k][1]},
			// 				protocol.PointT{X: labels[k][2], Y: labels[k][3]},
			// 				protocol.PointT{X: labels[k][0], Y: labels[k][3]},
			// 			}, events.TargetInfos[j].Box) {
			// 				detection_num--

			// 				break loopke2
			// 			}
			// 		}
			// 	}
			// }

			if detection_num < 0 {
				detection_num = 0
			}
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
			pushmessage.Path = u.Path
			pushmessage.CreateDate = u.CreateDate
			pushmessage.Extend = u.Extend

			pushmessage.ModelID = u.CameraSceneLabelList[i].ModelID
			pushmessage.ModelCode = u.CameraSceneLabelList[i].ModelCode
			pushmessage.Labels = string(gall.EncodePack(labels))
			pushmessage.Result = strconv.Itoa(detection_num)
			pushmessage.TimeLocation = object3.T.Unix()
			if ch != nil {
				err = ch.Publish("", queue, false, false, amqp.Publishing{
					Body: []byte(gall.EncodePack(pushmessage)),
				})
			}
		}
	}

	return false
}

// 线网级分析
func task_xianwang(index_num uint) {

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
					newModel := gmubiaojiance.NewHandler(strconv.Itoa(num), aiTask.aiModel.AiModelType.Path, int(aiTask.aiModelLabel.ID), aiTask.aiModelLabel.Interval, last.dst, nil, use_tracker, aiTask.aiModelLabel.ImageType)
					aiTask.dst = newModel.GetChan()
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
			} else if aiTask.aiModel.BaseType == mmmm.BASETYPE_DATA {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					//数据处理逻辑,一般情况下一个场景只会有一个数据处理逻辑
					isOut := true
					if i+1 == len(aiScene.AiModelLabel) {
						isOut = false
					}
					gdata_handler := gdata.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, nil, func(id string, image gimage.Gimage, para any) bool {
						//loglog.Handler.Info("message gdata")
						value := image.GetValue()
						object, ok := value["1"]
						if !ok {
							//loglog.Handler.Info("message 1")
							return true
						}
						var u protocol.MqRecFile
						err := gall.DecodeCmd([]byte(object.Object), &u)
						if err != nil {
							//loglog.Handler.Info("message 2")
							return true
						}

						if strings.HasPrefix(u.Path, "http") {
							//http直接获取
							jpegByte, err := GetJpegByte(u.Path)
							if err != nil {
								loglog.Handler.Warn("GetJpegByte get %s ,err :%v", u.Path, err)
								return true
							}
							img, err := gcv.IMDecode(jpegByte, gcv.IMReadUnchanged)
							if err != nil {
								loglog.Handler.Warn("GetJpegByte IMDecode %s ,err :%v", u.Path, err)
								return true
							}
							if img.Empty() {
								img.Close()
								loglog.Handler.Warn("GetJpegByte Empty %s ,err :%v", u.Path, err)
								return true
							}
							image.ReloadPtr(&img)
						} else {
							// //临时加
							// if strings.HasPrefix(u.Path, "/home/xmrbi/tensorrt8.6-jobs") {
							// 	u.Path = strings.ReplaceAll(u.Path, "/home/xmrbi/tensorrt8.6-jobs", "/trt8.6-jobs")
							// }
							if _, err := os.Stat(u.Path); os.IsNotExist(err) {
								//loglog.Handler.Info("message 3")
								return true
							}
							img := gcv.IMRead(u.Path, gcv.IMReadUnchanged)
							if img.Empty() {
								img.Close()
								//loglog.Handler.Info("message 4")
								return true
							}
							image.ReloadPtr(&img)
						}
						//loglog.Handler.Info("message end")
						return false
					})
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
					gmq_handler := gmq.NewHandler(strconv.Itoa(num), true, string(gall.EncodePack(aiTask.aiModel.AiRmqType)), last.dst, nil, isOut, xianwangji_do)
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
	}()

	//开始启动识别
	g.Start()

	//等待外部结束
	reload := manage.WaitIndexStop(doTask.deviceId)
	if reload {
		loglog.Handler.Info("scene[%d] GetAiSceneByID WaitIndexStop", index_num)
		task_xianwang(index_num)
	}

}
