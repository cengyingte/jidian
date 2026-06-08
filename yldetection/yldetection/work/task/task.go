package task

import (
	"encoding/json"
	"fmt"
	"snpack/gdo/gall/gmubiaojiance"
	"snpack/gdo/gall/videowrite_normal"
	"snpack/gdo/gdata"
	"snpack/gdo/gfilterate"
	"snpack/gdo/ghttpreq"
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
	"yldetection/work/manage"
	"yldetection/work/zlm"

	"gitee.com/wulalade/hwpack/loglog"
)

// 视频分析
func task(index_num uint) {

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
		aiTasks:       make(map[int]AiTask),
		index_num:     index_num,
		cache:         map[string]Cache{},
		lastClean:     time.Now(),
		clientId:      globe.GetMqttClientId(),
		deviceId:      aiScene.Code, //场景编码
		lastCacheSave: time.Now().Add(-time.Hour),
		aihanders:     make(map[string]*gmubiaojiance.Handler),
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
			if aiTask.aiModel.BaseType == mmmm.BASETYPE_MODEL {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					// newModel := gmubiaojiance.NewHandler(strconv.Itoa(int(aiTask.aiModelLabel.ID)), aiTask.aiModel.AiModelType.Path, 0, last.dst, nil)
					// newModel := gmubiaojiance.NewHandler(strconv.Itoa(num), aiTask.aiModel.AiModelType.Path, 0, last.dst, nil)
					// newModel := gmubiaojiance.NewHandler(strconv.Itoa(num), aiTask.aiModel.AiModelType.Path, aiTask.aiModelLabel.Interval, last.dst, nil, 1)
					use_tracker := 1
					if aiTask.aiModelLabel.NoTrack {
						use_tracker = 0
					} else {
						if aiTask.aiModelLabel.TrackType == 2 {
							use_tracker = 2
						}
					}
					newModel := gmubiaojiance.NewHandler(strconv.Itoa(num), aiTask.aiModel.AiModelType.Path, int(aiTask.aiModelLabel.ID), aiTask.aiModelLabel.Interval, last.dst, nil, use_tracker, aiTask.aiModelLabel.ImageType)
					aiTask.dst = newModel.GetChan()
					//储存做开关用
					doTask.aihanders[strconv.Itoa(num)+"___"+aiTask.aiModel.Code] = newModel
				}

				//区域相关赋值
				aiModelTypeMapOneToOnes := aiTask.aiModel.Get()
				aiModelLabelParas := aiTask.aiModelLabel.Get(index_num)
				aiTask.areas = append(aiTask.areas, aiModelLabelParas...)
				// fmt.Printf("aiModelTypeMapOneToOnes:%+v\n", aiModelTypeMapOneToOnes)
				// fmt.Printf("!!!!! aiModelLabelParas[%d]:%+v\n", len(aiTask.areas), aiTask.areas)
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
					// gdata_handler := gdata.NewHandler(strconv.Itoa(int(aiTask.aiModelLabel.ID)), last.dst, nil, isOut, &doTask, call)
					gdata_handler := gdata.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, &doTask, call)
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
			} else if aiTask.aiModel.BaseType == mmmm.BASETYPE_ASSOCIATION {
				loglog.Handler.Info("正在进入BASETYPE_ASSOCIATION分支处理 - aiModelLabel ID: %d", aiTask.aiModelLabel.ID)
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					loglog.Handler.Info("成功获取上一个节点 - 上一节点ID: %d, 当前节点ID: %d",
						last.aiModelLabel.ID, aiTask.aiModelLabel.ID)

					isOut := true
					if i+1 == len(aiScene.AiModelLabel) {
						isOut = false
					}

					// 从Paras字段解析完整配置数据
					loglog.Handler.Info("准备解析关联配置数据 - Paras内容长度: %d, Paras内容: %s", len(aiTask.aiModelLabel.Paras), aiTask.aiModelLabel.Paras)

					// 首先尝试解析为完整配置（包含全局配置和关联组）
					var completeConfig AssociationCompleteConfig

					configErr := json.Unmarshal([]byte(aiTask.aiModelLabel.Paras), &completeConfig)
					if configErr == nil && len(completeConfig.AssociationGroups) > 0 {
						loglog.Handler.Info("成功解析完整配置数据 - 关联组: %d个, 全局配置: 缓存清除时间=%d秒, 图片缓存间隔=%d毫秒, 图片缓存数量=%d",
							len(completeConfig.AssociationGroups),
							completeConfig.GlobalConfig.AssociationClearCacheTime,
							completeConfig.GlobalConfig.AssociationImgCacheInterval,
							completeConfig.GlobalConfig.AssociationImgCacheNum)

						// 应用全局配置
						if completeConfig.GlobalConfig.AssociationClearCacheTime >= 5 {
							doTask.associationClearCacheTime = completeConfig.GlobalConfig.AssociationClearCacheTime
						} else {
							doTask.associationClearCacheTime = int(aiTask.aiModelLabel.Interval) // 回退到Interval字段
							if doTask.associationClearCacheTime <= 0 {
								doTask.associationClearCacheTime = 10 // 默认10秒
							}
						}

						if completeConfig.GlobalConfig.AssociationImgCacheInterval >= 100 {
							doTask.associationImgCacheInterval = completeConfig.GlobalConfig.AssociationImgCacheInterval
						} else {
							doTask.associationImgCacheInterval = 250 // 默认250毫秒
						}

						if completeConfig.GlobalConfig.AssociationImgCacheNum >= 10 {
							doTask.associationImgCacheNum = completeConfig.GlobalConfig.AssociationImgCacheNum
						} else {
							doTask.associationImgCacheNum = 40 // 默认40张图片
						}

						// 应用关联组配置
						doTask.associationGroups = completeConfig.AssociationGroups
						for i := 0; i < len(doTask.associationGroups); i++ {
							for j := 0; j < len(doTask.associationGroups[i].Items); j++ {
								if doTask.associationGroups[i].Items[j].Role == "primary" {
									doTask.associationGroups[i].MainItem = doTask.associationGroups[i].Items[j]
									doTask.associationGroups[i].MainKeyIndex = j
									break
								}
							}
						}
					} else {
						// 如果解析完整配置失败，尝试直接解析关联组数据
						loglog.Handler.Info("解析完整配置失败: %v，尝试直接解析关联组数据", configErr)

						var associationGroups []AssociationGroup
						if err := json.Unmarshal([]byte(aiTask.aiModelLabel.Paras), &associationGroups); err != nil {
							loglog.Handler.Info("解析关联组数据失败: %v", err)
						} else {
							loglog.Handler.Info("成功解析关联组数据，共有 %d 个关联组", len(associationGroups))
							for i := 0; i < len(associationGroups); i++ {
								// 设置主键
								for j := 0; j < len(associationGroups[i].Items); j++ {
									if associationGroups[i].Items[j].Role == "primary" {
										associationGroups[i].MainKey = strconv.Itoa(associationGroups[i].Items[j].Key)
										break
									}
								}
								// 确保时间参数有默认值
								if associationGroups[i].MainCacheDetectIntervalTime <= 0 {
									associationGroups[i].MainCacheDetectIntervalTime = 1000 // 默认1000毫秒
								}
								if associationGroups[i].SubCacheClearIntervalTime <= 0 {
									associationGroups[i].SubCacheClearIntervalTime = 2000 // 默认2000毫秒
								}
								if associationGroups[i].MainSubMaxDetectTimeDiff <= 0 {
									associationGroups[i].MainSubMaxDetectTimeDiff = 1000 // 默认1000毫秒
								}
								if associationGroups[i].MainCacheDetectMaxNum <= 0 {
									associationGroups[i].MainCacheDetectMaxNum = 5 // 默认5次
								}

								loglog.Handler.Info("关联组 #%d: 名称=%s, 主检测项=%s, 包含 %d 个检测项",
									i+1, associationGroups[i].Name, associationGroups[i].MainKey, len(associationGroups[i].Items))
								loglog.Handler.Info("时间参数: 主键检测间隔=%dms, 子键缓存清除=%dms, 最大时间差=%dms, 主键检测次数=%d",
									associationGroups[i].MainCacheDetectIntervalTime,
									associationGroups[i].SubCacheClearIntervalTime,
									associationGroups[i].MainSubMaxDetectTimeDiff,
									associationGroups[i].MainCacheDetectMaxNum)
							}
							doTask.associationGroups = associationGroups
						}

						// 从 Interval 字段获取缓存清除时间
						if aiTask.aiModelLabel.Interval > 0 {
							doTask.associationClearCacheTime = int(aiTask.aiModelLabel.Interval)
						} else {
							doTask.associationClearCacheTime = 10 // 默认10秒
						}

						// 设置默认的图片缓存参数
						doTask.associationImgCacheInterval = 100 // 默认100毫秒
						doTask.associationImgCacheNum = 10       // 默认10张图片
					}

					loglog.Handler.Info("最终使用的全局配置: 缓存清除时间=%d秒, 图片缓存间隔=%d毫秒, 图片缓存数量=%d, 关联组数量=%d, 关联组数据: %+v",
						doTask.associationClearCacheTime, doTask.associationImgCacheInterval, doTask.associationImgCacheNum, len(doTask.associationGroups), doTask.associationGroups)

					gdata_handler_3 := gdata.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, &doTask, call_association_handler)
					if isOut {
						aiTask.dst = gdata_handler_3.GetChan()
					}
				}
			}
		}
		// 移除,算法才有区域的说法,移到对应的地方
		// //区域相关赋值
		// aiModelTypeMapOneToOnes := aiTask.aiModel.Get()
		// aiModelLabelParas := aiTask.aiModelLabel.Get()
		// for j := 0; j < len(aiModelTypeMapOneToOnes); j++ {
		// 	aiArea := AiArea{
		// 		aiModelTypeMapOneToOne: aiModelTypeMapOneToOnes[j],
		// 		aiModelLabelPara:       make([]mmmm.AiModelLabelPara, 0),
		// 	}
		// 	for k := 0; k < len(aiModelLabelParas); k++ {
		// 		if !aiModelLabelParas[k].Disable && aiModelLabelParas[k].Key == aiArea.aiModelTypeMapOneToOne.Key {
		// 			aiArea.aiModelLabelPara = append(aiArea.aiModelLabelPara, aiModelLabelParas[k])
		// 		}
		// 	}
		// 	aiTask.aiAreas = append(aiTask.aiAreas, aiArea)
		// }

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
				task(index_num)
			}()
			break
		case manage.VALUETYPE_CMD:
			if found_value, found := ch_value["start"]; found {
				var nodeAiControl protocol.NodeAiControl
				err := protocol.DecodeCmd([]byte(found_value), &nodeAiControl)
				if err == nil {
					doTask.taskId = nodeAiControl.TaskId

					models.AddNewTask(uint(index_num), time.Now().UnixMilli(), doTask.taskId)
				}
				//开始识别
				if nodeAiControl.ModelCode == "" {
					for codekey, hander := range doTask.aihanders {
						hander.StopSkip()
						loglog.Handler.Info("codekey %s start", codekey)
					}
				} else {
					modelCodes := strings.Split(nodeAiControl.ModelCode, ",")
					modelCodeLen := len(modelCodes)
					loglog.Handler.Info("modelCodes[%d] %s", modelCodeLen, modelCodes)
					for codekey, hander := range doTask.aihanders {
						for i := 0; i < modelCodeLen; i++ {
							if strings.HasSuffix(codekey, modelCodes[i]) {
								//找到就默认打开
								hander.StopSkip()
								loglog.Handler.Info("codekey %s start", codekey)
								break
							}
							if i+1 == modelCodeLen {
								if hander.GetBig() == 1 {
									//大图的不处理关闭
									break
								}
								//未找到就默认关闭
								hander.StartSkip()
								loglog.Handler.Info("codekey %s stop", codekey)
							}
						}
					}
				}

			} else if found_value, found := ch_value["stop"]; found {
				var nodeAiControl protocol.NodeAiControl
				err := protocol.DecodeCmd([]byte(found_value), &nodeAiControl)
				if err == nil {
					doTask.taskId = nodeAiControl.TaskId

					models.AddNewTask(uint(index_num), time.Now().UnixMilli(), doTask.taskId)
				}
				//关闭识别
				for codekey, hander := range doTask.aihanders {
					if hander.GetBig() == 1 {
					} else {
						hander.StartSkip()
						loglog.Handler.Info("codekey %s stop", codekey)
					}
				}
			}
		}
	}
}
