package task

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"snpack/gcv"
	"snpack/gdo/gall/gmubiaojiance"
	"snpack/gdo/gdata"
	"snpack/gdo/gfilterate"
	"snpack/gdo/ghttpreq"
	"snpack/gdo/gimage"
	"snpack/gdo/gimage/imagenormal"
	"snpack/gdo/gstate"
	"strconv"
	"strings"
	"time"
	"yldetection/internal/noqM"
	"yldetection/models/flow"
	"yldetection/models/mmmm"
	"yldetection/user/protocol"
	"yldetection/work/doai"

	"gitee.com/wulalade/hwpack/loglog"
)

func models_detectionautoload(doTask *DoTask, nodeAiControl *protocol.NodeAiControl) {
	doTask.aihander_mu.Lock() //把锁锁上
	//加载对应未加载的模型
	for i := 0; i < len(nodeAiControl.ModelDetail); i++ {
		code := nodeAiControl.ModelDetail[i].ModelCode
		_, found := doTask.aihanders[code]
		if !found {
			aiModel, err := flow.GetAutoFoundAiModel(0, code)

			if err == nil && aiModel.AiModelType.Path != "" {
				loglog.Handler.Info("codekey %s loading", code)

				//初始化对应的算法模型
				doTask.aihander_mu.Unlock() //临时把锁解开
				newModel := gmubiaojiance.OneHandler(code, aiModel.AiModelType.Path, int(doTask.index_num), 0, 0)
				doTask.aihander_mu.Lock() //重新把锁锁上
				doTask.aihanders[code] = newModel

				//map添加
				var aiTask AiTask
				aiModelTypeMapOneToOnes := aiModel.Get()
				for j := 0; j < len(aiModelTypeMapOneToOnes); j++ {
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
	doTask.aihander_mu.Unlock() //把锁解开
}

func models_detection(id string, img gimage.Gimage, para any) bool {
	if para == nil {
		return false
	}
	doTask, ok := para.(*DoTask)
	if !ok {
		return false
	}
	img_value := img.GetValue()
	reload := false

	//解析云端算法
	cloud, cloud_ok := img_value["cloud"]
	if !cloud_ok {
		//loglog.Handler.Info("models_detection not found")
		return false
	}
	var nodeAiControl protocol.NodeAiControl
	err := protocol.DecodeCmd([]byte(cloud.Object), &nodeAiControl)
	if err != nil {
		//loglog.Handler.Info("models_detection DecodeCmd err %v", err)
		return false
	}
	//loglog.Handler.Info("models_detection nodeAiControl %v", nodeAiControl)

	models_detectionautoload(doTask, &nodeAiControl)

	doTask.aihander_mu.Lock() //把锁锁上
	//根据下发参数进行识别
	for i := 0; i < len(nodeAiControl.ModelDetail); i++ {
		code := nodeAiControl.ModelDetail[i].ModelCode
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
	doTask.aihander_mu.Unlock() //把锁解开

	if reload {
		img.SetValue(img_value)
	}
	return false
}

func task2_when_report_select(doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, alltargetRec *protocol.TargetRec, whenReport mmmm.WHENREPORTTYPE, when_report *protocol.WhenReport_t, l int, event_name string) string {
	//组织

	// ccc := k + "_" + strconv.Itoa(TargetInfos.ClassID) + "_" + strconv.Itoa(TargetInfos.Id) + "_" + string(whenReport) + "_" + strconv.Itoa(l)
	// fmt.Printf("cccc %s\n", ccc)

	//选择处理节点
	if whenReport == mmmm.WHENREPORTTYPE_FIRST || whenReport == "" {
		return fmt.Sprintf(`{"code":"%s","score":%.2f,"box":[%d,%d,%d,%d]},`, event_name, TargetInfos.Score, int(TargetInfos.Box[0]), int(TargetInfos.Box[1]), int(TargetInfos.Box[2]), int(TargetInfos.Box[3]))
	} else if whenReport == mmmm.WHENREPORTTYPE_ASSOCIATION_CACHE {
		if when_report != nil {

		}
	}
	return ""
}

func models_detection_match(img_value *gstate.Image_Value, doTask *DoTask) bool {
	//解析云端算法
	cloud, cloud_ok := (*img_value)["cloud"]
	if !cloud_ok {
		return false
	}
	var nodeAiControl protocol.NodeAiControl
	err := protocol.DecodeCmd([]byte(cloud.Object), &nodeAiControl)
	if err != nil {
		return false
	}

	events := "["
	for modelDetail_num := 0; modelDetail_num < len(nodeAiControl.ModelDetail); modelDetail_num++ {
		modelDetail := &nodeAiControl.ModelDetail[modelDetail_num]
		object, ok := (*img_value)[modelDetail.ModelCode]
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

				//假设有下发识别阈值
				if modelDetail.ModelTag[modelTag_index].Confidence >= 0 && float64(u.TargetInfos[i].Score) < modelDetail.ModelTag[modelTag_index].Confidence {
					continue
				}

				whenReport := mmmm.WHENREPORTTYPE("")
				if len(modelDetail.ModelTag[modelTag_index].WhenReport) == 0 {
					// 上报方式切换
					whenReport = v.aiAreas[aiAreas_index].aiModelTypeMapOneToOne.WhenReport
					events = events + task2_when_report_select(doTask, &u.TargetInfos[i], modelDetail.ModelCode, &v, aiAreas_index, &u, whenReport, nil, 0, modelDetail.ModelTag[modelTag_index].Name)
				} else {
					for l := 0; l < len(modelDetail.ModelTag[modelTag_index].WhenReport); l++ {
						// 上报方式切换
						whenReport = mmmm.WHENREPORTTYPE(modelDetail.ModelTag[modelTag_index].WhenReport[l].Name)
						events = events + task2_when_report_select(doTask, &u.TargetInfos[i], modelDetail.ModelCode, &v, aiAreas_index, &u, whenReport, &modelDetail.ModelTag[modelTag_index].WhenReport[l], l, modelDetail.ModelTag[modelTag_index].Name)
					}
				}
			}
		}
	}
	if strings.HasSuffix(events, ",") {
		events = events[:len(events)-1]
	}
	events = events + "]"
	(*img_value)["events"] = gstate.Image_Objetc{
		Object: events,
	}

	return false
}

// 图片分析
func task2(index_num uint) {

	aiScene, err := mmmm.GetAiSceneByID((index_num), true)
	if err != nil {
		loglog.Handler.Info("scene[%d] GetAiSceneByID err : %v", index_num, err)
		return
	}
	if len(aiScene.AiModelLabel) == 0 {
		loglog.Handler.Info("scene[%d] AiModelLabel is 0", index_num)
		return
	}

	doTask := DoTask{
		aiTasks:         make(map[int]AiTask),
		index_num:       index_num,
		cache:           map[string]Cache{},
		lastClean:       time.Now(),
		aihanders:       make(map[string]*gmubiaojiance.Handler),
		aiTasksWithCode: make(map[string]AiTask),
	}

	var push_chan chan gimage.Gimage
	var sub_topic string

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
			if aiTask.aiModel.BaseType != mmmm.BASETYPE_API {
				loglog.Handler.Info("scene[%d] aiModel BaseType is not BASETYPE_API", index_num)
				return
			}
			push_chan = make(chan gimage.Gimage, gimage.Gimage_Cache)
			aiTask.dst = push_chan
			sub_topic = aiModel.Code
		} else {
			if aiTask.aiModel.BaseType == mmmm.BASETYPE_MODEL {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					use_tracker := 1
					if aiTask.aiModelLabel.NoTrack {
						use_tracker = 0
					} else {
						if aiTask.aiModelLabel.TrackType == 2 {
							use_tracker = 2
						}
					}
					newModel := gmubiaojiance.NewHandler(aiTask.aiModel.Code, aiTask.aiModel.AiModelType.Path, int(aiTask.aiModelLabel.ID), 0, last.dst, nil, use_tracker, aiTask.aiModelLabel.ImageType)
					//不进行跳帧
					//newModel := gmubiaojiance.NewHandler(aiTask.aiModel.Code, aiTask.aiModel.AiModelType.Path, int(aiTask.aiModelLabel.ID), 0, last.dst, nil, 0, aiTask.aiModelLabel.ImageType)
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
					gdata_handler := gdata.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, &doTask, func(id string, image gimage.Gimage, para any) bool {
						//这里去做操作,然后根据唯一标识符给应答
						value := image.GetValue()
						subobject, ok := value[sub_topic+"sub"]
						if ok {
							//这里执行检测功能
							models_detection_match(&value, &doTask)

							valueByte, _ := json.Marshal(value)
							go noqM.PubMsgStr(subobject.Object, string(valueByte))
						}
						return false
					})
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
					//单纯用来传递数据
					gdata_handler := gdata.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, &doTask, nil)
					if isOut {
						aiTask.dst = gdata_handler.GetChan()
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
			} else if aiTask.aiModel.BaseType == mmmm.BASETYPE_CLOUDMODEL {
				last, ok := doTask.aiTasks[num-1]
				if ok && last.dst != nil {
					//云端算法处理
					isOut := true
					if i+1 == len(aiScene.AiModelLabel) {
						isOut = false
					}
					gdata_handler := gdata.NewHandler(strconv.Itoa(num), last.dst, nil, isOut, &doTask, models_detection)
					if isOut {
						aiTask.dst = gdata_handler.GetChan()
					}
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

	//退出的时候执行
	defer func() {
		if push_chan != nil {
			close(push_chan)
		}
	}()

	//接收其他线程的api请求
	subch := noqM.GetChanStr(sub_topic)
	defer noqM.DelChanStr(sub_topic, subch)

	loglog.Handler.Info("task2 %s start", sub_topic)

	doai.Add("/ai/"+sub_topic, sub_topic)
	doai.Add("/api/ai/"+sub_topic, sub_topic)

	for {
		v, ok := <-subch
		if ok {
			v.Result <- nil
			//送去推理
			if aiReq, ok := v.Obj.(protocol.AiReq); ok {
				sourcebuffer, err := base64.StdEncoding.DecodeString(aiReq.Image)
				if err == nil {
					img, _ := gcv.IMDecode(sourcebuffer, gcv.IMReadUnchanged)
					if img.Ptr() != nil && !img.Empty() {
						var send gimage.Gimage
						// send = imagenormal.NewImageFromGcvWithdata(&img, -1, sub_topic+"sub", aiReq.UUID)
						// send = imagenormal.NewImageFromGcvWithdataBig(&img, -1, sub_topic+"sub", aiReq.UUID, aiReq.Big, 0, sourcebuffer)
						send = imagenormal.NewImageFromGcvWithdataBigMap(&img, -1, map[string]string{
							sub_topic + "sub": aiReq.UUID,
							"cloud":           string(protocol.EncodeCmdStr(aiReq.AiControl)),
						}, aiReq.Big, 0, sourcebuffer)
						push_chan <- send
					} else {
						go func() {
							time.Sleep(time.Millisecond * 100)
							noqM.PubMsgStr(aiReq.UUID, "image is err")
						}()
					}
				}
			}
		}
	}

}
