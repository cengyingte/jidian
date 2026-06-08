package task

import (
	"fmt"
	"math"
	"snpack/gdo/gimage"
	"time"
	"yldetection/models"
	"yldetection/models/mmmm"
	"yldetection/user/protocol"
	"yldetection/work/gps"

	"gitee.com/wulalade/hwpack/loglog"
)

func getBoxShortLine(box []float64) float64 {
	width := box[2] - box[0]
	height := box[3] - box[1]
	if width < height {
		return width
	}
	return height
}

// 计算两个目标框中心点的距离
func calculateBoxCenterDistance(box1, box2 []float64) float64 {
	if len(box1) < 4 || len(box2) < 4 {
		return 0
	}
	// 计算第一个框的中心点
	center1X := (box1[0] + box1[2]) / 2
	center1Y := (box1[1] + box1[3]) / 2

	// 计算第二个框的中心点
	center2X := (box2[0] + box2[2]) / 2
	center2Y := (box2[1] + box2[3]) / 2

	// 计算x轴和y轴的差值
	dx := center1X - center2X
	dy := center1Y - center2Y

	// 计算欧几里得距离
	distance := math.Sqrt(float64(dx*dx + dy*dy))

	return distance
}

func isStartSport() {

}

func savesport_notrack(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, aiModelLabelPara_one *mmmm.AiModelLabelPara, alltargetRec *protocol.TargetRec) {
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
	result.AiSceneID = v.aiModelLabel.AiSceneID
	if aiModelLabelPara_one != nil {
		result.LocalName = aiModelLabelPara_one.Region
		result.Points = getPointReal(img.GetWidth(), img.GetHeight(), aiModelLabelPara_one)
	}
	result.AllBoxs = "["
	for i := 0; i < (alltargetRec.Num); i++ {
		if alltargetRec.TargetInfos[i].ClassID != TargetInfos.ClassID {
			continue
		}
		// if float64(alltargetRec.TargetInfos[i].Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score-1 {
		// 	continue
		// }
		result.AllBoxs = result.AllBoxs + fmt.Sprintf("[%d,%d,%d,%d]", int(alltargetRec.TargetInfos[i].Box[0]), int(alltargetRec.TargetInfos[i].Box[1]), int(alltargetRec.TargetInfos[i].Box[2]), int(alltargetRec.TargetInfos[i].Box[3]))
		if i+1 != (alltargetRec.Num) {
			result.AllBoxs = result.AllBoxs + ","
		}
	}
	result.AllBoxs = result.AllBoxs + "]"

	go func() {
		_, err := result.Create()
		if err != nil {
			loglog.Handler.Info("scene[%d] created err : %v", doTask.index_num, err)
		}
	}()
}

func when_report_sport_notrack(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec) {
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
}

func savesport_track(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, aiModelLabelPara_one *mmmm.AiModelLabelPara, ccc string, new_event string, alltargetRec *protocol.TargetRec) {
	//上传流程,保存图片并插入数据库
	if *full_name == "" {
		*full_name = auto_name(doTask, nowtime)
	}
	img.SaveImage(*full_name)

	result := models.Result{
		PostID:  v.aiAreas[j].aiModelTypeMapOneToOne.PostId,
		EventId: ccc,
		Event:   v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value,
		BoxX1:   float64(TargetInfos.Box[0]),
		BoxY1:   float64(TargetInfos.Box[1]),
		BoxX2:   float64(TargetInfos.Box[2]),
		BoxY2:   float64(TargetInfos.Box[3]),
		Score:   float64(TargetInfos.Score),
		ImgPath: *full_name,
		BigFlag: img.IsBig(),
	}
	if new_event != "" {
		result.Event = result.Event + "_" + new_event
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
	result.AiSceneID = v.aiModelLabel.AiSceneID
	if aiModelLabelPara_one != nil {
		result.LocalName = aiModelLabelPara_one.Region
		result.Points = getPointReal(img.GetWidth(), img.GetHeight(), aiModelLabelPara_one)
	}
	result.AllBoxs = "["
	for i := 0; i < (alltargetRec.Num); i++ {
		if alltargetRec.TargetInfos[i].ClassID != TargetInfos.ClassID {
			continue
		}
		// if float64(alltargetRec.TargetInfos[i].Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score-1 {
		// 	continue
		// }
		result.AllBoxs = result.AllBoxs + fmt.Sprintf("[%d,%d,%d,%d]", int(alltargetRec.TargetInfos[i].Box[0]), int(alltargetRec.TargetInfos[i].Box[1]), int(alltargetRec.TargetInfos[i].Box[2]), int(alltargetRec.TargetInfos[i].Box[3]))
		if i+1 != (alltargetRec.Num) {
			result.AllBoxs = result.AllBoxs + ","
		}
	}
	result.AllBoxs = result.AllBoxs + "]"

	go func() {
		_, err := result.Create()
		if err != nil {
			loglog.Handler.Info("scene[%d] created err : %v", doTask.index_num, err)
		}
	}()
}

func when_report_sport_track(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, ccc string) {

	saveImgFlag := false
	fmt.Printf("TargetInfos id: [%v],classid: [%v],box: [%v]\n", TargetInfos.Id, TargetInfos.ClassID, TargetInfos.Box)
	// ccc := k + "_" + strconv.Itoa(TargetInfos.ClassID) + "_" + strconv.Itoa(TargetInfos.Id)
	//这里去做处理
	if len(v.aiAreas[j].aiModelLabelPara) == 0 {
		fmt.Printf("不携带单独区域\n")
		//不携带单独区域
		if oldcache, foud_ok := doTask.cache[ccc]; foud_ok {
			//10秒内运动停止时清除二次判断标识,同时清除标记与缓存
			if oldcache.second_select && oldcache.first.Add(time.Second*10).Before(*nowtime) {
				if calculateBoxCenterDistance(TargetInfos.Box, oldcache.box) < (2 * getBoxShortLine(TargetInfos.Box)) {
					delete(doTask.cache, ccc)
					//oldcache.second_select = false
					saveImgFlag = true
				} else {
					doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, second_select: true}
				}
			} else if !oldcache.second_select && calculateBoxCenterDistance(TargetInfos.Box, oldcache.box) > (2*getBoxShortLine(TargetInfos.Box)) {
				//已经存在,判断运动距离是否超过物体大小的短边*2
				doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, second_select: true}
				saveImgFlag = true

			} else if oldcache.second_select && oldcache.t.Add(time.Second*3).Before(*nowtime) {
				//运动状态每3秒保存一次图片
				doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: oldcache.first, box: oldcache.box, second_select: true}
				saveImgFlag = true
			}

			if saveImgFlag {
				savesport_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "", alltargetRec)
			}
			return
		}
		if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {
			doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box}
			//
		}
	} else {
		//有独立区域
		// if float64(TargetInfos.Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score {
		// 	return
		// }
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
				return
			}
			if oldcache.region != region {
				if float64(TargetInfos.Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score {
					//已经存在了,小于阈值,只刷新缓存值
					oldcache.t = *nowtime
					doTask.cache[ccc] = oldcache
					return
				}
				//10秒内运动停止时清除二次判断标识,同时清除标记与缓存
				if oldcache.second_select && oldcache.first.Add(time.Second*10).Before(*nowtime) {
					if calculateBoxCenterDistance(TargetInfos.Box, oldcache.box) < (2 * getBoxShortLine(TargetInfos.Box)) {
						delete(doTask.cache, ccc)
						saveImgFlag = true
					} else {
						doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, second_select: true, region: region}
					}
				} else if !oldcache.second_select && calculateBoxCenterDistance(TargetInfos.Box, oldcache.box) > (2*getBoxShortLine(TargetInfos.Box)) {
					//已经存在,判断运动距离是否超过物体大小的短边*3
					doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, second_select: true, region: region}
					saveImgFlag = true

				} else if oldcache.second_select && oldcache.t.Add(time.Second*3).Before(*nowtime) {
					//运动状态每3秒保存一次图片 不刷新坐标
					doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: oldcache.first, box: oldcache.box, second_select: true, region: region}
					saveImgFlag = true
				}
				if saveImgFlag {
					savesport_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "", alltargetRec)
				}
				//	savesport_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, &v.aiAreas[j].aiModelLabelPara[ret], ccc, "", alltargetRec)
			}
			//doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: oldcache.first, box: oldcache.box, region: region}
			return
		}
	}
}

func when_report_sport(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, ccc string) {
	if TargetInfos.Id == -1 {

	} else {
		when_report_sport_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec, ccc)
	}
}
