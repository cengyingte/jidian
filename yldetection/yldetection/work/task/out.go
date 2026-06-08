package task

import (
	"fmt"
	"os"
	"snpack/gdo/gall/gmubiaojiance"
	"time"
	"yldetection/models"
	"yldetection/models/mmmm"

	"gitee.com/wulalade/hwpack/loglog"
)

// func UpMange(user_id uint) {
// 	if handler.reload != nil && len(handler.reload) < models.MaxCamera {
// 		handler.reload <- user_id
// 	}
// }

func GetImagePath(user_id uint) string {

	path := all_path
	path2 := fmt.Sprintf("/%s/", "cache")
	if _, err := os.Stat(path + path2); os.IsNotExist(err) {
		//创建目录
		os.MkdirAll(path+path2, os.ModePerm)
	}

	return fmt.Sprintf("%s/%d.jpg", path+path2, user_id)
	// return ""
}

func UpMange(user_id uint) {

}

// func GetImagePath(user_id uint) string {
// 	return ""
// }

func Run() {
	var jInfo models.JpgeInfo
	jInfo.Read()
	all_path = jInfo.File

	if jInfo.MaxHandler != 0 {
		gmubiaojiance.SetMaxControl(jInfo.MaxHandler)
	}
	if jInfo.MaxGpu != 0 {
		gmubiaojiance.SetMaxGPU(jInfo.MaxGpu)
	}
	aiscenes, err := mmmm.GetAiSceneAll(false)
	if err != nil {
		return
	}

	for i := 0; i < len(aiscenes); i++ {
		if !aiscenes[i].IsUse {
			loglog.Handler.Info("aiscenes[%s] is disable", aiscenes[i].Code)
			continue
		}
		// aiModelLabel, err := mmmm.GetAiModelLabelByAiSceneID2Order(aiscenes[i].ID, 1)
		// if err != nil {
		// 	continue
		// }
		// aiModelID, err := mmmm.GetAiModelByID(aiModelLabel.AiModelID)
		// if err != nil {
		// 	continue
		// }
		// if aiModelID.BaseType == mmmm.BASETYPE_CAMERA {
		// 	go task(aiscenes[i].ID)
		// 	time.Sleep(time.Second)
		// }
		if aiscenes[i].SceneType == mmmm.SCENETYPE_CAMERA {
			go task(aiscenes[i].ID)
			time.Sleep(time.Second)
		}
		if aiscenes[i].SceneType == mmmm.SCENETYPE_HTTP {
			go task2(aiscenes[i].ID)
			time.Sleep(time.Second)
		}
		if aiscenes[i].SceneType == mmmm.SCENETYPE_SNAP {
			go task3(aiscenes[i].ID)
			time.Sleep(time.Second)
		}
		if aiscenes[i].SceneType == mmmm.SCENETYPE_GUIDAOXIANWANG {
			go task_xianwang(aiscenes[i].ID)
			time.Sleep(time.Second)
		}
		if aiscenes[i].SceneType == mmmm.SCENETYPE_RESULT {
			go task5(aiscenes[i].ID)
			time.Sleep(time.Second)
		}
		if aiscenes[i].SceneType == mmmm.SCENETYPE_GUIDAOXIANWANG_YOUHUIPIAO {
			go task_xianwang_yhp(aiscenes[i].ID)
			time.Sleep(time.Second)
		}
		if aiscenes[i].SceneType == mmmm.SCENETYPE_GUIDAOXIANWANG_ZH {
			go task_xianwang_zh(aiscenes[i].ID)
			time.Sleep(time.Second)
		}
		if aiscenes[i].SceneType == mmmm.SCENETYPE_CAMERA_WURENJI {
			go task_wurenji(aiscenes[i].ID)
			time.Sleep(time.Second)
		}
	}

}

func Run_Task(id uint, sceneType mmmm.SCENETYPE) {
	if sceneType == mmmm.SCENETYPE_GUIDAOXIANWANG {
		go task_xianwang(id)
	}
	if sceneType == mmmm.SCENETYPE_GUIDAOXIANWANG_YOUHUIPIAO {
		go task_xianwang_yhp(id)
	}
	if sceneType == mmmm.SCENETYPE_GUIDAOXIANWANG_ZH {
		go task_xianwang_zh(id)
	}
}
