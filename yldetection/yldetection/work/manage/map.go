package manage

import (
	"yldetection/models"
)

// 获取
func Get(user_id uint) (MangeT, bool) {
	var mangeT MangeT
	if value, ok := handler.MangeTs.Load(user_id); ok {
		if mangeT, ok = value.(MangeT); ok {
			return mangeT, true
		}
	} else {
		//缓存里面没有去数据库获取
		mangeT, ok = GetMangeFromDb(user_id)
		//mangeT.L = list.New()
		handler.MangeTs.Store(user_id, mangeT)
		return mangeT, ok
	}

	return mangeT, false
}

// 设置
func Set(user_id uint, mangeT MangeT) {
	handler.MangeTs.Store(user_id, mangeT)
}

// 删除
func Delete(user_id uint) {
	handler.MangeTs.Delete(user_id)
}

// 当前状态保存的删除
func StatusSaveDelete(user_id uint) {
	var back, mangeT MangeT
	var ok bool
	back, ok = Get(user_id)
	if ok {
		//只修改camera相关
		mangeT, _ = GetMangeFromDb(user_id)
		mangeT.Camera.Status = back.Camera.Status
		back.Camera = mangeT.Camera
		back.Quad = mangeT.Quad
		Set(user_id, back)
	}
}

func GetAllMange() []MangeT {
	mangeTs := make([]MangeT, 0)
	/*
		handler.MangeTs.Range(func(key, value interface{}) bool {
			if mangeT, ok := value.(MangeT); ok {
				mangeTs = append(mangeTs, mangeT)
			}
			return true
		})
	*/
	for i := 0; i < models.MaxCamera; i++ {
		mangeT, ok := Get(uint(i + 1))
		if ok {
			mangeTs = append(mangeTs, mangeT)
		}
	}
	return mangeTs
}
