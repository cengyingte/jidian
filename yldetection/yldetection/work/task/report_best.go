package task

import (
	"snpack/gdo/gimage"
	"time"
	"yldetection/models"
	"yldetection/models/mmmm"
	"yldetection/user/protocol"
	"yldetection/work/gps"

	"gitee.com/wulalade/hwpack/loglog"
)

func (oldcache *Cache) savebest_remove(index_num int, w, h int, taskId string) {
	savebest_track(index_num, oldcache.box, oldcache.score, oldcache.full_name, nil, oldcache.ccc, string(mmmm.WHENREPORTTYPE_BEST), oldcache.post_id, oldcache.event, oldcache.lastgga, oldcache.gga, oldcache.rmc, oldcache.aiSceneID, oldcache.unixMilli, w, h, taskId, oldcache.direct, oldcache.region)
}

func savebest_track(index_num int, box []float64, score float32, full_name string,
	aiModelLabelPara_one *mmmm.AiModelLabelPara, ccc string, new_event string,
	post_id uint, event string, lastgga gps.GGAT, gga gps.GGAT, rmc gps.RMCT, aiSceneID uint, unixMilli int64, w, h int, taskId string, direct int, region string) {
	//根据历史上传之前区域的图
	result := models.Result{
		PostID:  post_id,
		EventId: ccc,
		Event:   event,
		BoxX1:   float64(box[0]),
		BoxY1:   float64(box[1]),
		BoxX2:   float64(box[2]),
		BoxY2:   float64(box[3]),
		Score:   float64(score),
		ImgPath: full_name,
		Direct:  direct,
	}
	if new_event != "" {
		result.Event = result.Event + "_" + new_event
	}
	//gps数据添加
	result.Speed = rmc.Speed
	result.LastLatitude = lastgga.Latitude
	result.LastLongitude = lastgga.Longitude
	result.Latitude = gga.Latitude
	result.Longitude = gga.Longitude
	result.AiSceneID = aiSceneID
	result.EventUnixMilli = unixMilli
	if aiModelLabelPara_one != nil {
		result.LocalName = aiModelLabelPara_one.Region
		result.Points = getPointReal(w, h, aiModelLabelPara_one)
	}
	if region != "" {
		result.LocalName = region
	}
	result.Width = w
	result.Height = h

	result.TaskId = taskId

	go func() {
		_, err := result.Create()
		if err != nil {
			loglog.Handler.Info("scene[%d] created err : %v", index_num, err)
		}
	}()
}

func jpge_auto_save(img gimage.Gimage, doTask *DoTask, nowtime *time.Time, full_name *string) {
	if *full_name == "" {
		*full_name = auto_name(doTask, nowtime)
	}
	img.SaveImage(*full_name)
}

func when_report_best_track(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, ccc string, when_report *protocol.WhenReport_t) {

	// ccc := strconv.Itoa(k) + "_" + strconv.Itoa(TargetInfos.ClassID) + "_" + strconv.Itoa(TargetInfos.Id)
	// ccc := k + "_" + strconv.Itoa(TargetInfos.ClassID) + "_" + strconv.Itoa(TargetInfos.Id)
	if when_report == nil {
		//这里去做处理
		if len(v.aiAreas[j].aiModelLabelPara) == 0 {
			//不携带单独区域
			if oldcache, foud_ok := doTask.cache[ccc]; foud_ok {
				//已经存在了,刷新缓存值
				if TargetInfos.Score > oldcache.score {
					//分数超过,更新最高分数
					jpge_auto_save(img, doTask, nowtime, full_name)
					oldcache.t = *nowtime
					oldcache.box = TargetInfos.Box
					oldcache.score = TargetInfos.Score
					oldcache.full_name = *full_name
					oldcache.lastgga = gps.GetGGALast()
					oldcache.gga = gps.GetGGA()
					oldcache.rmc = gps.GetRMC()
					oldcache.unixMilli = nowtime.UnixMilli()
					doTask.cache[ccc] = oldcache
				} else {
					//分数太低,只刷新时间
					oldcache.t = *nowtime
					doTask.cache[ccc] = oldcache
				}
				return
			}
			if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {
				jpge_auto_save(img, doTask, nowtime, full_name)
				doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime,
					box: TargetInfos.Box, score: TargetInfos.Score, full_name: *full_name, whenReport: mmmm.WHENREPORTTYPE_BEST,
					post_id: v.aiAreas[j].aiModelTypeMapOneToOne.PostId, event: v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value,
					lastgga: gps.GetGGALast(), gga: gps.GetGGA(), rmc: gps.GetRMC(),
					// aiSceneID: v.aiModelLabel.AiSceneID, ccc: ccc, unixMilli: nowtime.UnixMilli(),
					aiSceneID: doTask.index_num, ccc: ccc, unixMilli: nowtime.UnixMilli(),
				}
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
					//保存第一张最好
					jpge_auto_save(img, doTask, nowtime, full_name)
					doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime,
						box: TargetInfos.Box, score: TargetInfos.Score, region: region, full_name: *full_name, whenReport: mmmm.WHENREPORTTYPE_BEST,
						post_id: v.aiAreas[j].aiModelTypeMapOneToOne.PostId, event: v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value,
						lastgga: gps.GetGGALast(), gga: gps.GetGGA(), rmc: gps.GetRMC(),
						// aiSceneID: v.aiModelLabel.AiSceneID, ccc: ccc, unixMilli: nowtime.UnixMilli(),
						aiSceneID: doTask.index_num, ccc: ccc, unixMilli: nowtime.UnixMilli(),
					}
					return
				}
				if oldcache.region != region {
					if float64(TargetInfos.Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score {
						//如果分数小于当前,只刷新出现时间
						oldcache.t = *nowtime
						doTask.cache[ccc] = oldcache
						return
					}
					//先上传旧数据的最好的那张图
					oldcache.savebest_remove(int(doTask.index_num), img.GetWidth(), img.GetHeight(), doTask.taskId)

					//在进行当前区域的转存
					jpge_auto_save(img, doTask, nowtime, full_name)
					oldcache.t = *nowtime
					oldcache.box = TargetInfos.Box
					oldcache.score = TargetInfos.Score
					oldcache.region = region
					oldcache.full_name = *full_name
					oldcache.lastgga = gps.GetGGALast()
					oldcache.gga = gps.GetGGA()
					oldcache.rmc = gps.GetRMC()
					oldcache.unixMilli = nowtime.UnixMilli()
					doTask.cache[ccc] = oldcache
					return
				}
				if (TargetInfos.Score) < (oldcache.score) {
					//如果分数小于当前,只刷新出现时间
					oldcache.t = *nowtime
					doTask.cache[ccc] = oldcache
					return
				}
				//保存同一个区域的时候最好的一张图
				jpge_auto_save(img, doTask, nowtime, full_name)
				oldcache.t = *nowtime
				oldcache.box = TargetInfos.Box
				oldcache.score = TargetInfos.Score
				oldcache.region = region
				oldcache.full_name = *full_name
				oldcache.lastgga = gps.GetGGALast()
				oldcache.gga = gps.GetGGA()
				oldcache.rmc = gps.GetRMC()
				oldcache.unixMilli = nowtime.UnixMilli()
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
				if TargetInfos.Score > oldcache.score {
					//分数超过,更新最高分数
					jpge_auto_save(img, doTask, nowtime, full_name)
					oldcache.t = *nowtime
					oldcache.box = TargetInfos.Box
					oldcache.score = TargetInfos.Score
					oldcache.full_name = *full_name
					oldcache.lastgga = gps.GetGGALast()
					oldcache.gga = gps.GetGGA()
					oldcache.rmc = gps.GetRMC()
					oldcache.unixMilli = nowtime.UnixMilli()
					doTask.cache[ccc] = oldcache
				} else {
					//分数太低,只刷新时间
					oldcache.t = *nowtime
					doTask.cache[ccc] = oldcache
				}
				return
			}
			if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {
				jpge_auto_save(img, doTask, nowtime, full_name)
				doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime,
					box: TargetInfos.Box, score: TargetInfos.Score, full_name: *full_name, whenReport: mmmm.WHENREPORTTYPE_BEST,
					post_id: v.aiAreas[j].aiModelTypeMapOneToOne.PostId, event: v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value,
					lastgga: gps.GetGGALast(), gga: gps.GetGGA(), rmc: gps.GetRMC(),
					// aiSceneID: v.aiModelLabel.AiSceneID, ccc: ccc, unixMilli: nowtime.UnixMilli(),
					aiSceneID: doTask.index_num, ccc: ccc, unixMilli: nowtime.UnixMilli(),
				}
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
					jpge_auto_save(img, doTask, nowtime, full_name)
					doTask.cache[ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime,
						box: TargetInfos.Box, score: TargetInfos.Score, region: region, full_name: *full_name, whenReport: mmmm.WHENREPORTTYPE_BEST,
						post_id: v.aiAreas[j].aiModelTypeMapOneToOne.PostId, event: v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value,
						lastgga: gps.GetGGALast(), gga: gps.GetGGA(), rmc: gps.GetRMC(),
						// aiSceneID: v.aiModelLabel.AiSceneID, ccc: ccc, unixMilli: nowtime.UnixMilli(),
						aiSceneID: doTask.index_num, ccc: ccc, unixMilli: nowtime.UnixMilli(),
					}
					return
				}
				jpge_auto_save(img, doTask, nowtime, full_name)
				oldcache.t = *nowtime
				oldcache.box = TargetInfos.Box
				oldcache.score = TargetInfos.Score
				oldcache.region = region
				oldcache.full_name = *full_name
				oldcache.lastgga = gps.GetGGALast()
				oldcache.gga = gps.GetGGA()
				oldcache.rmc = gps.GetRMC()
				oldcache.unixMilli = nowtime.UnixMilli()
				doTask.cache[ccc] = oldcache
				return
			}
		}
	}
}

func when_report_best(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, ccc string, when_report *protocol.WhenReport_t) {
	if TargetInfos.Id == -1 {
		when_report_first_notrack(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec, when_report)
	} else {
		when_report_best_track(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec, ccc, when_report)
	}
}
