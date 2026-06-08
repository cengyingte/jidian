package task

import (
	"fmt"
	"snpack/gdo/gimage"
	"strings"
	"time"
	"yldetection/models"
	"yldetection/models/mmmm"
	"yldetection/user/protocol"
	"yldetection/work/gps"

	"gitee.com/wulalade/hwpack/loglog"
)

func savefirst_notrack(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, aiModelLabelPara_one *mmmm.AiModelLabelPara, alltargetRec *protocol.TargetRec) {
	//上传流程,保存图片并插入数据库
	if *full_name == "" {
		*full_name = auto_name(doTask, nowtime)
	}
	img.SaveImage(*full_name)

	result := models.Result{
		PostID:  v.aiAreas[j].aiModelTypeMapOneToOne.PostId,
		EventId: "", //这里和有追踪的不同
		Event:   v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value,
		BoxX1:   float64(TargetInfos.Box[0]),
		BoxY1:   float64(TargetInfos.Box[1]),
		BoxX2:   float64(TargetInfos.Box[2]),
		BoxY2:   float64(TargetInfos.Box[3]),
		Score:   float64(TargetInfos.Score),
		ImgPath: *full_name,
		BigFlag: img.IsBig(),
	}
	//gps数据添加
	lastgga := gps.GetGGALast()
	gga := gps.GetGGA()
	rmc := gps.GetRMC()
	result.Speed = rmc.Speed
	result.LastLatitude = lastgga.Latitude
	result.LastLongitude = lastgga.Longitude
	result.Latitude = gga.Latitude
	result.Longitude = gga.Longitude
	// result.AiSceneID = v.aiModelLabel.AiSceneID
	result.AiSceneID = doTask.index_num
	if aiModelLabelPara_one != nil {
		result.LocalName = aiModelLabelPara_one.Region
		result.Points = getPointReal(img.GetWidth(), img.GetHeight(), aiModelLabelPara_one)
	}
	var realAiArea *AiArea
	result.AllBoxs = "["
	for i := 0; i < (alltargetRec.Num); i++ {
		realAiArea = getRealAiArea(v, alltargetRec.TargetInfos[i].ClassID)
		if realAiArea == nil {
			continue
		}
		if realAiArea.aiModelTypeMapOneToOne.Disable {
			continue
		}
		result.AllBoxs = result.AllBoxs + fmt.Sprintf(`{"code":"%s","score":%.2f,"box":[%d,%d,%d,%d]},`, v.aiModel.Code+"_"+realAiArea.aiModelTypeMapOneToOne.Value, alltargetRec.TargetInfos[i].Score, int(alltargetRec.TargetInfos[i].Box[0]), int(alltargetRec.TargetInfos[i].Box[1]), int(alltargetRec.TargetInfos[i].Box[2]), int(alltargetRec.TargetInfos[i].Box[3]))
		// if alltargetRec.TargetInfos[i].ClassID != TargetInfos.ClassID {
		// 	continue
		// }
		// if float64(alltargetRec.TargetInfos[i].Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score-1 {
		// 	continue
		// }
		// result.AllBoxs = result.AllBoxs + fmt.Sprintf("[%d,%d,%d,%d],", int(alltargetRec.TargetInfos[i].Box[0]), int(alltargetRec.TargetInfos[i].Box[1]), int(alltargetRec.TargetInfos[i].Box[2]), int(alltargetRec.TargetInfos[i].Box[3]))
		// if i+1 != (alltargetRec.Num) {
		// 	result.AllBoxs = result.AllBoxs + ","
		// }
	}
	if strings.HasSuffix(result.AllBoxs, ",") {
		result.AllBoxs = result.AllBoxs[:len(result.AllBoxs)-1]
	}
	result.AllBoxs = result.AllBoxs + "]"
	result.CreatedAt = img.GetTime()

	result.Width = img.GetWidth()
	result.Height = img.GetHeight()

	result.TaskId = doTask.taskId

	go func() {
		_, err := result.Create()
		if err != nil {
			loglog.Handler.Info("scene[%d] created err : %v", doTask.index_num, err)
		}
	}()
}

func when_report_first_notrack(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, when_report *protocol.WhenReport_t) {
	if when_report == nil {
		//静态区域
		if len(v.aiAreas[j].aiModelLabelPara) == 0 {
			//不携带单独区域
			if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {
				//上传流程,保存图片并插入数据库
				savefirst_notrack(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, alltargetRec)
			}
		} else {
			//有独立区域
			if float64(TargetInfos.Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score {
				return
			}
			//查找所属区域位置
			ret := FoundArea(TargetInfos, v.aiAreas[j], img.GetWidth(), img.GetHeight())
			if ret >= 0 {
				//上传流程,保存图片并插入数据库
				savefirst_notrack(img, doTask, TargetInfos, k, v, j, nowtime, full_name, &v.aiAreas[j].aiModelLabelPara[ret], alltargetRec)
			}
		}
	} else {
		//动态类型
		if when_report.AreasType == "" || when_report.AreasMax <= 0 || when_report.AreasMax > 8 {
			//不携带单独区域
			if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {
				//上传流程,保存图片并插入数据库
				savefirst_notrack(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, alltargetRec)
			}
		} else {
			//有独立区域
			if float64(TargetInfos.Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score {
				return
			}
			//有携带单独的区域
			ret := FoundIsArea(TargetInfos, *when_report, img.GetWidth(), img.GetHeight())
			if !ret {
				//不在设定的区域内部

			} else {
				//在设定的区域内部
				//上传流程,保存图片并插入数据库
				savefirst_notrack(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, alltargetRec)
			}
		}
	}
}

func savefirst_track(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, aiModelLabelPara_one *mmmm.AiModelLabelPara, ccc string, new_event string, alltargetRec *protocol.TargetRec, reload_name string, direct int, region string) {
	//上传流程,保存图片并插入数据库
	if *full_name == "" {
		*full_name = auto_name(doTask, nowtime)
	}
	img.SaveImage(*full_name)

	result := models.Result{
		PostID:     v.aiAreas[j].aiModelTypeMapOneToOne.PostId,
		EventId:    ccc,
		Event:      v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value,
		BoxX1:      float64(TargetInfos.Box[0]),
		BoxY1:      float64(TargetInfos.Box[1]),
		BoxX2:      float64(TargetInfos.Box[2]),
		BoxY2:      float64(TargetInfos.Box[3]),
		Score:      float64(TargetInfos.Score),
		ImgPath:    *full_name,
		BigFlag:    img.IsBig(),
		PlateNo:    TargetInfos.PlateNO,
		PlateColor: TargetInfos.PlateColor,
		Direct:     direct,
	}
	if new_event != "" {
		result.Event = result.Event + "_" + new_event
	}
	if reload_name != "" {
		result.Event = reload_name
	}
	//gps数据添加
	lastgga := gps.GetGGALast()
	gga := gps.GetGGA()
	rmc := gps.GetRMC()
	result.Speed = rmc.Speed
	result.LastLatitude = lastgga.Latitude
	result.LastLongitude = lastgga.Longitude
	result.Latitude = gga.Latitude
	result.Longitude = gga.Longitude
	// result.AiSceneID = v.aiModelLabel.AiSceneID
	result.AiSceneID = doTask.index_num
	if aiModelLabelPara_one != nil {
		result.LocalName = aiModelLabelPara_one.Region
		result.Points = getPointReal(img.GetWidth(), img.GetHeight(), aiModelLabelPara_one)
	}
	if region != "" {
		result.LocalName = region
	}
	var realAiArea *AiArea
	result.AllBoxs = "["
	for i := 0; i < (alltargetRec.Num); i++ {
		realAiArea = getRealAiArea(v, alltargetRec.TargetInfos[i].ClassID)
		if realAiArea == nil {
			continue
		}
		if realAiArea.aiModelTypeMapOneToOne.Disable {
			continue
		}
		if realAiArea.aiModelTypeMapOneToOne.WhenReport == mmmm.WHENREPORTTYPE_ASSOCIATION_CACHE {
			continue
		}
		result.AllBoxs = result.AllBoxs + fmt.Sprintf(`{"code":"%s","score":%.2f,"box":[%d,%d,%d,%d]},`, v.aiModel.Code+"_"+realAiArea.aiModelTypeMapOneToOne.Value, alltargetRec.TargetInfos[i].Score, int(alltargetRec.TargetInfos[i].Box[0]), int(alltargetRec.TargetInfos[i].Box[1]), int(alltargetRec.TargetInfos[i].Box[2]), int(alltargetRec.TargetInfos[i].Box[3]))
		// if alltargetRec.TargetInfos[i].ClassID != TargetInfos.ClassID {
		// 	continue
		// }
		// if float64(alltargetRec.TargetInfos[i].Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score-1 {
		// 	continue
		// }
		// result.AllBoxs = result.AllBoxs + fmt.Sprintf("[%d,%d,%d,%d],", int(alltargetRec.TargetInfos[i].Box[0]), int(alltargetRec.TargetInfos[i].Box[1]), int(alltargetRec.TargetInfos[i].Box[2]), int(alltargetRec.TargetInfos[i].Box[3]))
		// if i+1 != (alltargetRec.Num) {
		// 	result.AllBoxs = result.AllBoxs + ","
		// }
	}
	if strings.HasSuffix(result.AllBoxs, ",") {
		result.AllBoxs = result.AllBoxs[:len(result.AllBoxs)-1]
	}
	result.AllBoxs = result.AllBoxs + "]"
	result.CreatedAt = img.GetTime()

	result.Width = img.GetWidth()
	result.Height = img.GetHeight()

	result.TaskId = doTask.taskId

	go func() {
		_, err := result.Create()
		if err != nil {
			loglog.Handler.Info("scene[%d] created err : %v", doTask.index_num, err)
		}
	}()
}

func when_report_first_track(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, ccc string, when_report *protocol.WhenReport_t) {

	// ccc := strconv.Itoa(k) + "_" + strconv.Itoa(TargetInfos.ClassID) + "_" + strconv.Itoa(TargetInfos.Id)
	// ccc := k + "_" + strconv.Itoa(TargetInfos.ClassID) + "_" + strconv.Itoa(TargetInfos.Id)
	if when_report == nil {
		//静态类型
		if len(v.aiAreas[j].aiModelLabelPara) == 0 {
			//不携带单独区域
			if oldcache, foud_ok := doTask.cache[ccc]; foud_ok {
				//已经存在了,刷新缓存值
				doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: oldcache.first, box: oldcache.box}
				return
			}
			if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {
				doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box}
				savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "", alltargetRec, "", -1, "")
			}
		} else {
			//有独立区域
			//查找所属区域位置
			ret := FoundArea(TargetInfos, v.aiAreas[j], img.GetWidth(), img.GetHeight())
			if ret == -1 {
				//没有找到符合的区域
				if oldcache, foud_ok := doTask.cache[ccc]; foud_ok {
					//已经存在了,刷新缓存值
					oldcache.t = *nowtime
					doTask.cache[ccc] = oldcache
					return
				}
			} else {
				region := v.aiAreas[j].aiModelLabelPara[ret].Region
				oldcache, foud_ok := doTask.cache[ccc]
				if !foud_ok {
					if float64(TargetInfos.Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score {
						return
					}
					doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, region: region}
					savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, &v.aiAreas[j].aiModelLabelPara[ret], ccc, "", alltargetRec, "", -1, region)
					return
				}
				if oldcache.region != region {
					if float64(TargetInfos.Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score {
						//已经存在了,小于阈值,只刷新缓存值
						oldcache.t = *nowtime
						doTask.cache[ccc] = oldcache
						return
					}
					savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, &v.aiAreas[j].aiModelLabelPara[ret], ccc, "", alltargetRec, "", -1, region)
				}
				oldcache.t = *nowtime
				oldcache.box = TargetInfos.Box
				oldcache.region = region
				doTask.cache[ccc] = oldcache
				return
			}
		}
	} else {
		//动态类型
		if when_report.AreasType == "" || when_report.AreasMax <= 0 || when_report.AreasMax > 8 {
			//不携带单独区域
			if oldcache, foud_ok := doTask.cache[ccc]; foud_ok {
				//已经存在了,刷新缓存值
				doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: oldcache.first, box: oldcache.box}
				return
			}
			if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {
				doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box}
				savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "", alltargetRec, "", -1, "")
			}
		} else {
			//有携带单独的区域
			ret := FoundIsArea(TargetInfos, *when_report, img.GetWidth(), img.GetHeight())
			if !ret {
				//不在设定的区域内部
				if oldcache, foud_ok := doTask.cache[ccc]; foud_ok {
					//已经存在了,刷新缓存值
					oldcache.t = *nowtime
					doTask.cache[ccc] = oldcache
					return
				}
			} else {
				region := when_report.AreasName
				oldcache, foud_ok := doTask.cache[ccc]
				if !foud_ok {
					if float64(TargetInfos.Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score {
						return
					}
					doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, region: region}
					savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "", alltargetRec, "", oldcache.direct, region)
					return
				}
				oldcache.t = *nowtime
				oldcache.box = TargetInfos.Box
				oldcache.region = region
				doTask.cache[ccc] = oldcache
				return
			}
		}
	}

}

func when_report_first(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, ccc string, when_report *protocol.WhenReport_t) {
	if TargetInfos.Id == -1 {
		when_report_first_notrack(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec, when_report)
	} else {
		when_report_first_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec, ccc, when_report)
	}

}
