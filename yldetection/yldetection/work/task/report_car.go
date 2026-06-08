package task

import (
	"snpack/gdo/gimage"
	"time"
	"yldetection/models/mmmm"
	"yldetection/user/protocol"
	"yldetection/work/plate"
)

func (oldcache *Cache) detection_direct(h float64) bool {
	if oldcache.direct != -1 {
		return false
	}
	historybox_len := len(oldcache.historybox)
	if historybox_len < 2 {
		return false
	}

	if protocol.IsWithin90Degrees(&protocol.PointT{X: 0, Y: h},
		&protocol.PointT{X: oldcache.historybox[historybox_len-1].Box[0] - oldcache.historybox[0].Box[0], Y: oldcache.historybox[historybox_len-1].Box[1] - oldcache.historybox[0].Box[1]}) {
		oldcache.direct = 0
	} else {
		oldcache.direct = 1
	}
	return true
}

func when_report_car_track(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, ccc string, when_report *protocol.WhenReport_t) {

	if when_report == nil {
		//静态类型
		if len(v.aiAreas[j].aiModelLabelPara) == 0 {
			//不携带单独区域
			if oldcache, foud_ok := doTask.cache[ccc]; foud_ok {
				oldcache.historybox = append(oldcache.historybox, protocol.BoxInfo{Box: TargetInfos.Box, T: *nowtime})
				//已经存在了,刷新缓存值,1秒存1张
				if oldcache.t.Add(time.Second).After(*nowtime) {
					doTask.cache[ccc] = oldcache
					return
				}

				jpge_auto_save(img, doTask, nowtime, full_name)
				oldcache.t = *nowtime
				oldcache.box = TargetInfos.Box
				oldcache.full_name = *full_name
				oldcache.unixMilli = nowtime.UnixMilli()

				oldcache.detection_direct(float64(img.GetHeight()))

				//时间判断
				timeout := time.Second * 8
				//删除缓存并保存
				oldcache.auto_history(nowtime, timeout)

				if oldcache.plateColor == "" || oldcache.plateNO == "" {
					//这里做车牌识别,并赋值
					plate.GetPlat(img, TargetInfos, doTask.index_num)
					oldcache.plateColor = TargetInfos.PlateColor
					oldcache.plateNO = TargetInfos.PlateNO
					if oldcache.plateColor != "" && oldcache.plateNO != "" {
						savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "PLATE", alltargetRec, "", oldcache.direct, "")
					}
				}

				doTask.cache[ccc] = oldcache
				return
			}
			if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {
				if !plate.ISOK_CCC(ccc, nowtime, time.Millisecond*500) {
					return
				}

				plate.GetPlat(img, TargetInfos, doTask.index_num)
				plateColor := TargetInfos.PlateColor
				plateNO := TargetInfos.PlateNO

				jpge_auto_save(img, doTask, nowtime, full_name)

				doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, historybox: []protocol.BoxInfo{
					{Box: TargetInfos.Box, T: *nowtime},
				},
					second_select: true,
					plateNO:       plateNO,
					plateColor:    plateColor,
					whenReport:    mmmm.WHENREPORTTYPE_CAR,
					event:         v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value,
					full_name:     *full_name,
					direct:        -1,
				}

				savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "FIRST", alltargetRec, "", -1, "")
			}
		} else {
			//有独立区域

		}
	} else {
		//时间判断
		timeout := time.Second * 8
		imgCacheInterval := time.Second
		if when_report.DetectTime > 0 {
			timeout = time.Millisecond * time.Duration(when_report.DetectTime)
		}
		if when_report.ImgCacheInterval > 0 {
			imgCacheInterval = time.Millisecond * time.Duration(when_report.ImgCacheInterval)
		}

		//动态类型
		if when_report.AreasType == "" || when_report.AreasMax <= 0 || when_report.AreasMax > 8 {
			//不携带单独区域
			if oldcache, foud_ok := doTask.cache[ccc]; foud_ok {
				oldcache.historybox = append(oldcache.historybox, protocol.BoxInfo{Box: TargetInfos.Box, T: *nowtime})
				//已经存在了,刷新缓存值,1秒存1张
				if oldcache.t.Add(imgCacheInterval).After(*nowtime) {
					doTask.cache[ccc] = oldcache
					return
				}

				jpge_auto_save(img, doTask, nowtime, full_name)
				oldcache.t = *nowtime
				oldcache.box = TargetInfos.Box
				oldcache.full_name = *full_name
				oldcache.unixMilli = nowtime.UnixMilli()

				oldcache.detection_direct(float64(img.GetHeight()))

				//删除缓存并保存
				oldcache.auto_history(nowtime, timeout)

				if oldcache.plateColor == "" || oldcache.plateNO == "" {
					//这里做车牌识别,并赋值
					plate.GetPlat(img, TargetInfos, doTask.index_num)
					oldcache.plateColor = TargetInfos.PlateColor
					oldcache.plateNO = TargetInfos.PlateNO
					if oldcache.plateColor != "" && oldcache.plateNO != "" {
						savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "PLATE", alltargetRec, "", oldcache.direct, "")
					}
				}

				doTask.cache[ccc] = oldcache
				return
			}
			if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {
				if !plate.ISOK_CCC(ccc, nowtime, time.Millisecond*500) {
					return
				}

				plate.GetPlat(img, TargetInfos, doTask.index_num)
				plateColor := TargetInfos.PlateColor
				plateNO := TargetInfos.PlateNO

				jpge_auto_save(img, doTask, nowtime, full_name)

				doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, historybox: []protocol.BoxInfo{
					{Box: TargetInfos.Box, T: *nowtime},
				},
					second_select: true,
					plateNO:       plateNO,
					plateColor:    plateColor,
					whenReport:    mmmm.WHENREPORTTYPE_CAR,
					event:         v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value,
					full_name:     *full_name,
					direct:        -1,
				}

				savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "FIRST", alltargetRec, "", -1, "")
			}
		} else {
			//有携带单独的区域
			ret := FoundIsArea(TargetInfos, *when_report, img.GetWidth(), img.GetHeight())
			if !ret {
				//不在设定的区域内部
				if oldcache, foud_ok := doTask.cache[ccc]; foud_ok {
					//已经存在了,刷新缓存值
					oldcache.historybox = append(oldcache.historybox, protocol.BoxInfo{Box: TargetInfos.Box, T: *nowtime})
					oldcache.t = *nowtime
					oldcache.box = TargetInfos.Box
					doTask.cache[ccc] = oldcache

					if oldcache.second_select {
						//上报过进入,如果检测到离开要上报离开
						oldcache.second_select = false
						doTask.cache[ccc] = oldcache
						savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "LAST", alltargetRec, "", oldcache.direct, oldcache.region)
					}
					return
				}
			} else {
				region := when_report.AreasName
				oldcache, foud_ok := doTask.cache[ccc]
				if !foud_ok {
					if float64(TargetInfos.Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score {
						return
					}

					if !plate.ISOK_CCC(ccc, nowtime, time.Millisecond*500) {
						return
					}

					plate.GetPlat(img, TargetInfos, doTask.index_num)
					plateColor := TargetInfos.PlateColor
					plateNO := TargetInfos.PlateNO

					jpge_auto_save(img, doTask, nowtime, full_name)

					doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, region: region, historybox: []protocol.BoxInfo{
						{Box: TargetInfos.Box, T: *nowtime},
					},
						second_select: true,
						plateNO:       plateNO,
						plateColor:    plateColor,
						whenReport:    mmmm.WHENREPORTTYPE_CAR,
						event:         v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value,
						full_name:     *full_name,
						direct:        -1,
					}

					savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "FIRST", alltargetRec, "", oldcache.direct, region)
					return
				}

				oldcache.historybox = append(oldcache.historybox, protocol.BoxInfo{Box: TargetInfos.Box, T: *nowtime})

				oldcache.detection_direct(float64(img.GetHeight()))

				//删除缓存并保存
				oldcache.auto_history(nowtime, timeout)

				if oldcache.second_select {
					//持续是在区域内,刷新缓存值,1秒存1张
					if oldcache.t.Add(imgCacheInterval).After(*nowtime) {
						doTask.cache[ccc] = oldcache
						return
					}
					jpge_auto_save(img, doTask, nowtime, full_name)
					oldcache.t = *nowtime
					oldcache.box = TargetInfos.Box
					oldcache.region = region
					oldcache.full_name = *full_name
					oldcache.unixMilli = nowtime.UnixMilli()

					if oldcache.plateColor == "" || oldcache.plateNO == "" {
						//这里做车牌识别,并赋值
						plate.GetPlat(img, TargetInfos, doTask.index_num)
						oldcache.plateColor = TargetInfos.PlateColor
						oldcache.plateNO = TargetInfos.PlateNO
						if oldcache.plateColor != "" && oldcache.plateNO != "" {
							savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "PLATE", alltargetRec, "", oldcache.direct, oldcache.region)
						}
					}

					doTask.cache[ccc] = oldcache
				} else {
					//上报过离开,如果检测到再次进入,要在上报进入
					oldcache.t = *nowtime
					oldcache.box = TargetInfos.Box
					oldcache.region = region
					oldcache.second_select = true
					doTask.cache[ccc] = oldcache
					savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "FIRST", alltargetRec, "", oldcache.direct, oldcache.region)
				}

				return
			}
		}
	}

}

func when_report_car(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, ccc string, when_report *protocol.WhenReport_t) {
	if TargetInfos.Id == -1 {

	} else {
		when_report_car_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec, ccc, when_report)
	}

}
