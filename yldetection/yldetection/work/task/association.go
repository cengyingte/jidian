package task

import (
	"encoding/json"
	"fmt"
	"math"
	"snpack/gdo/gimage"
	"strconv"
	"strings"
	"time"
	"yldetection/models"
	"yldetection/models/mmmm"
	"yldetection/user/protocol"
	"yldetection/work/gps"

	"gitee.com/wulalade/hwpack/loglog"
)

type AssociationCompleteConfig struct {
	AssociationGroups []AssociationGroup `json:"associationGroups"`
	GlobalConfig      struct {
		AssociationClearCacheTime   int `json:"associationClearCacheTime"`
		AssociationImgCacheInterval int `json:"associationImgCacheInterval"`
		AssociationImgCacheNum      int `json:"associationImgCacheNum"`
	} `json:"globalConfig"`
}

// 关联任务中的检测项
type AssociationItem struct {
	Key         int    `json:"key"`         // 检测项的Key
	Name        string `json:"name"`        // 检测项名称
	Role        string `json:"role"`        // 角色: primary(主要项) 或 secondary(次要项)
	Priority    int    `json:"priority"`    // 优先级(暂无用处)
	SuccessWord string `json:"successWord"` // 成功修饰词
	FailureWord string `json:"failureWord"` // 失败修饰词
}

// 关联组
type AssociationGroup struct {
	Id                          int64             `json:"id"`                     // 唯一ID
	Name                        string            `json:"name"`                   // 关联组名称
	ReportType                  string            `json:"reportType"`             // 上报算法类型
	MainKey                     string            `json:"mainKey,omitempty"`      // 主键
	MainKeyIndex                int               `json:"mainKeyIndex,omitempty"` // 主键索引
	MainItem                    AssociationItem   `json:"mainItem,omitempty"`
	IsMatchItems                []string          `json:"isMatchItems,omitempty"`                // 匹配项
	Items                       []AssociationItem `json:"items"`                                 // 检测项列表
	MainCacheDetectIntervalTime int64             `json:"mainCacheDetectIntervalTime,omitempty"` // 主键缓存检测间隔时间(毫秒)
	SubCacheClearIntervalTime   int64             `json:"subCacheClearIntervalTime,omitempty"`   // 子键缓存清除间隔时间(毫秒)
	MainSubMaxDetectTimeDiff    int64             `json:"mainSubMaxDetectTimeDiff,omitempty"`    // 主子键最大检测时间差(毫秒)
	MainCacheDetectMaxNum       int64             `json:"mainCacheDetectMaxNum,omitempty"`       // 主键缓存检测最大次数
	ReportSuccess               bool              `json:"reportSuccess,omitempty"`               // 关联成功上报
	ReportFailure               bool              `json:"reportFailure,omitempty"`               // 关联失败上报
	MergeReport                 bool              `json:"mergeReport,omitempty"`                 // 合并上报
}

// 关联服务配置
type AssociationConfig struct {
	Group                       AssociationGroup `json:"group"`
	AssociationClearCacheTime   int              `json:"associationClearCacheTime"`   // 关联服务清除检测项缓存时间(秒)
	AssociationImgCacheInterval int              `json:"associationImgCacheInterval"` // 关联服务图片缓存间隔(毫秒)
	AssociationImgCacheNum      int              `json:"associationImgCacheNum"`      // 关联服务图片缓存数量
}

// 清除所有关联缓存
func Clear_association_cache(doTask *DoTask) {
	if doTask.cache_2 == nil || len(doTask.cache_2) <= 0 {
		return
	}
	for k, cache := range doTask.cache_2 {
		if cache == nil {
			continue
		}
		delete(doTask.cache_2, k)
	}
}

// 处理关联事件函数
func association_handler(id string, image gimage.Gimage, doTask *DoTask, k string, v *AiTask) bool {
	// 添加错误恢复，确保资源被释放
	/* 	defer func() {
		if r := recover(); r != nil {
			loglog.Handler.Error("association_handler panic: %v", r)
			// 可以在这里添加资源清理逻辑
		}
	}() */

	if doTask.cache_2 == nil || len(doTask.cache_2) <= 0 {
		//fmt.Printf("association_handler 关联缓存不存在\n")
		return false
	}
	// 如果没有关联组，直接返回
	if len(doTask.associationGroups) <= 0 || doTask.associationGroups == nil {
		//fmt.Printf("association_handler 关联组不存在\n")
		Clear_association_cache(doTask)
		return false
	}
	//fmt.Printf("association_handler v.aiAreas len=%v\n", len(v.aiAreas))

	// 遍历所有关联组
	for _, group := range doTask.associationGroups {
		mainKey, err := strconv.Atoi(group.MainKey)
		if err != nil {
			continue
		}
		if _, ok := doTask.cache_2[mainKey]; !ok {
			continue
		}
		for idx, item := range group.Items {
			for j := 0; j < len(v.aiAreas); j++ {
				if item.Key == v.aiAreas[j].aiModelTypeMapOneToOne.Key {
					AssociationReportType(image, doTask, group, group.Items[group.MainKeyIndex], group.Items[idx], v)
				}
			}
		}
	}
	// 图像缓存管理
	currentTime := image.GetTime()
	// 每隔associationImgCacheInterval毫秒缓存一张图片
	if doTask.associationlastCacheSave.Add(time.Millisecond * time.Duration(doTask.associationImgCacheInterval)).Before(currentTime) {
		// 添加新图片前，确保不会超出缓存上限
		if len(doTask.associationImgCache) >= doTask.associationImgCacheNum {
			// 释放最旧图片资源
			if doTask.associationImgCache[0].img != nil {
				doTask.associationImgCache[0].img.Close()
				doTask.associationImgCache[0].img = nil
			}
			// 删除最旧的图片
			doTask.associationImgCache = doTask.associationImgCache[1:]
		}
		fmt.Printf("association_handler 图片缓存大小: %v\n", len(doTask.associationImgCache))
		// 添加新图片到缓存
		ptr := image.GetPtr()
		if ptr != nil {
			clonedImg := image.Clone()
			if clonedImg != nil {
				doTask.associationImgCache = append(doTask.associationImgCache, imgCache{
					img:  clonedImg.(gimage.Gimage),
					time: currentTime,
				})
				doTask.associationlastCacheSave = currentTime
			}
		}

	}

	// 清除过期缓存
	if doTask.lastClean_cache_2.Add(time.Second * time.Duration(doTask.associationClearCacheTime)).Before(currentTime) {
		// 遍历所有缓存条目并删除过期的
		for classid, _ := range doTask.cache_2 {
			// 删除不必要的数据
			fmt.Printf("id = %v,cache len %v\n", classid, len(doTask.cache_2[classid]))
			for ccc, cache := range doTask.cache_2[classid] {
				if cache.first.Add(time.Second * time.Duration(doTask.associationClearCacheTime)).Before(currentTime) {
					delete(doTask.cache_2[classid], ccc)
				}
			}
		}
		doTask.lastClean_cache_2 = currentTime
	}

	return false
}

// 处理关联事件的回调函数
func call_association_handler(id string, img gimage.Gimage, para interface{}) bool {
	if para == nil {
		return false
	}
	doTask, ok := para.(*DoTask)
	if !ok {
		return false
	}
	//这里做处理
	value := img.GetValue()
	if value == nil {
		fmt.Printf("call_association_handler camera[%d] : img.GetValue is nil\n", doTask.index_num)
		return false
	}
	imgtime := img.GetTime()
	var full_name string
	for k, v := range doTask.aiTasks {
		// order := v.aiModelLabel.Order
		// object, ok := value[strconv.Itoa(order)]

		association_handler(id, img, doTask, strconv.Itoa(k), &v)

		object, ok := value[strconv.Itoa(k)]
		if !ok {
			fmt.Printf("call_association_handler camera[%d] : value[strconv.Itoa(%d)] is not ok \n", doTask.index_num, k)
			continue
		}
		// fmt.Printf("value[%s] : %s\n", v.aiModel.Name, object.Object)
		u := protocol.TargetRec{}
		err := json.Unmarshal([]byte(object.Object), &u)
		if err == nil {
			//识别的数据内容
			for i := 0; i < u.Num; i++ {
				for j := 0; j < len(v.aiAreas); j++ {
					if u.TargetInfos[i].ClassID != v.aiAreas[j].aiModelTypeMapOneToOne.Key {
						continue
					}
					if v.aiAreas[j].aiModelTypeMapOneToOne.Disable {
						continue
					}
					ccc := strconv.Itoa(k) + "_" + strconv.Itoa(u.TargetInfos[i].ClassID) + "_" + strconv.Itoa(u.TargetInfos[i].Id) + "_" + string(v.aiAreas[j].aiModelTypeMapOneToOne.WhenReport)

					when_report_association_cache(img, doTask, &u.TargetInfos[i], strconv.Itoa(k), &v, j, &imgtime, &full_name, &u, ccc)
				}
			}
		}
	}
	return false
}

func AssociationReportType(image gimage.Gimage, doTask *DoTask, group AssociationGroup, main, sub AssociationItem, v *AiTask) {
	mainKey := main.Key
	subKey := sub.Key
	if mainKey == subKey || doTask.cache_2[mainKey] == nil || len(doTask.cache_2[mainKey]) <= 0 {
		return
	}
	mainCache := doTask.cache_2[mainKey]
	//fmt.Printf("Association analysis mainKey: [%v], subKey: [%v]\n", mainKey, subKey)
	// 设置参数
	mainKeyWaitMillis := group.MainCacheDetectIntervalTime // 主键等待时间，单位：毫秒
	maxTimeDiffMillis := group.MainSubMaxDetectTimeDiff    // 主键和子键之间允许的最大时间差，单位：毫秒
	subKeyMaxAgeMillis := group.SubCacheClearIntervalTime  // 子键最大生存时间，单位：毫秒

	// 当前时间
	currentTime := image.GetTime()
	itemMatchFound := false
	for _, mainItem := range mainCache {
		// 检查主键目标框是否有效
		if len(mainItem.box) < 4 {
			continue
		}
		// 计算主键缓存已存在的时间（毫秒）
		mainItemAgeMillis := currentTime.Sub(mainItem.first).Milliseconds()

		//小于缓存等待时间、已经匹配过、识别次数超过5次则跳过
		if mainItemAgeMillis <= mainKeyWaitMillis || mainItem.second_select || mainItem.det_add >= int(group.MainCacheDetectMaxNum) {
			continue // 主键未超过等待时间，跳过不处理
		}
		fmt.Printf("Association analysis 1 start :main_ccc[%v] mainKey[%v] totalnum[%v] det_add[%v]\n", mainItem.key, mainKey, len(doTask.cache_2[mainKey]), mainItem.det_add)

		// 初始化matchNames，如果为nil
		if mainItem.matchNames == nil {
			mainItem.matchNames = make([]string, 0)
		}

		// 检查子键是否已经被匹配过
		alreadyMatched := false
		for _, matched := range mainItem.matchNames {
			if matched == sub.Name {
				alreadyMatched = true
				break
			}
		}

		subKeysToDelete := make([]string, 0) // 每个主键处理前重置删除列表
		if !alreadyMatched && doTask.cache_2[subKey] != nil && len(doTask.cache_2[subKey]) > 0 {
			subCache := doTask.cache_2[subKey]
			// 遍历子键的所有目标
			for _, subItem := range subCache {
				// 检查子键目标框是否有效
				if len(subItem.box) < 4 {
					continue
				}

				fmt.Printf("Association analysis 2 start : sub_ccc[%v] subKey[%v] totalnum[%v]\n", subItem.key, subKey, len(doTask.cache_2[subKey]))
				// 检查子键时间是否在主键时间的允许范围内（毫秒单位）
				timeDiffMillis := subItem.first.Sub(mainItem.first).Milliseconds()
				if timeDiffMillis < -maxTimeDiffMillis || timeDiffMillis > maxTimeDiffMillis || subItem.second_select {
					continue // 子键时间不在主键时间的允许前后区间范围内，跳过不处理
				}
				_, mainH := GetBoxWidthAndHeight(mainItem.box)
				// 定义位置区域边界
				var topBoundary, bottomBoundary float64
				// 根据位置类型设置不同的位置约束
				switch group.ReportType {
				case mmmm.ASSOCIATION_REPORT_TYPE_HEAD: // 安全帽位置约束
					// 头部区域：上边界到上1/4
					topBoundary = mainItem.box[1]
					bottomBoundary = mainItem.box[1] + mainH/4
				case mmmm.ASSOCIATION_REPORT_TYPE_BODY: // 反光衣位置约束
					// 躯干区域：上1/3到下1/3
					topBoundary = mainItem.box[1] + mainH/3
					bottomBoundary = mainItem.box[1] + mainH*2/3
				case mmmm.ASSOCIATION_REPORT_TYPE_FOOT: // 安全鞋位置约束
					// 下部区域：下1/4到下边界
					topBoundary = mainItem.box[1] + mainH*3/4
					bottomBoundary = mainItem.box[3]
				case mmmm.ASSOCIATION_REPORT_TYPE_MIDDLE_UP: // 中上
					//中上区域：上边界到下2/3
					topBoundary = mainItem.box[1]
					bottomBoundary = mainItem.box[1] + mainH*2/3
				case mmmm.ASSOCIATION_REPORT_TYPE_MIDDLE_DOWN: //  中下
					//中下区域：上1/3边界到下边界
					topBoundary = mainItem.box[1] + mainH/3
					bottomBoundary = mainItem.box[3]
				case mmmm.ASSOCIATION_REPORT_TYPE_ANY: // 任意位置
					topBoundary = mainItem.box[1]
					bottomBoundary = mainItem.box[3]
				default: // 默认为任意位置
					topBoundary = mainItem.box[1]
					bottomBoundary = mainItem.box[3]
				}
				// 计算子键目标框的中心点
				subCenterX := (subItem.box[0] + subItem.box[2]) / 2
				subCenterY := (subItem.box[1] + subItem.box[3]) / 2
				// 计算X轴偏移量
				if IsPointInBox(subCenterX, subCenterY, mainItem.box) &&
					subCenterY >= topBoundary &&
					subCenterY <= bottomBoundary {
					// 找到匹配
					fmt.Printf("\n\n\nAssociation analysis successful : main_ccc: [%v],sub_ccc: [%v]\n\n\n", mainItem.key, subItem.key)

					// 在主键的matchNames中记录这个子键类型
					mainItem.matchNames = append(mainItem.matchNames, sub.Name)
					// 更新主键缓存
					doTask.cache_2[mainKey][mainItem.key] = mainItem
					// 标记子键已被匹配
					subItem.second_select = true
					doTask.cache_2[subKey][subItem.key] = subItem

					itemMatchFound = true
					subKeysToDelete = append(subKeysToDelete, subItem.key)
					if group.ReportSuccess && !group.MergeReport {
						prepareAndSaveOneImage(image, doTask, mainItem, mainKey, group, main, sub, v, currentTime, false)
					}
					break
				}
			}

			// 遍历完成后删除所有匹配的子键
			for _, key := range subKeysToDelete {
				delete(doTask.cache_2[subKey], key)
			}
		}

		// 检查是否已经匹配了所有子键类型
		allSubKeysMatched := true
		for _, item := range group.Items {
			if item.Key == main.Key || item.Role != "secondary" {
				continue // 跳过主键和非次要项
			}
			found := false
			for _, matched := range mainItem.matchNames {
				if matched == item.Name {
					found = true
					break
				}
			}
			if !found {
				allSubKeysMatched = false
				break
			}
		}
		// 如果匹配了所有子键类型，标记主键为完全匹配
		if allSubKeysMatched && len(mainItem.matchNames) > 0 {
			mainItem.second_select = true
			doTask.cache_2[mainKey][mainItem.key] = mainItem
			fmt.Printf("\n\n\nAssociation analysis ALL MATCHED : main_ccc: [%v], matched subKeys: %v\n\n\n", mainItem.key, mainItem.matchNames)
			//调用保存图片的方法
			if group.ReportSuccess && group.MergeReport {
				prepareAndSaveImage(image, doTask, mainItem, mainKey, group, main, v, currentTime, false, group.ReportSuccess)
			}
		} else if !itemMatchFound {
			// 如果此主键没有找到匹配的子键，并且识别次数超过5次则上传()
			mainItem.det_add = mainItem.det_add + 1
			mainItem.first = mainItem.t
			doTask.cache_2[mainKey][mainItem.key] = mainItem
			if mainItem.det_add == 5 {
				//调用保存图片的方法
				if group.ReportFailure {
					prepareAndSaveImage(image, doTask, mainItem, mainKey, group, main, v, currentTime, true, !group.ReportFailure)
				}
			}
		}
	}

	//删除过期的子键
	if doTask.cache_2[subKey] != nil && len(doTask.cache_2[subKey]) > 0 {
		for _, subItem := range doTask.cache_2[subKey] {
			subItemAgeMillis := currentTime.Sub(subItem.first).Milliseconds()
			if subItemAgeMillis > subKeyMaxAgeMillis {
				delete(doTask.cache_2[subKey], subItem.key)
			}
		}
	}
}

func save_association_img(img gimage.Gimage, doTask *DoTask, group AssociationGroup, main Cache, sub AssociationItem, eventName string, post_id int, v *AiTask, nowtime *time.Time, aiModelLabelPara_one *mmmm.AiModelLabelPara, ccc string, new_event string) {
	// 创建TargetInfo
	var alltargetRec *protocol.TargetRec
	var TargetInfo *protocol.TargetInfo
	if !group.MergeReport {
		TargetInfo = &protocol.TargetInfo{
			ClassID: sub.Key,
			Box:     main.box,
			Score:   main.score,
		}
		TargetInfos := make([]protocol.TargetInfo, 0)
		TargetInfos = append(TargetInfos, *TargetInfo)
		alltargetRec = &protocol.TargetRec{
			Num:         len(TargetInfos),
			TargetInfos: TargetInfos,
		}
	} else {
		TargetInfos := make([]protocol.TargetInfo, 0)
		for _, item := range group.Items {
			if item.Key == group.MainItem.Key || item.Role != "secondary" {
				continue
			}
			if strings.Contains(eventName, item.SuccessWord+item.Name) && group.ReportSuccess {
				TargetInfo = &protocol.TargetInfo{
					ClassID: item.Key,
					Box:     main.box,
					Score:   main.score,
				}
				TargetInfos = append(TargetInfos, *TargetInfo)
			}
			if strings.Contains(eventName, item.FailureWord+item.Name) && group.ReportFailure {
				TargetInfo = &protocol.TargetInfo{
					ClassID: item.Key,
					Box:     main.box,
					Score:   main.score,
				}
				TargetInfos = append(TargetInfos, *TargetInfo)
			}
		}
		alltargetRec = &protocol.TargetRec{
			Num:         len(TargetInfos),
			TargetInfos: TargetInfos,
		}
	}

	//上传流程,保存图片并插入数据库
	full_name := auto_name(doTask, nowtime)

	img.SaveImage(full_name)

	result := models.Result{
		PostID:  uint(post_id), //mainitem.postid
		EventId: ccc,
		//Event:   v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value,
		Event:   v.aiModel.Code + "_" + eventName, //
		BoxX1:   float64(TargetInfo.Box[0]),
		BoxY1:   float64(TargetInfo.Box[1]),
		BoxX2:   float64(TargetInfo.Box[2]),
		BoxY2:   float64(TargetInfo.Box[3]),
		Score:   float64(TargetInfo.Score),
		ImgPath: full_name,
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

// 判断坐标点是否在目标框内
func IsPointInBox(x, y float64, box []float64) bool {
	// 检查box是否有效（至少4个值：左上x, 左上y, 右下x, 右下y）
	if len(box) < 4 {
		return false
	}

	// 获取目标框的左上和右下坐标
	left := box[0]
	top := box[1]
	right := box[2]
	bottom := box[3]

	// 判断点是否在框内（包括边界）
	return x >= left && x <= right && y >= top && y <= bottom
}

// 判断坐标点是否在目标框内（带容差）
func IsPointInBoxWithTolerance(x, y float64, box []float64, tolerance float64) bool {
	// 检查box是否有效（至少4个值：左上x, 左上y, 右下x, 右下y）
	if len(box) < 4 {
		return false
	}

	// 获取目标框的左上和右下坐标，加上容差
	left := box[0] - tolerance
	top := box[1] - tolerance
	right := box[2] + tolerance
	bottom := box[3] + tolerance

	// 判断点是否在扩展后的框内
	return x >= left && x <= right && y >= top && y <= bottom
}

// 查找与指定时间最接近的图像
func findBestMatchImage(imgCache []imgCache, targetTime time.Time, defaultImage gimage.Gimage, currentTime time.Time) (gimage.Gimage, *time.Time) {
	// 默认返回值
	var resultImage gimage.Gimage = defaultImage
	var resultTime *time.Time = &currentTime

	// 如果缓存为空，直接返回默认值
	if len(imgCache) <= 0 {
		return resultImage, resultTime
	}

	var bestMatchIndex int = -1
	var minTimeDiff int64 = 9223372036854775807 // 最大int64值

	// 查找缓存中与目标时间最接近的图像
	for i, cachedImg := range imgCache {
		// 计算缓存图像与目标时间的差值(纳秒)
		timeDiff := cachedImg.time.Sub(targetTime).Nanoseconds()
		if timeDiff < 0 {
			timeDiff = -timeDiff // 取绝对值
		}

		if timeDiff < minTimeDiff {
			minTimeDiff = timeDiff
			bestMatchIndex = i
		}
	}

	// 如果找到了合适的图像，使用它
	if bestMatchIndex >= 0 {
		resultImage = imgCache[bestMatchIndex].img
		resultTime = &imgCache[bestMatchIndex].time
		fmt.Printf("imagecachelen[%v] Found closest image to target time at index: %d, timeDiff: %dms\n",
			len(imgCache), bestMatchIndex, minTimeDiff/1000000)
	}

	return resultImage, resultTime
}

// 生成事件名称，组合主项名称与匹配/未匹配的子项名称
func generateEventName(group AssociationGroup, mainKey int, matchedNames []string, mainName string) string {
	// 创建一个映射来跟踪已处理的子项
	processedItems := make(map[string]bool)
	matchedSubKeys := ""
	unmatchedSubKeys := ""

	// 安全检查
	if matchedNames == nil {
		matchedNames = []string{}
	}

	// 创建匹配名称的查找表，便于快速检查
	matchedMap := make(map[string]bool)
	for _, name := range matchedNames {
		matchedMap[name] = true
	}

	// 处理所有非主键项
	for _, item := range group.Items {
		// 跳过主键和已处理的项
		if item.Key == mainKey || processedItems[item.Name] {
			continue
		}

		// 标记为已处理
		processedItems[item.Name] = true

		// 检查是否匹配
		if matchedMap[item.Name] {
			matchedSubKeys += item.SuccessWord + item.Name
		} else {
			unmatchedSubKeys += item.FailureWord + item.Name
		}
	}
	/*
		// 移除最后一个多余的下划线（如果存在）
		 	if len(matchedSubKeys) > 0 {
		   		matchedSubKeys = matchedSubKeys[:len(matchedSubKeys)-1]
		   	}
		   	if len(unmatchedSubKeys) > 0 {
		   		unmatchedSubKeys = unmatchedSubKeys[:len(unmatchedSubKeys)-1]
		   	}
	*/
	// 组合最终结果
	result := mainName
	if len(matchedSubKeys) > 0 {
		result += matchedSubKeys
	}
	if len(unmatchedSubKeys) > 0 {
		result += unmatchedSubKeys
	}

	return result
}

// 根据合并上报开关生成事件名称
func generateEventNameByMergeFlag(group AssociationGroup, mainKey int, matchedNames []string, mainName string, isFailure bool) string {
	// 如果开启合并上报，使用原有的合并事件名称生成逻辑
	if group.MergeReport {
		return generateEventName(group, mainKey, matchedNames, mainName)
	}

	// 否则，生成分离的事件名称，格式为主项名称加上成功或失败的提示词
	// 查找主项
	var mainItem AssociationItem
	for _, item := range group.Items {
		if item.Key == mainKey {
			mainItem = item
			break
		}
	}

	// 根据是否失败添加对应的修饰词
	if isFailure {
		// 如果失败词为空，则使用默认值"失败"
		if mainItem.FailureWord == "" {
			return mainName + "_失败"
		}
		return mainName + "_" + mainItem.FailureWord
	} else {
		// 如果成功词为空，则使用默认值"成功"
		if mainItem.SuccessWord == "" {
			return mainName + "_成功"
		}
		return mainName + "_" + mainItem.SuccessWord
	}
}

// 为单个子项生成事件名称
func generateSingleSubItemEventName(mainName string, subItem AssociationItem, isMatched bool) string {
	if isMatched {
		// 如果成功词为空，则使用默认值"成功"
		if subItem.SuccessWord == "" {
			return mainName + "关联" + subItem.Name + "成功"
		}
		return mainName + subItem.SuccessWord + subItem.Name
	} else {
		// 如果失败词为空，则使用默认值"失败"
		if subItem.FailureWord == "" {
			return mainName + "关联" + subItem.Name + "失败"
		}
		return mainName + subItem.FailureWord + subItem.Name
	}
}

// 准备并保存关联图像，创建TargetInfo并调用save_association_img
func prepareAndSaveOneImage(image gimage.Gimage, doTask *DoTask, mainItem Cache, mainKey int, group AssociationGroup, main, sub AssociationItem, v *AiTask, currentTime time.Time, deleteMainItem bool) {
	// 创建TargetInfo
	/* 	TargetInfo := &protocol.TargetInfo{
	   		ClassID: mainKey,
	   		Box:     mainItem.box,
	   		Score:   mainItem.score,
	   	}
	   	TargetInfos := make([]protocol.TargetInfo, 0)
	   	TargetInfos = append(TargetInfos, *TargetInfo)
	   	alltargetRec := &protocol.TargetRec{
	   		Num:         len(TargetInfos),
	   		TargetInfos: TargetInfos,
	   	} */

	fmt.Printf("\n\n\nAssociation analysis preparing to save image : main_ccc: [%v]\n\n\n", mainItem.key)

	// 寻找目标实际活动结束的那一刻时间相近的图像用于保存
	saveImage, actEndTime := findBestMatchImage(doTask.associationImgCache, mainItem.first, image, currentTime)

	// 合并上报模式：生成一个包含所有子项信息的事件名称
	eventName := main.Name + sub.SuccessWord + sub.Name
	save_association_img(saveImage, doTask, group, mainItem, sub, eventName, int(mainItem.post_id), v, actEndTime, nil, mainItem.key, "")

	// 如果需要，删除主键
	if deleteMainItem {
		delete(doTask.cache_2[mainKey], mainItem.key)
	}
}

// 准备并保存关联图像，创建TargetInfo并调用save_association_img
func prepareAndSaveImage(image gimage.Gimage, doTask *DoTask, mainItem Cache, mainKey int, group AssociationGroup, main AssociationItem, v *AiTask, currentTime time.Time, deleteMainItem bool, reportType bool) {

	fmt.Printf("\n\n\nAssociation analysis preparing to save image : main_ccc: [%v]\n\n\n", mainItem.key)

	// 寻找目标实际活动结束的那一刻时间相近的图像用于保存
	saveImage, actEndTime := findBestMatchImage(doTask.associationImgCache, mainItem.first, image, currentTime)

	// 安全检查
	if mainItem.matchNames == nil {
		mainItem.matchNames = []string{}
	}

	// 根据合并上报开关决定如何生成事件名称和保存图片
	if group.MergeReport {
		// 合并上报模式：生成一个包含所有子项信息的事件名称
		eventName := generateEventName(group, mainKey, mainItem.matchNames, main.Name)
		save_association_img(saveImage, doTask, group, mainItem, group.MainItem, eventName, int(mainItem.post_id), v, actEndTime, nil, mainItem.key, "")
	} else {
		// 分离上报模式：为每个子项生成单独的事件名称并保存图片
		// 创建匹配名称的查找表，便于快速检查
		matchedMap := make(map[string]bool)
		for _, name := range mainItem.matchNames {
			matchedMap[name] = true
		}

		// 处理所有非主键项
		for _, item := range group.Items {
			// 跳过主键
			var eventName string
			if item.Key == mainKey || item.Role != "secondary" {
				continue
			}

			// 检查是否匹配
			isMatched := matchedMap[item.Name]
			if reportType {
				if isMatched {
					eventName = generateSingleSubItemEventName(main.Name, item, isMatched)
					save_association_img(saveImage, doTask, group, mainItem, item, eventName, int(mainItem.post_id), v, actEndTime, nil, mainItem.key, "")
				}
			}
			if !reportType {
				if !isMatched {
					eventName = generateSingleSubItemEventName(main.Name, item, isMatched)
					save_association_img(saveImage, doTask, group, mainItem, item, eventName, int(mainItem.post_id), v, actEndTime, nil, mainItem.key, "")
				}
			}
		}

		// 如果没有子项或者所有子项都不需要上报，则生成一个主项的事件名称
		/* 		if len(group.Items) <= 1 || (deleteMainItem && group.ReportFailure) {
			eventName := generateEventNameByMergeFlag(group, mainKey, mainItem.matchNames, main.Name, deleteMainItem)
			save_association_img(saveImage, doTask, TargetInfo, eventName, int(mainItem.post_id), v, actEndTime, nil, mainItem.key, "", alltargetRec)
		} */
	}

	// 如果需要，删除主键
	if deleteMainItem {
		delete(doTask.cache_2[mainKey], mainItem.key)
	}
}

// 判断两个目标框是否重叠
func IsBoxesOverlap(box1, box2 []float64) bool {
	// 检查box是否有效
	if len(box1) < 4 || len(box2) < 4 {
		return false
	}

	// 获取两个框的坐标
	left1, top1, right1, bottom1 := box1[0], box1[1], box1[2], box1[3]
	left2, top2, right2, bottom2 := box2[0], box2[1], box2[2], box2[3]

	// 判断是否不重叠
	if right1 < left2 || right2 < left1 || bottom1 < top2 || bottom2 < top1 {
		return false
	}

	// 如果不是上述情况，则两框重叠
	return true
}

// 计算两个目标框的重叠面积
func CalculateOverlapArea(box1, box2 []float64) float64 {
	// 检查box是否有效
	if len(box1) < 4 || len(box2) < 4 {
		return 0
	}

	// 获取两个框的坐标
	left1, top1, right1, bottom1 := box1[0], box1[1], box1[2], box1[3]
	left2, top2, right2, bottom2 := box2[0], box2[1], box2[2], box2[3]

	// 计算重叠区域的坐标
	overlapLeft := math.Max(left1, left2)
	overlapTop := math.Max(top1, top2)
	overlapRight := math.Min(right1, right2)
	overlapBottom := math.Min(bottom1, bottom2)

	// 如果不重叠，返回0
	if overlapRight < overlapLeft || overlapBottom < overlapTop {
		return 0
	}

	// 计算重叠面积
	return (overlapRight - overlapLeft) * (overlapBottom - overlapTop)
}

// 计算两个目标框的IoU (Intersection over Union)
func CalculateIoU(box1, box2 []float64) float64 {
	// 计算重叠面积
	overlapArea := CalculateOverlapArea(box1, box2)

	// 如果没有重叠，返回0
	if overlapArea == 0 {
		return 0
	}

	// 计算两个框的面积
	area1 := (box1[2] - box1[0]) * (box1[3] - box1[1])
	area2 := (box2[2] - box2[0]) * (box2[3] - box2[1])

	// 计算并集面积
	unionArea := area1 + area2 - overlapArea

	// 返回IoU
	return overlapArea / unionArea
}

// 获取目标框的宽度和高度
func GetBoxWidthAndHeight(box []float64) (width, height float64) {
	// 检查box是否有效
	if len(box) < 4 {
		return 0, 0
	}

	// 计算宽度和高度
	width = math.Abs(box[2] - box[0])
	height = math.Abs(box[3] - box[1])

	return width, height
}

// 获取目标框的中心点坐标
func GetBoxCenter(box []float64) (centerX, centerY float64) {
	// 检查box是否有效
	if len(box) < 4 {
		return 0, 0
	}

	// 计算中心点坐标
	centerX = (box[0] + box[2]) / 2
	centerY = (box[1] + box[3]) / 2

	return centerX, centerY
}

// 获取目标框的面积
func GetBoxArea(box []float64) float64 {
	// 检查box是否有效
	if len(box) < 4 {
		return 0
	}

	// 计算宽度和高度
	width := math.Abs(box[2] - box[0])
	height := math.Abs(box[3] - box[1])

	// 计算面积
	return width * height
}

// 扩展或缩小目标框
func ResizeBox(box []float64, scaleFactor float64) []float64 {
	// 检查box是否有效
	if len(box) < 4 {
		return box
	}

	// 获取中心点
	centerX, centerY := GetBoxCenter(box)

	// 计算当前宽高
	width, height := GetBoxWidthAndHeight(box)

	// 计算新的宽高
	newWidth := width * scaleFactor
	newHeight := height * scaleFactor

	// 计算新的box坐标
	newBox := make([]float64, 4)
	newBox[0] = centerX - newWidth/2  // 左
	newBox[1] = centerY - newHeight/2 // 上
	newBox[2] = centerX + newWidth/2  // 右
	newBox[3] = centerY + newHeight/2 // 下

	return newBox
}

// 计算两个目标框中心点之间的距离
func GetBoxCenterDistance(box1, box2 []float64) float64 {
	// 检查box是否有效
	if len(box1) < 4 || len(box2) < 4 {
		return -1 // 返回负值表示无效
	}

	// 获取两个框的中心点
	centerX1, centerY1 := GetBoxCenter(box1)
	centerX2, centerY2 := GetBoxCenter(box2)

	// 计算距离
	dx := centerX2 - centerX1
	dy := centerY2 - centerY1

	return math.Sqrt(dx*dx + dy*dy)
}

// 创建目标框（根据中心点和宽高）
func CreateBoxFromCenter(centerX, centerY, width, height float64) []float64 {
	box := make([]float64, 4)
	box[0] = centerX - width/2  // 左
	box[1] = centerY - height/2 // 上
	box[2] = centerX + width/2  // 右
	box[3] = centerY + height/2 // 下

	return box
}

// 创建目标框（根据左上角点和宽高）
func CreateBoxFromTopLeft(left, top, width, height float64) []float64 {
	box := make([]float64, 4)
	box[0] = left         // 左
	box[1] = top          // 上
	box[2] = left + width // 右
	box[3] = top + height // 下

	return box
}
