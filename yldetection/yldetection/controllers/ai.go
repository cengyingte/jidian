package controllers

import (
	"yldetection/work/doai"

	"github.com/astaxie/beego"
)

type AiController struct {
	beego.Controller
}

func (h *AiController) Post() {

	// methon := h.Ctx.Request.URL.String()
	// beego.Info("AiController : ", methon)
	// beego.Info("body : ", string(h.Ctx.Input.RequestBody))
	// switch methon {
	// case protocol.On_record_mp4:
	// 	// beego.Info("On_record_mp4 : ")
	// 	loglog.Handler.Info("On_record_mp4 : %s", h.Ctx.Input.RequestBody)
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
	// 		if data.Stream == models.Main_stream || data.Stream == models.Sub_stream || data.Stream == models.Push_stream {
	// 			// beego.Info("On_record_mp4 : ", data)
	// 			var record models.Record
	// 			record.FileName = data.File_name
	// 			record.FilePath = data.File_path
	// 			record.StartTime = data.Start_time
	// 			record.TimeLen = int(data.Time_len)
	// 			record.App = "record"
	// 			record.Stream = strings.Replace(data.Url, "record/", "", -1)
	// 			id, err := record.Create()
	// 			beego.Info("On_record_mp4 Create: ", id, err)
	// 		} else {
	// 			// zlm.ZlmCloseFFmpeg("live", data.Stream)
	// 			os.Remove(data.File_path)
	// 		}
	// 	} else {
	// 		beego.Info("JSONDecode : ", err)
	// 	}
	// 	h.Data["json"] = map[string]interface{}{
	// 		"code": 0,
	// 		"msg":  "success",
	// 	}
	// default:
	// 	h.Data["json"] = map[string]interface{}{
	// 		"code": 0,
	// 		"msg":  "success",
	// 	}
	// }

	h.Data["json"] = doai.Callback(h.Ctx)

	h.ServeJSON()
}
