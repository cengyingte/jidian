package task

import (
	"image"
	"image/color"
	"snpack/gdo/gimage"
	"strconv"
	"yldetection/models"
)

func call_draw(id string, img gimage.Gimage, para any) bool {
	if para == nil {
		return false
	}
	if img.IsBig() {
		return false
	}
	// doTask, ok := para.(*DoTask)
	// if !ok {
	// 	return false
	// }

	//字符叠加
	// if doTask.addTime {
	img.PutTextNoFont(img.GetTime().Format("2006-01-02 15:04:05.000"), image.Pt(10, 50),
		1, 3, color.RGBA{0xff, 0x00, 0x00, 0xff}, 2, 40)
	//}
	return false
}

func call_save(id string, img gimage.Gimage, para any) bool {
	if para == nil {
		return false
	}
	doTask, ok := para.(*DoTask)
	if !ok {
		return false
	}
	bigflag := img.IsBig()
	var filename string
	nowtime := img.GetTime()
	if bigflag {
		filename = auto_name_big(doTask, &nowtime)
	} else {
		filename = auto_name(doTask, &nowtime)
	}
	img.SaveImage(filename)

	//是否保存到数据库
	id_int, err := strconv.Atoi(id)
	if err == nil {
		handler, found := doTask.aiTasks[id_int]
		if found && handler.aiModelLabel != nil && handler.aiModelLabel.SaveDb == 1 {
			externMessage := ""
			//添加到数据库
			if bigflag {
				//大图获取
				value := img.GetValue()
				if value != nil {
					// var dj_callback gstate.DJ_Description
					dj_object, dj_ok := value["dj"]
					if dj_ok {
						// gall.DecodeCmd([]byte(dj_object.Object), &dj_callback)
						externMessage = dj_object.Object
					}
				}
			}
			index_num := doTask.index_num
			unixMilli := img.GetTime().UnixMilli()
			getWidth := img.GetWidth()
			getHeight := img.GetHeight()
			taskId := ""
			go func() {
				//查找对应的任务id
				event_task, err := models.GetTask(index_num, unixMilli)
				if err == nil && event_task != nil {
					taskId = event_task.TaskId
				}
				//
				models.AddNewImage(index_num, unixMilli, externMessage, bigflag, nowtime, filename, getWidth, getHeight, taskId)
			}()
		}
	}

	return false
}
