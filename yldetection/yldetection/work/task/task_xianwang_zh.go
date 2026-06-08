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

func get_xianwangji_zh(u *protocol.MqRecFile) map[string]bool {
	// var skip bool = false

	var zh_map map[string]bool = make(map[string]bool)
	for i := 0; i < len(u.CameraSceneLabelList); i++ {
		if u.CameraSceneLabelList[i].ModelCode == "YHK" {
			//优惠票
			zh_map["yhp"] = true
		} else if u.CameraSceneLabelList[i].ModelCode == "RYTJ" ||
			u.CameraSceneLabelList[i].ModelCode == "ANBAO" ||
			u.CameraSceneLabelList[i].ModelCode == "BAOJIE" ||
			u.CameraSceneLabelList[i].ModelCode == "KELIU" {
			//线网级的算法
			zh_map["xwj"] = true
		} else if u.CameraSceneLabelList[i].ModelCode == "CZKL" ||
			u.CameraSceneLabelList[i].ModelCode == "JZKL" {
			//出站客流
			//进站客流
			// zh_map["xwj_track"] = true //用来确定唯一性
			zh_map["ryjg"] = true
			zh_map["yhp_only"] = true

			// if !skip {
			// 	var extern protocol.MqRecExtern
			// 	err := gall.DecodeCmd([]byte(u.Extend), &extern)
			// 	if err == nil {
			// 		if extern.Frame != 0 {
			// 			// time.Sleep(time.Duration(1000/(extern.Frame+1)) * (time.Millisecond))
			// 			time.Sleep(time.Duration(1000/(extern.Frame*2)) * (time.Millisecond))
			// 			skip = true
			// 		}
			// 	}
			// }
		}
	}

	return zh_map
}

func xiangwangji_zh_do(id string, image gimage.Gimage, para any) bool {
	if para == nil {
		return false
	}
	zh_para, ok := para.(XQJ_ZH_Handler)
	if !ok {
		return false
	}
	value := image.GetValue()

	object2, ok := value["2"]
	if !ok {
		return true
	}
	object2_all, ok := object2.All.(map[string]bool)
	if !ok {
		return false
	}
	_, ok = object2_all[zh_para.Code]
	if !ok {
		return false
	}

	if zh_para.Code == "yhp" {
		object1, ok := value["1"]
		if !ok {
			//loglog.Handler.Info("message 1")
			return true
		}
		var u_temp protocol.MqRecFile
		err := protocol.DecodeCmd([]byte(object1.Object), &u_temp)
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
				detection := zh_para.NewModel.Detection(newimg)
				newimg.Close()

				//结果赋值
				setvalue[u[ki]] = detection
			}

		}
		// value[id] = gstate.Image_Objetc{
		value[zh_para.Code] = gstate.Image_Objetc{ //这里特色 用算法
			T:      time.Now(),
			Object: string(gall.EncodePack(setvalue)),
		}
		image.SetValue(value)
	} else {
		//识别
		detection := zh_para.NewModel.Detection(image)
		// value[id] = gstate.Image_Objetc{
		value[zh_para.Code] = gstate.Image_Objetc{ //这里特色 用算法
			T:      time.Now(),
			Object: detection,
		}
		image.SetValue(value)
	}

	return false
}

func xianwangji_do_zh(id string, image gimage.Gimage, para any, para2 any, queue string) bool {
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

	object2, ok := value["2"]
	if !ok {
		return true
	}
	object2_all, ok := object2.All.(map[string]bool)
	if !ok {
		return false
	}

	var ch *amqp.Channel

	//优惠票的流程
	_, ok = object2_all["yhp"]
	if ok {
		xianwangji_do_zh_yhp(&u, ch, para2, queue, value)
	}

	//安保和安检的流程
	_, ok = object2_all["xwj"]
	if ok {
		xianwangji_do_zh_xwj(&u, ch, para2, queue, value)
	}

	//人员结构化
	_, ok = object2_all["ryjg"]
	if ok {
		xianwangji_do_zh_ryjg(&u, ch, para2, queue, value, image.GetWidth(), image.GetHeight(), image.GetTime())
	}

	return false
}

type XQJ_ZH_Handler struct {
	Code     string
	NewModel *gmubiaojiance.Handler
}

// 线网级分析
func task_xianwang_zh(index_num uint) {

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
	newModels := make(map[string]XQJ_ZH_Handler, 0)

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
				// time.Sleep(time.Millisecond * 40)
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
					newModel := gmubiaojiance.OneHandler(strconv.Itoa(num), aiTask.aiModel.AiModelType.Path, int(aiTask.aiModelLabel.ID), use_tracker, aiTask.aiModelLabel.ImageType)
					newModels[aiTask.aiModel.Code] = XQJ_ZH_Handler{
						Code:     aiTask.aiModel.Code,
						NewModel: newModel,
					}
					gdata_do_handler := gdata.NewHandler(strconv.Itoa(num), last.dst, nil, true, newModels[aiTask.aiModel.Code], xiangwangji_zh_do)
					aiTask.dst = gdata_do_handler.GetChan()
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

						//分析出里面包含的识别算法
						zh_map := get_xianwangji_zh(&u)
						value[id] = gstate.Image_Objetc{
							All: zh_map,
						}
						image.SetValue(value)

						//多图片直接返回获取成功
						if strings.HasPrefix(u.Path, "[") {
							return false
						}

						if strings.HasPrefix(u.Path, "http") {
							loglog.Handler.Info("rec get start path %s\n", u.Path)
							//http直接获取
							jpegByte, err := GetJpegByte(u.Path)
							if err != nil {
								loglog.Handler.Warn("GetJpegByte get %s ,err :%v", u.Path, err)
								return true
							}
							loglog.Handler.Info("rec get end path %s\n", u.Path)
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
						}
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
					gmq_handler := gmq.NewHandler(strconv.Itoa(num), true, string(gall.EncodePack(aiTask.aiModel.AiRmqType)), last.dst, nil, isOut, xianwangji_do_zh)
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
		if newModels != nil {
			for _, v := range newModels {
				if v.NewModel != nil {
					v.NewModel.Close()
				}
			}
		}
	}()

	//开始启动识别
	g.Start()

	//等待外部结束
	reload := manage.WaitIndexStop(doTask.deviceId)
	if reload {
		loglog.Handler.Info("scene[%d] GetAiSceneByID WaitIndexStop", index_num)
		task_xianwang_zh(index_num)
	}

}
