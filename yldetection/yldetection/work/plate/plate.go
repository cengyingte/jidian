package plate

import (
	"encoding/json"
	"fmt"
	"snpack/gdo/gall/gmubiaojiance"
	"snpack/gdo/gimage"
	"sync"
	"time"
	"yldetection/models/flow"
	"yldetection/user/protocol"
	"yldetection/work/cache"
)

const plate_code = "clpr"
const plate_int = 65535

var mu sync.Mutex
var plate_handler *gmubiaojiance.Handler

func GetPlat(img gimage.Gimage, TargetInfos *protocol.TargetInfo, task_id uint) {
	mu.Lock()
	defer mu.Unlock()

	if plate_handler == nil {
		aiModel, err := flow.GetAutoFoundAiModel(0, plate_code)
		if err != nil {
			return
		}
		newModel := gmubiaojiance.OneHandler(plate_code, aiModel.AiModelType.Path, plate_int, 0, 0)
		if newModel == nil {
			return
		}
		plate_handler = newModel
	}
	index := fmt.Sprintf("%s_%d_%d", plate_code, task_id, img.GetTime().UnixMilli())
	//先从缓存读取推理数据
	found_value, found_ok := cache.Get(index)
	if found_ok {
		cache_value, cache_ok := found_value.(protocol.TargetRec)
		if cache_ok {
			find, ok := protocol.FindAttr(TargetInfos, &cache_value)
			if !ok {
				return
			}
			TargetInfos.PlateNO = find.PlateNO
			TargetInfos.PlateColor = find.PlateColor
			return
		}
	}

	//第一次进行推理
	object := plate_handler.DetectionWithBig(img, img.IsBig())
	u := protocol.TargetRec{}
	err := json.Unmarshal([]byte(object), &u)
	if err != nil {
		return
	}

	//保存缓存
	cache.Set(index, u, int(time.Minute*30))

	//数据查找
	find, ok := protocol.FindAttr(TargetInfos, &u)
	if !ok {
		return
	}
	if !plateNoLenIsOk(find.PlateNO, find.PlateColor) {
		return
	}
	TargetInfos.PlateNO = find.PlateNO
	TargetInfos.PlateColor = find.PlateColor
}

// 判断车牌长度是否异常
func plateNoLenIsOk(plateNo string, color string) bool {

	if color == "蓝" || color == "blue" {
		if len(plateNo) < 9 {
			return false
		}
	} else if color == "绿" || color == "green" {
		if len(plateNo) < 10 {
			return false
		}
	} else if color == "黄" || color == "yellow" {
		if len(plateNo) < 9 {
			return false
		}
	} else if color == "白" || color == "white" {
		if len(plateNo) < 7 {
			return false
		}
	} else if color == "黑" || color == "black" {
		if len(plateNo) < 9 {
			return false
		}
	}

	return true
}

func ISOK_CCC(ccc string, t *time.Time, interval time.Duration) bool {

	//先从缓存读取推理数据
	found_value, found_ok := cache.Get(ccc)
	if found_ok {
		cache_value, cache_ok := found_value.(time.Time)
		if cache_ok {
			if cache_value.Add(interval).Before(*t) {
				//出现的时候必须要有个延迟
				return true
			}
		}
	} else {
		cache.Set(ccc, *t, int(time.Minute))
	}

	return false
}
