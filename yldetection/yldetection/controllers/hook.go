package controllers

import (
	"strings"
	"yldetection/models"
	"yldetection/models/mmmm"
	"yldetection/user/protocol"
	"yldetection/work/zlm"

	"gitee.com/wulalade/hwpack/loglog"
	"github.com/astaxie/beego"
)

const mp4_max_second = 60

// const mp4_max_second = 360

// func desStream(stream string) (int, int) {
// 	var id, num int
// 	if len(stream) < 3 {
// 		return id, num
// 	}
// 	id, _ = strconv.Atoi(stream[:len(stream)-2])
// 	num, _ = strconv.Atoi(stream[len(stream)-2:])
// 	return id, num
// }

type HookController struct {
	beego.Controller
}

func (h *HookController) Post() {

	methon := h.Ctx.Request.URL.String()
	beego.Info("HookController : ", methon)
	beego.Info("body : ", string(h.Ctx.Input.RequestBody))
	switch methon {
	case protocol.On_stream_not_found:
		data := struct {
			Stream string `json:"stream"`
		}{}
		err := zlm.JSONDecode(h.Ctx.Input.RequestBody, &data)
		if err == nil {
			// id, num := desStream(data.Stream)
			// if id != 0 && num != 0 {
			// 	if num > 2 {
			// 		//找到场景,摄像头的地址
			// 		aiModelLabel, err := mmmm.GetAiModelLabelByAiSceneID2Order(uint(id), 1)
			// 		if err == nil {
			// 			aiModel, err := mmmm.GetAiModelByID(aiModelLabel.AiModelID)
			// 			if err == nil {
			// 				if num == 3 {
			// 					go zlm.ZlmAddStreamProxy("live", data.Stream, aiModel.Rtsp, true, false)
			// 				} else if num == 4 {
			// 					go zlm.ZlmAddStreamProxy("live", data.Stream, aiModel.BackStream, true, false)
			// 				}
			// 			}
			// 		}
			// 	}
			// }
			aiStream, err := mmmm.GeAiStreamByCode(data.Stream)
			if err == nil {
				loglog.Handler.Info("ZlmAddStreamProxy : %s, url : %s, auto_close :%v", aiStream.Code, aiStream.Url, true)
				go zlm.ZlmAddStreamProxy("live", aiStream.Code, aiStream.Url, true, false)
				//go zlm.ZlmAddStreamProxy("live", aiStream.Code, url.QueryEscape(aiStream.Url), true, false)
			}
		}
		//找不到直播流,看看是否要主动请求播放
		h.Data["json"] = map[string]interface{}{
			"code": 0,
			"msg":  "success",
		}
	case protocol.On_publish:
		//这里告诉后台是不是要录制
		data := struct {
			Stream string `json:"stream"`
		}{}
		err := zlm.JSONDecode(h.Ctx.Input.RequestBody, &data)
		if err == nil {
			// id, num := desStream(data.Stream)
			// if id != 0 && num != 0 {
			// 	list, count := mmmm.ListAimodels("", "", string(mmmm.BASETYPE_OUTRTMP), 1, 500, "", "", "")
			// 	for i := 0; i < int(count); i++ {
			// 		aiModelLabel, err := mmmm.GetAiModelLabelByAiSceneID2AiModelID(uint(id), list[i].ID)
			// 		if err == nil {
			// 			aiModelLabelPara := aiModelLabel.GetAiModelLabelParaWithStream()
			// 			if aiModelLabelPara.Stream_1 && num == 1 ||
			// 				aiModelLabelPara.Stream_2 && num == 2 ||
			// 				aiModelLabelPara.Stream_3 && num == 3 ||
			// 				aiModelLabelPara.Stream_4 && num == 4 {
			// 				//录制的回复
			// 				h.Data["json"] = map[string]interface{}{
			// 					"code": 0,
			// 					"msg":  "success",

			// 					"add_mute_audio": true,
			// 					"enable_rtmp":    true,
			// 					"enable_rtsp":    true,
			// 					"enable_ts":      true,

			// 					//如果不录制的话,auto_close设置为开
			// 					"auto_close":     false,
			// 					"enable_mp4":     true,
			// 					"mp4_max_second": 60,
			// 				}
			// 			}
			// 			break
			// 		}
			// 	}
			// }
			aiStream, err := mmmm.GeAiStreamByCode(data.Stream)
			if err == nil && aiStream.SaveFlag {
				//录制的回复
				h.Data["json"] = map[string]interface{}{
					"code": 0,
					"msg":  "success",

					"add_mute_audio": true,
					"enable_rtmp":    true,
					"enable_rtsp":    true,
					"enable_ts":      true,

					//如果不录制的话,auto_close设置为开
					"auto_close":     false,
					"enable_mp4":     true,
					"mp4_max_second": mp4_max_second,
				}
			}
		}
		if h.Data["json"] == nil {
			//不录制
			h.Data["json"] = map[string]interface{}{
				"code": 0,
				"msg":  "success",

				"add_mute_audio": true,
				"enable_rtmp":    true,
				"enable_rtsp":    true,
				"enable_ts":      true,
				"auto_close":     true,
			}
		}
		// //录制的回复
		// h.Data["json"] = map[string]interface{}{
		// 	"code": 0,
		// 	"msg":  "success",

		// 	"add_mute_audio": true,
		// 	"enable_rtmp":    true,
		// 	"enable_rtsp":    true,
		// 	"enable_ts":      true,

		// 	//如果不录制的话,auto_close设置为开
		// 	"auto_close":     false,
		// 	"enable_mp4":     true,
		// 	"mp4_max_second": 60,
		// }

		// //不录制
		// h.Data["json"] = map[string]interface{}{
		// 	"code": 0,
		// 	"msg":  "success",

		// 	"add_mute_audio": true,
		// 	"enable_rtmp":    true,
		// 	"enable_rtsp":    true,
		// 	"enable_ts":      true,
		// 	"auto_close":     true,
		// }
	case protocol.On_record_mp4:
		// beego.Info("On_record_mp4 : ")
		loglog.Handler.Info("On_record_mp4 : %s", h.Ctx.Input.RequestBody)
		data := struct {
			File_name  string  `json:"file_name"`
			File_path  string  `json:"file_path"`
			Start_time int64   `json:"start_time"`
			Time_len   float64 `json:"time_len"`
			Stream     string  `json:"stream"`
			Url        string  `json:"url"`
		}{}
		err := zlm.JSONDecode(h.Ctx.Input.RequestBody, &data)
		if err == nil {
			// if data.Stream == models.Main_stream || data.Stream == models.Sub_stream || data.Stream == models.Push_stream {
			// beego.Info("On_record_mp4 : ", data)
			var record models.Record
			record.FileName = data.File_name
			record.FilePath = data.File_path
			record.StartTime = data.Start_time
			record.TimeLen = int(data.Time_len)
			record.App = "record"
			record.Stream = strings.Replace(data.Url, "record/", "", -1)
			record.RealStream = data.Stream
			id, err := record.Create()
			loglog.Handler.Info("On_record_mp4 Create: id[%d],err[%v]", id, err)
		}
		h.Data["json"] = map[string]interface{}{
			"code": 0,
			"msg":  "success",
		}
	// case protocol.On_record_ts:
	// 	data := struct {
	// 		File_name  string  `json:"file_name"`
	// 		File_path  string  `json:"file_path"`
	// 		Start_time int64   `json:"start_time"`
	// 		Time_len   float64 `json:"time_len"`
	// 		Stream     string  `json:"stream"`
	// 		Url        string  `json:"url"`
	// 	}{}
	// 	err := zlm.JSONDecode(h.Ctx.Input.RequestBody, &data)
	// 	if err == nil {
	// 		if data.Stream == models.Main_stream || data.Stream == models.Sub_stream {
	// 			var record models.Record
	// 			record.FileName = data.File_name
	// 			record.FilePath = data.File_path
	// 			record.StartTime = data.Start_time
	// 			record.TimeLen = int(data.Time_len)
	// 			record.App = "record"
	// 			record.Stream = strings.Replace(data.Url, "record/", "", -1)
	// 			record.Create()
	// 		} else {
	// 			zlm.ZlmCloseFFmpeg("live", data.Stream)
	// 			os.Remove(data.File_path)
	// 		}
	// 	}
	// 	h.Data["json"] = map[string]interface{}{
	// 		"code": 0,
	// 		"msg":  "success",
	// 	}
	default:
		h.Data["json"] = map[string]interface{}{
			"code": 0,
			"msg":  "success",
		}
	}

	h.ServeJSON()
}
