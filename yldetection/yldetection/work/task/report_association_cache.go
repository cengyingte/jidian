package task

import (
	"fmt"
	"snpack/gdo/gimage"
	"strconv"
	"time"
	"yldetection/user/protocol"
)

func when_report_association_cache(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k string, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, ccc string) {
	if TargetInfos.Id < 0 {
		return
	}
	if doTask.associationGroups == nil || len(doTask.associationGroups) == 0 {
		return
	}
	//检测主键是否存在,判断子键是否与当前目标类型一致，主键不存在则退出
	checkMainKey := true
	checkSubKey := false
	for _, group := range doTask.associationGroups {
		if group.Items == nil || group.MainKey == "" {
			checkMainKey = false
			continue
		} else {
			checkMainKey = true
		}
		if group.MainKey == strconv.Itoa(TargetInfos.ClassID) {
			break
		}
		for _, item := range group.Items {
			if item.Key == TargetInfos.ClassID {
				checkSubKey = true
				break
			}
		}
		if checkSubKey {
			break
		}
		//ClassID与主键和子键都不一样
		checkMainKey = false
		checkSubKey = false
	}
	if !checkMainKey && !checkSubKey {
		return
	}

	fmt.Printf("TargetInfos id: [%v],classid: [%v],box: [%v]\n", TargetInfos.Id, TargetInfos.ClassID, TargetInfos.Box)
	if doTask.cache_2[TargetInfos.ClassID] == nil {
		doTask.cache_2[TargetInfos.ClassID] = make(map[string]Cache)
	}
	// ccc := strconv.Itoa(k) + "_" + strconv.Itoa(TargetInfos.ClassID) + "_" + strconv.Itoa(TargetInfos.Id)
	// ccc := k + "_" + strconv.Itoa(TargetInfos.ClassID) + "_" + strconv.Itoa(TargetInfos.Id)
	//这里去做处理
	if len(v.aiAreas[j].aiModelLabelPara) == 0 {
		fmt.Printf("不携带单独区域\n")
		//不携带单独区域
		if oldcache, foud_ok := doTask.cache_2[TargetInfos.ClassID][ccc]; foud_ok {
			if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {
				oldcache.t = *nowtime
				oldcache.box = TargetInfos.Box
				oldcache.score = TargetInfos.Score
				doTask.cache_2[TargetInfos.ClassID][ccc] = oldcache
			} else {
				oldcache.t = *nowtime
				doTask.cache_2[TargetInfos.ClassID][ccc] = oldcache
			}
			return
		}
		if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {
			doTask.cache_2[TargetInfos.ClassID][ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, score: TargetInfos.Score, post_id: v.aiAreas[j].aiModelTypeMapOneToOne.PostId}
		}
	} else {
		//有独立区域
		//查找所属区域位置
		ret := FoundArea(TargetInfos, v.aiAreas[j], img.GetWidth(), img.GetHeight())
		oldcache, foud_ok := doTask.cache_2[TargetInfos.ClassID][ccc]
		if ret == -1 {
			//没有找到符合的区域
			if foud_ok {
				//已经存在了,刷新缓存值
				oldcache.t = *nowtime
				doTask.cache_2[TargetInfos.ClassID][ccc] = oldcache
				return
			}
		} else {
			region := v.aiAreas[j].aiModelLabelPara[ret].Region
			if !foud_ok {
				if float64(TargetInfos.Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score {
					return
				}
				doTask.cache_2[TargetInfos.ClassID][ccc] = Cache{key: ccc, t: *nowtime, first: *nowtime, box: TargetInfos.Box, region: region, score: TargetInfos.Score, post_id: v.aiAreas[j].aiModelTypeMapOneToOne.PostId}
				return
			}
			if oldcache.region != region {
				if float64(TargetInfos.Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score {
					//已经存在了,小于阈值,只刷新缓存值时间
					oldcache.t = *nowtime
					doTask.cache_2[TargetInfos.ClassID][ccc] = oldcache
					return
				}
			}
			if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {
				oldcache.t = *nowtime
				oldcache.box = TargetInfos.Box
				oldcache.score = TargetInfos.Score
				doTask.cache_2[TargetInfos.ClassID][ccc] = oldcache
			} else {
				oldcache.t = *nowtime
				doTask.cache_2[TargetInfos.ClassID][ccc] = oldcache
			}
			return
		}
	}
}
