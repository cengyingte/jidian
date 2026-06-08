package task

import (
	"encoding/xml"
	"io/fs"
	"os"
	"path/filepath"
	"snpack/gcv"
	"snpack/gdo/gall"
	"snpack/gdo/gall/gmubiaojiance"
	"snpack/gdo/gdata"
	"snpack/gdo/gfilterate"
	"snpack/gdo/gimage"
	"snpack/gdo/gimage/imagenormal"
	"snpack/gdo/gselect"
	"snpack/gdo/gstate"
	"strconv"
	"strings"
	"time"
	"yldetection/internal/noqM"
	"yldetection/models"
	"yldetection/models/flow"
	"yldetection/models/mmmm"
	"yldetection/user/globe"
	"yldetection/work/cache"
	"yldetection/work/manage"

	"gitee.com/wulalade/hwpack/loglog"
)

// 场景后分析
func task5(index_num uint) {

	aiScene, err := mmmm.GetAiSceneByID((index_num), true)
	if err != nil {
		loglog.Handler.Info("scene[%d] GetAiSceneByID err : %v", index_num, err)
		return
	}
	if len(aiScene.AiModelLabel) == 0 {
		loglog.Handler.Info("scene[%d] AiModelLabel is 0", index_num)
		return
	}

	loglog.Handler.Info("task5!!!!")

	// var g gvideo.Gvideo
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

	var push_chan chan gimage.Gimage
	var want_scene uint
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
			if aiTask.aiModel.BaseType != mmmm.BASETYPE_RESULT {
				loglog.Handler.Info("scene[%d] aiModel BaseType is not BASETYPE_CAMERA", index_num)
				return
			}

			push_chan = make(chan gimage.Gimage, gimage.Gimage_Cache)
			aiTask.dst = push_chan
			//存场景的
			want_scene = uint(aiTask.aiModelLabel.Interval)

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
					doTask.aihanders[aiTask.aiModel.Code] = newModel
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

	// //赋值给外部
	// doTask.g = g

	// //退出的时候执行
	// defer func() {
	// 	if g != nil {
	// 		g.Close()
	// 	}
	// }()

	// //开始启动识别
	// go g.Start()

	loglog.Handler.Info("task5_do 111")

	stop_index := manage.GetStopIndex(doTask.deviceId)
	stop_ch := noqM.GetChanStr(stop_index)
	defer noqM.DelChanStr(stop_index, stop_ch)

	intervalticker := time.Minute
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	loglog.Handler.Info("task5_do 222")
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
							task(index_num)
						}()
						break
					}
				}
			}
		case <-ticker.C:
			task5_do(want_scene, push_chan)
			ticker.Reset(intervalticker)
		}

	}
}

type FileInfoMsg struct {
	Name      string
	EventTime time.Time
	AbsName   string
}

func find_with_key_name(path string, fileType string) (ret int, outputs []FileInfoMsg) {
	var fileList []fs.DirEntry
	//判断目录是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		ret = -1
		return
	}
	//读取目录下的文件列表
	pwdList, err := os.ReadDir(path)
	if err != nil || len(pwdList) == 0 {
		ret = -2
		return
	}
	//查找符合文件类型的文件列表
	for i := 0; i < len(pwdList); i++ {
		if strings.HasSuffix(pwdList[i].Name(), fileType) {
			fileList = append(fileList, pwdList[i])
		}
	}
	//如果没有查找到直接退出
	ret = len(fileList)
	if ret == 0 {
		ret = 0
		return
	}
	//删除所有指定类型的文件
	for i := 0; i < ret; i++ {
		// outputs = append(outputs, path+fileList[i].Name())
		filename := fileList[i].Name()
		fileInfoMsg := FileInfoMsg{
			Name:    filename,
			AbsName: path + "/" + filename,
		}
		if strings.HasSuffix(filename, "_big.jpg") {
			//20060102_150405.000
			changename := filename[:len(filename)-len("_big.jpg")]
			newname := changename[:len(changename)-4] + "." + changename[len(changename)-3:]
			eventtime, err := time.ParseInLocation("20060102_150405.000", newname, time.Local)
			if err == nil {
				fileInfoMsg.EventTime = eventtime
			}
		}
		outputs = append(outputs, fileInfoMsg)
	}
	return
}

func task5_do(want uint, ch chan gimage.Gimage) {
	nowtime := time.Now()
	// starttime := nowtime.Add(-24 * time.Hour).Format(time.DateTime)
	// endtime := nowtime.Add(-1 * time.Hour).Format(time.DateTime)
	// starttime := nowtime.Add(-24 * time.Hour).Local().UTC()
	// endtime := nowtime.Add(-1 * time.Hour).Local().UTC()
	// starttime := nowtime.Local().UTC().Add(-24 * time.Hour)
	// endtime := nowtime.Local().UTC().Add(-1 * time.Hour)
	starttime := nowtime.Local().UTC().Add(-24 * time.Hour).Add(8 * time.Hour)
	endtime := nowtime.Local().UTC().Add(-1 * time.Hour).Add(8 * time.Hour)
	//这里做取图处理
	result, count := models.ListResultsByAiSceneID2NoBig2NoAiSeneFlag(want, 1, 100, "", starttime, endtime)

	loglog.Handler.Info("task5_do count %d,starttime:%s,endtime:%s", count, starttime, endtime)
	if count <= 0 {
		return
	}

	dir := ""
	dir_big := make([]FileInfoMsg, 0)
	for i := 0; i < len(result); i++ {

		//result[i].ImgPath 先找到路径下面的所有大图
		nowdir := filepath.Dir(result[i].ImgPath)
		if dir != nowdir {
			dir = nowdir
			_, dir_big = find_with_key_name(dir, "_big.jpg")
			//loglog.Handler.Info("dir_big %v", dir_big)
		}
		//找到前后3s的图片 优先前的图片
		dir_big_len := len(dir_big)
		if dir_big_len == 0 {
			//未存在相关大图
		} else {
			eventUnixMilli := result[i].EventUnixMilli
			if eventUnixMilli == 0 {
				eventUnixMilli = result[i].CreatedAt.UnixMilli()
			}
			//存在相关大图,进入匹配流程
			imgtime := time.UnixMilli(eventUnixMilli)
			//loglog.Handler.Info("imgtime %v", imgtime)
			for j := 0; j < dir_big_len; j++ {
				milliseconds := dir_big[j].EventTime.Sub(imgtime).Milliseconds()
				//loglog.Handler.Info("found %v milliseconds %d", dir_big[j].AbsName, milliseconds)
				//在前后3000ms找到最邻近的图
				if milliseconds > -3000 && milliseconds < 3000 {
					_, ok := cache.Get(dir_big[j].AbsName)
					loglog.Handler.Info("!!!found %v,ok %v", dir_big[j].AbsName, ok)
					if !ok {
						//没识别过,读取相应的图片,丢进去识别
						for k := 0; k < 3; k++ {
							if ch != nil && len(ch) < gimage.Gimage_Cache {
								//读取图片
								readbyte, err := os.ReadFile(dir_big[j].AbsName)
								if err == nil {
									img_go, err := gcv.IMDecode(readbyte, gcv.IMReadUnchanged)
									if err == nil {
										if img_go.Empty() {
											img_go.Close()
											loglog.Handler.Info("!!!found %v,img_go Empty", dir_big[j].AbsName)
										} else {
											//读取gps等详细信息
											xlmbyte := gstate.GetBetweenStr(string(readbyte), `<x:xmpmeta xmlns:x="adobe:ns:meta/">`, `</x:xmpmeta>`)
											rec_xml := ""
											// 解析XML数据
											var rdf gstate.DJ_RDF
											err = xml.Unmarshal([]byte(xlmbyte), &rdf)
											if err == nil {
												rec_xml = string(gall.EncodePack(rdf.Description))
											}

											//发送数据处理
											var send gimage.Gimage
											send = imagenormal.NewImageFromGcvWithdataBig(&img_go, -1, "dj", rec_xml, true, imgtime.Unix(), readbyte)
											ch <- send

											loglog.Handler.Info("!!!found %v,ok %v,send ok", dir_big[j].AbsName, ok)
										}
									}
								} else {
									loglog.Handler.Info("!!!found %v,err %v", dir_big[j].AbsName, err)
								}
								break
							} else {
								time.Sleep(time.Second * 1)
							}
						}

						cache.Set(dir_big[j].AbsName, true, int(time.Hour))
					}
					break
				}
			}
		}

		//处理完的标志位
		result[i].ChangeClueFlag()
	}

}
