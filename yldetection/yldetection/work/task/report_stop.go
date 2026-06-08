package task

import (
	"snpack/gdo/gimage"
	"time"
	"yldetection/models/mmmm"
	"yldetection/user/protocol"
)

func (c *Cache) auto_history(nowtime *time.Time, stoptime time.Duration) {
	starttime := nowtime.Add(-stoptime)
	historybox_len := len(c.historybox)
	for i := 0; i < historybox_len; i++ {
		if c.historybox[i].T.After(starttime) {
			c.historybox = c.historybox[i:]
			break
		}
	}
}
func (c *Cache) detection_history(w, h int) bool {

	historybox_len := len(c.historybox)
	if historybox_len == 1 {
		return false
	}
	// for i := 0; i < historybox_len-1; i++ {
	// 	if !protocol.IsStop(c.historybox[i].Box, c.historybox[i+1].Box, w, h) {
	// 		return false
	// 	}
	// }
	if !protocol.IsStop(c.historybox[0].Box, c.historybox[historybox_len-1].Box, w, h) {
		return false
	}
	return true
}

func when_report_stop_notrack(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec) {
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

func when_report_stop_track(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, ccc string, when_report *protocol.WhenReport_t) {

	// ccc := strconv.Itoa(k) + "_" + strconv.Itoa(TargetInfos.ClassID) + "_" + strconv.Itoa(TargetInfos.Id)
	// ccc := k + "_" + strconv.Itoa(TargetInfos.ClassID) + "_" + strconv.Itoa(TargetInfos.Id)
	if when_report == nil {
		//这里去做处理
		if len(v.aiAreas[j].aiModelLabelPara) == 0 {
			//不携带单独区域
			if oldcache, foud_ok := doTask.cache[ccc]; foud_ok {
				//已经存在了,刷新缓存值
				oldcache.t = *nowtime
				oldcache.historybox = append(oldcache.historybox, protocol.BoxInfo{Box: TargetInfos.Box, T: *nowtime})

				//时间判断
				timeout := time.Second * 8
				new_event := string(mmmm.WHENREPORTTYPE_STOP)
				reload_name := ""

				//删除缓存并保存
				oldcache.auto_history(nowtime, timeout)
				doTask.cache[ccc] = oldcache

				//需要判断Xms后区域位移过小
				if !oldcache.second_select && oldcache.first.Add(timeout).Before(*nowtime) && oldcache.detection_history(img.GetWidth(), img.GetHeight()) {
					oldcache.t = *nowtime
					oldcache.box = TargetInfos.Box
					oldcache.second_select = true
					doTask.cache[ccc] = oldcache

					//这里上传
					savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, new_event, alltargetRec, reload_name, -1, "")
				}
				return
			}
			if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {
				doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, historybox: []protocol.BoxInfo{
					{Box: TargetInfos.Box, T: *nowtime},
				}}
			}
		} else {
			// //有独立区域
			// //查找所属区域位置
			// ret := FoundArea(TargetInfos, v.aiAreas[j], img.GetWidth(), img.GetHeight())
			// if ret == -1 {
			// 	//没有找到符合的区域
			// 	if oldcache, foud_ok := doTask.cache[ccc]; foud_ok {
			// 		//已经存在了,刷新缓存值
			// 		oldcache.t = *nowtime
			// 		doTask.cache[ccc] = oldcache
			// 		return
			// 	}
			// } else {
			// 	region := v.aiAreas[j].aiModelLabelPara[ret].Region
			// 	oldcache, foud_ok := doTask.cache[ccc]
			// 	if !foud_ok {
			// 		if float64(TargetInfos.Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score {
			// 			return
			// 		}
			// 		doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, region: region}
			// 		//savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, &v.aiAreas[j].aiModelLabelPara[ret], ccc, "")
			// 		return
			// 	}
			// 	if oldcache.region != region {
			// 		if float64(TargetInfos.Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score {
			// 			//已经存在了,小于阈值,只刷新缓存值
			// 			oldcache.t = *nowtime
			// 			doTask.cache[ccc] = oldcache
			// 			return
			// 		}
			// 		//savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, &v.aiAreas[j].aiModelLabelPara[ret], ccc, "")
			// 	}
			// 	doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: oldcache.first, box: oldcache.box, region: region}
			// 	return
			// }
		}
	} else {
		//动态类型
		if when_report.AreasType == "" || when_report.AreasMax <= 0 || when_report.AreasMax > 8 {
			//不携带单独区域
			if oldcache, foud_ok := doTask.cache[ccc]; foud_ok {
				//已经存在了,刷新缓存值
				oldcache.t = *nowtime
				oldcache.historybox = append(oldcache.historybox, protocol.BoxInfo{Box: TargetInfos.Box, T: *nowtime})

				//时间判断
				timeout := time.Second * 8
				new_event := string(mmmm.WHENREPORTTYPE_STOP)
				reload_name := ""
				if when_report != nil && when_report.DetectTime > 0 {
					timeout = time.Millisecond * time.Duration(when_report.DetectTime)
					new_event = when_report.Name
					reload_name = when_report.RulesName
				}

				//删除缓存并保存
				oldcache.auto_history(nowtime, timeout)
				doTask.cache[ccc] = oldcache

				//需要判断Xms后区域位移过小
				if !oldcache.second_select && oldcache.first.Add(timeout).Before(*nowtime) && oldcache.detection_history(img.GetWidth(), img.GetHeight()) {
					oldcache.t = *nowtime
					oldcache.box = TargetInfos.Box
					oldcache.second_select = true
					doTask.cache[ccc] = oldcache

					//这里上传
					savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, new_event, alltargetRec, reload_name, -1, "")
				}
				return
			}
			if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {
				doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, historybox: []protocol.BoxInfo{
					{Box: TargetInfos.Box, T: *nowtime},
				}}
			}
		} else {
			//有携带单独的区域
			ret := FoundIsArea(TargetInfos, *when_report, img.GetWidth(), img.GetHeight())
			if !ret {
				//不在设定的区域内部
				if oldcache, foud_ok := doTask.cache[ccc]; foud_ok {
					//已经存在了,刷新缓存值
					oldcache.t = *nowtime
					oldcache.historybox = append(oldcache.historybox, protocol.BoxInfo{Box: TargetInfos.Box, T: *nowtime})

					//时间判断
					timeout := time.Second * 8
					if when_report != nil && when_report.DetectTime > 0 {
						timeout = time.Millisecond * time.Duration(when_report.DetectTime)
					}

					//删除缓存并保存
					oldcache.auto_history(nowtime, timeout)
					doTask.cache[ccc] = oldcache
					return
				}
			} else {
				//在设定区域内
				if oldcache, foud_ok := doTask.cache[ccc]; foud_ok {
					//已经存在了,刷新缓存值
					oldcache.t = *nowtime
					oldcache.historybox = append(oldcache.historybox, protocol.BoxInfo{Box: TargetInfos.Box, T: *nowtime})

					//时间判断
					timeout := time.Second * 8
					new_event := string(mmmm.WHENREPORTTYPE_STOP)
					reload_name := ""
					if when_report != nil && when_report.DetectTime > 0 {
						timeout = time.Millisecond * time.Duration(when_report.DetectTime)
						new_event = when_report.Name
						reload_name = when_report.RulesName
					}

					//删除缓存并保存
					oldcache.auto_history(nowtime, timeout)
					doTask.cache[ccc] = oldcache

					//需要判断Xms后区域位移过小
					if !oldcache.second_select && oldcache.first.Add(timeout).Before(*nowtime) && oldcache.detection_history(img.GetWidth(), img.GetHeight()) {
						oldcache.t = *nowtime
						oldcache.box = TargetInfos.Box
						oldcache.second_select = true
						doTask.cache[ccc] = oldcache

						//这里上传
						savefirst_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, ccc, new_event, alltargetRec, reload_name, -1, oldcache.region)
					}
					return
				}
				if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {
					doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, historybox: []protocol.BoxInfo{
						{Box: TargetInfos.Box, T: *nowtime},
					}}
				}
			}
		}
	}

}

func when_report_stop(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, ccc string, when_report *protocol.WhenReport_t) {
	if TargetInfos.Id == -1 {
		// when_report_stop_notrack(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec)
	} else {
		when_report_stop_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec, ccc, when_report)
	}

}
