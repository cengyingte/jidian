package aipost

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"time"
	"yldetection/models"
	"yldetection/models/mmmm"

	"gitee.com/wulalade/hwpack/loglog"
)

func do_big(aiPost *mmmm.AiPost, result *models.Image, aiPostTypeMapOneToOne []mmmm.AiPostTypeMapOneToOne) bool {

	var u UploadPlat_Def
	u.Code = handler.Imei
	if result.Imei != "" {
		u.Code = result.Imei
	}
	imgbytes, _ := os.ReadFile(result.ImgPath)
	u.Base64 = base64.StdEncoding.EncodeToString(imgbytes)
	if result.EventUnixMilli != 0 {
		u.EventTime = time.UnixMilli(result.EventUnixMilli).Format("2006-01-02 15:04:05")
		u.Timestamp = result.EventUnixMilli
	} else {
		u.EventTime = result.CreatedAt.Format("2006-01-02 15:04:05")
		u.Timestamp = result.CreatedAt.UnixMilli()
	}
	// u.Type = result.Event

	u.Width = result.Width
	u.Height = result.Height

	u.BigFlag = result.BigFlag
	u.Extern = result.ExternMessage
	bizdata := BizData_Def{
		Imei:      u.Code,
		EventTime: u.EventTime,
		Timestamp: u.Timestamp,
		TaskId:    result.TaskId,
	}

	bizdataBytes, _ := json.Marshal(bizdata)
	u.BizData = string(bizdataBytes)

	// u.Ip = strconv.Itoa(int(result.UserID))
	u.AlarmState = "1"
	// u.Description = fmt.Sprintf("SCORE:%s-SUBEVENT:%s-", FloatToString(float64(result.Score)), result.SubEvent)
	//u.Description = fmt.Sprintf("SCORE:%s_LASTGPS:%s,%s_SPEED/kph:%s_", FloatToString(float64(result.Score)), FloatToString(result.LastLongitude), FloatToString(result.LastLatitude), FloatToString(result.Speed*1.852))
	// u.Lnglat = fmt.Sprintf("%s,%s", FloatToString(result.Longitude), FloatToString(result.Latitude))
	// res, err := UploadFile(aiPost.Url, u)
	res, err := upload(aiPost.Url, u, aiPostTypeMapOneToOne)
	if err != nil {
		loglog.Handler.Warn("%s up unsuccessful type %v err: %v,%s", aiPost.Url, u.Type, err, res)
		return false
	} else {
		loglog.Handler.Info("%s up successful type %v err: %v,%s", aiPost.Url, u.Type, err, res)
	}
	//标志为成功
	result.ChangeUpFlag()

	return true
}
func posttask_big(index_num uint) {
	aiPost, err := mmmm.GetAiPostByID(index_num)
	if err != nil {
		return
	}
	if aiPost.Used {
		return
	}
	loglog.Handler.Info("posttask_big : %s ", aiPost.Url)
	aiPostTypeMapOneToOne := aiPost.Get()
	sendDuration := time.Second * 1
	sendDelay := time.NewTimer(sendDuration)
	defer sendDelay.Stop()
	for {
		select {
		case <-sendDelay.C:
			// one, err := models.GetResultByFlagOne(false)
			// one, err := models.GetResultByFlagOne(true)
			// one, err := models.GetResultByFlagWithPostIDOne(true, index_num)
			//只查询10秒前的数据
			one, err := models.GetImageByFlagWithAiSceneIDWithTimeOne(true, time.Now().Add(-time.Second*10).Format(time.DateTime))
			if err == nil {
				do_big(aiPost, one, aiPostTypeMapOneToOne)
				sendDelay.Reset(sendDuration / 3)
				continue
			}
			sendDelay.Reset(sendDuration)
		}
	}
}
