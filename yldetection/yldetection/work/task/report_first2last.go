package task

import (
	"snpack/gdo/gimage"
	"time"
	"yldetection/models/mmmm"
	"yldetection/user/protocol"
	"yldetection/work/gps"
)

func (oldcache *Cache) savefirst2last_remove(index_num int, w, h int, taskId string) {
	if !oldcache.second_select {
		return
	}
	// savebest_track(index_num, oldcache.box, oldcache.score, oldcache.full_name, nil, oldcache.ccc, "LAST", oldcache.post_id, oldcache.event, oldcache.lastgga, oldcache.gga, oldcache.rmc, oldcache.aiSceneID, oldcache.unixMilli, w, h, taskId)
	savebest_track(index_num, oldcache.box, oldcache.score, oldcache.full_name, nil, oldcache.key, "LAST", oldcache.post_id, oldcache.event, oldcache.lastgga, oldcache.gga, oldcache.rmc, oldcache.aiSceneID, oldcache.unixMilli, w, h, taskId, oldcache.direct, oldcache.region)
}

func when_report_first2last_track(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, ccc string, when_report *protocol.WhenReport_t) {

	if when_report == nil {
		//静态类型
		if len(v.aiAreas[j].aiModelLabelPara) == 0 {
			//不携带单独区域
			if oldcache, foud_ok := doTask.cache[ccc]; foud_ok {
				//已经存在了,刷新缓存值,1秒存1张
				if oldcache.t.Add(time.Second).After(*nowtime) {
					return
				}
				jpge_auto_save(img, doTask, nowtime, full_name)
				oldcache.t = *nowtime
				oldcache.box = TargetInfos.Box
				oldcache.full_name = *full_name
				oldcache.lastgga = gps.GetGGALast()
				oldcache.gga = gps.GetGGA()
				oldcache.rmc = gps.GetRMC()
				oldcache.unixMilli = nowtime.UnixMilli()
				doTask.cache[ccc] = oldcache
				return
			}
			if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {

				jpge_auto_save(img, doTask, nowtime, full_name)

				doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, second_select: true, whenReport: mmmm.WHENREPORTTYPE_FIRST2LAST, event: v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value, full_name: *full_name}
				savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "FIRST", alltargetRec, "", -1, "")
			}
		} else {
			//有独立区域

		}
	} else {
		//动态类型
		if when_report.AreasType == "" || when_report.AreasMax <= 0 || when_report.AreasMax > 8 {
			//不携带单独区域
			if oldcache, foud_ok := doTask.cache[ccc]; foud_ok {
				//已经存在了,刷新缓存值,1秒存1张
				if oldcache.t.Add(time.Second).After(*nowtime) {
					return
				}
				jpge_auto_save(img, doTask, nowtime, full_name)
				oldcache.t = *nowtime
				oldcache.box = TargetInfos.Box
				oldcache.full_name = *full_name
				oldcache.lastgga = gps.GetGGALast()
				oldcache.gga = gps.GetGGA()
				oldcache.rmc = gps.GetRMC()
				oldcache.unixMilli = nowtime.UnixMilli()
				doTask.cache[ccc] = oldcache
				return
			}
			if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {

				jpge_auto_save(img, doTask, nowtime, full_name)

				doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, second_select: true, whenReport: mmmm.WHENREPORTTYPE_FIRST2LAST, event: v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value, full_name: *full_name}
				savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "FIRST", alltargetRec, "", -1, "")
			}
		} else {
			//有携带单独的区域
			ret := FoundIsArea(TargetInfos, *when_report, img.GetWidth(), img.GetHeight())
			if !ret {
				//不在设定的区域内部
				if oldcache, foud_ok := doTask.cache[ccc]; foud_ok {
					//已经存在了,刷新缓存值
					oldcache.t = *nowtime
					oldcache.box = TargetInfos.Box
					doTask.cache[ccc] = oldcache

					if oldcache.second_select {
						//上报过进入,如果检测到离开要上报离开
						oldcache.second_select = false
						doTask.cache[ccc] = oldcache
						savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "LAST", alltargetRec, "", -1, oldcache.region)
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

					jpge_auto_save(img, doTask, nowtime, full_name)

					doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, region: region, second_select: true, whenReport: mmmm.WHENREPORTTYPE_FIRST2LAST, event: v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value, full_name: *full_name}
					savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "FIRST", alltargetRec, "", -1, region)
					return
				}

				if oldcache.second_select {
					//持续是在区域内,刷新缓存值,1秒存1张
					if oldcache.t.Add(time.Second).After(*nowtime) {
						return
					}
					jpge_auto_save(img, doTask, nowtime, full_name)
					oldcache.t = *nowtime
					oldcache.box = TargetInfos.Box
					oldcache.region = region
					oldcache.full_name = *full_name
					oldcache.lastgga = gps.GetGGALast()
					oldcache.gga = gps.GetGGA()
					oldcache.rmc = gps.GetRMC()
					oldcache.unixMilli = nowtime.UnixMilli()
					doTask.cache[ccc] = oldcache
				} else {
					//上报过离开,如果检测到再次进入,要在上报进入
					oldcache.t = *nowtime
					oldcache.box = TargetInfos.Box
					oldcache.region = region
					oldcache.second_select = true
					doTask.cache[ccc] = oldcache
					savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, "FIRST", alltargetRec, "", -1, region)
				}

				return
			}
		}
	}

}

func when_report_first2last(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, ccc string, when_report *protocol.WhenReport_t) {
	if TargetInfos.Id == -1 {

	} else {
		when_report_first2last_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec, ccc, when_report)
	}

}
