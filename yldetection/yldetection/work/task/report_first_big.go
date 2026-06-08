package task

import (
	"fmt"
	"snpack/gdo/gall"
	"snpack/gdo/gimage"
	"snpack/gdo/gstate"
	"strconv"
	"strings"
	"time"
	"yldetection/models"
	"yldetection/models/mmmm"
	"yldetection/user/protocol"

	"gitee.com/wulalade/hwpack/loglog"
)

// func savefirst_notrack_big(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k int, v *AiTask, j int, nowtime *time.Time, full_name *string, aiModelLabelPara_one *mmmm.AiModelLabelPara, alltargetRec *protocol.TargetRec, dj_callback *gstate.DJ_MediaCallBackType) {
func savefirst_notrack_big(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k int, v *AiTask, j int, nowtime *time.Time, full_name *string, aiModelLabelPara_one *mmmm.AiModelLabelPara, alltargetRec *protocol.TargetRec, dj_callback *gstate.DJ_Description) {
	//上传流程,保存图片并插入数据库
	if *full_name == "" {
		*full_name = auto_name_big(doTask, nowtime)
	}
	img.SaveImage(*full_name)

	result := models.Result{
		PostID:        v.aiAreas[j].aiModelTypeMapOneToOne.PostId,
		EventId:       "", //这里和有追踪的不同
		Event:         v.aiModel.Code + "_" + v.aiAreas[j].aiModelTypeMapOneToOne.Value,
		BoxX1:         float64(TargetInfos.Box[0]),
		BoxY1:         float64(TargetInfos.Box[1]),
		BoxX2:         float64(TargetInfos.Box[2]),
		BoxY2:         float64(TargetInfos.Box[3]),
		Score:         float64(TargetInfos.Score),
		ImgPath:       *full_name,
		BigFlag:       img.IsBig(),
		ExternMessage: string(gall.EncodePack(dj_callback)),
	}
	//gps数据添加
	// lastgga := gps.GetGGALast()
	// gga := gps.GetGGA()
	// rmc := gps.GetRMC()
	// result.Speed = rmc.Speed
	result.Speed = 0
	// result.LastLatitude = lastgga.Latitude
	// result.LastLongitude = lastgga.Longitude
	// result.Latitude = gga.Latitude
	// result.Longitude = gga.Longitude
	result.LastLatitude = 0
	result.LastLongitude = 0
	// result.Latitude = dj_callback.Latitude
	// result.Longitude = dj_callback.Longitude
	result.Latitude, _ = strconv.ParseFloat(dj_callback.GpsLatitude, 64)
	result.Longitude, _ = strconv.ParseFloat(dj_callback.GpsLongitude, 64)
	// result.AiSceneID = v.aiModelLabel.AiSceneID
	result.AiSceneID = doTask.index_num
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
		if realAiArea.aiModelTypeMapOneToOne.WhenReport == mmmm.WHENREPORTTYPE_ASSOCIATION_CACHE {
			continue
		}
		result.AllBoxs = result.AllBoxs + fmt.Sprintf(`{"code":"%s","score":%.2f,"box":[%d,%d,%d,%d]},`, v.aiModel.Code+"_"+realAiArea.aiModelTypeMapOneToOne.Value, alltargetRec.TargetInfos[i].Score, int(alltargetRec.TargetInfos[i].Box[0]), int(alltargetRec.TargetInfos[i].Box[1]), int(alltargetRec.TargetInfos[i].Box[2]), int(alltargetRec.TargetInfos[i].Box[3]))
		// if alltargetRec.TargetInfos[i].ClassID != TargetInfos.ClassID {
		// 	continue
		// }
		// if float64(alltargetRec.TargetInfos[i].Score) < v.aiAreas[j].aiModelTypeMapOneToOne.Score-1 {
		// 	continue
		// }
		// result.AllBoxs = result.AllBoxs + fmt.Sprintf("[%d,%d,%d,%d],", int(alltargetRec.TargetInfos[i].Box[0]), int(alltargetRec.TargetInfos[i].Box[1]), int(alltargetRec.TargetInfos[i].Box[2]), int(alltargetRec.TargetInfos[i].Box[3]))
		// if i+1 != (alltargetRec.Num) {
		// 	result.AllBoxs = result.AllBoxs + ","
		// }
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

// func when_report_first_notrack_big(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k int, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, dj_callback *gstate.DJ_MediaCallBackType) {
func when_report_first_notrack_big(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k int, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, dj_callback *gstate.DJ_Description) {
	if len(v.aiAreas[j].aiModelLabelPara) == 0 {
		//不携带单独区域
		if float64(TargetInfos.Score) > v.aiAreas[j].aiModelTypeMapOneToOne.Score {
			//上传流程,保存图片并插入数据库
			savefirst_notrack_big(img, doTask, TargetInfos, k, v, j, nowtime, full_name, nil, alltargetRec, dj_callback)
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
			savefirst_notrack_big(img, doTask, TargetInfos, k, v, j, nowtime, full_name, &v.aiAreas[j].aiModelLabelPara[ret], alltargetRec, dj_callback)
		}
	}
}

// func when_report_first_big(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k int, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, dj_callback *gstate.DJ_MediaCallBackType) {
func when_report_first_big(img gimage.Gimage, doTask *DoTask, TargetInfos *protocol.TargetInfo, k int, v *AiTask, j int, nowtime *time.Time, full_name *string, alltargetRec *protocol.TargetRec, dj_callback *gstate.DJ_Description) {
	if TargetInfos.Id == -1 {
		when_report_first_notrack_big(img, doTask, TargetInfos, k, v, j, nowtime, full_name, alltargetRec, dj_callback)
	}

}
