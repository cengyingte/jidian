package platform

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"yldetection/models"
	"yldetection/work/manage"

	"gitee.com/wulalade/hwpack/loglog"
)

func do(n uint) bool {
	result, err := models.GetResultByIdOne(n)
	if err != nil {
		return true
	}
	if result.UpFlag {
		return true
	}
	m, _ := manage.Get(result.UserID)
	var u UploadPlat_Def
	u.Code = handler.Imei
	imgbytes, _ := os.ReadFile(result.ImgPath)
	u.Base64 = base64.StdEncoding.EncodeToString(imgbytes)
	u.EventTime = result.CreatedAt.Format("2006-01-02 15:04:05")
	switch result.Event {
	// case "pickup":
	// 	u.Type = "NH"
	case "RYLK":
		u.Type = "RYLK"
	case "RYCR":
		u.Type = "RYCR"
	case "":
		u.Type = "RYCR"
	default:
		u.Type = result.Event
	}
	bizdata := BizData_Def{
		EventId:   result.EventId,
		Subevent:  result.SubEvent,
		LocalName: result.LocalName,
	}
	bizdataBytes, _ := json.Marshal(bizdata)
	u.BizData = string(bizdataBytes)
	// u.BizData = strconv.Itoa(int(result.EventId))
	u.Ip = strconv.Itoa(int(result.UserID))
	u.CameraIp = m.Camera.Name
	u.AlarmState = "1"
	u.Labels = fmt.Sprintf("[[%d,%d,%d,%d]]", int(result.BoxX1), int(result.BoxY1), int(result.BoxX2), int(result.BoxY2))
	// u.Description = fmt.Sprintf("SCORE:%s-SUBEVENT:%s-", FloatToString(float64(result.Score)), result.SubEvent)
	u.Description = fmt.Sprintf("SCORE:%s_LASTGPS:%s,%s_SPEED/kph:%s_", FloatToString(float64(result.Score)), FloatToString(result.LastLongitude), FloatToString(result.LastLatitude), FloatToString(result.Speed*1.852))
	u.Lnglat = fmt.Sprintf("%s,%s", FloatToString(result.Longitude), FloatToString(result.Latitude))

	res, err := UploadFile(handler.Url, u)
	if err != nil {
		loglog.Handler.Warn("%s up unsuccessful err: %v,%s", handler.Url, err, res)
		return false
	} else {
		loglog.Handler.Info("%s up successful err: %v,%s", handler.Url, err, res)
	}
	//标志为成功
	result.ChangeUpFlag()
	return true
}

func doV2() {

}

func do2(n uint) bool {
	result, err := models.GetResultByIdOne(n)
	if err != nil {
		return true
	}
	m, _ := manage.Get(result.UserID)
	var u UploadPlat2_Def
	u.Code = handler2.Imei
	// u.EventTime = result.CreatedAt.Format("2006-01-02 15:04:05")
	u.EventTime = result.CreatedAt.UnixMilli()
	switch result.Event {
	// case "pickup":
	// 	u.Type = "NH"
	case "RYLK":
		u.Type = "RYLK"
	case "RYCR":
		u.Type = "RYCR"
	case "":
		u.Type = "RYCR"
	default:
		u.Type = result.Event
	}
	bizdata := BizData_Def{
		EventId:   result.EventId,
		Subevent:  result.SubEvent,
		LocalName: result.LocalName,
	}
	bizdataBytes, _ := json.Marshal(bizdata)
	u.BizData = string(bizdataBytes)
	// u.BizData = strconv.Itoa(int(result.EventId))
	u.Ip = strconv.Itoa(int(result.UserID))
	u.CameraIp = m.Camera.Name
	u.AlarmState = "1"
	u.Labels = fmt.Sprintf("[[%d,%d,%d,%d]]", int(result.BoxX1), int(result.BoxY1), int(result.BoxX2), int(result.BoxY2))
	// u.Description = fmt.Sprintf("SCORE:%s-SUBEVENT:%s-", FloatToString(float64(result.Score)), result.SubEvent)
	u.Description = fmt.Sprintf("SCORE:%s_LASTGPS:%s,%s_SPEED/kph:%s_", FloatToString(float64(result.Score)), FloatToString(result.LastLongitude), FloatToString(result.LastLatitude), FloatToString(result.Speed*1.852))
	u.Lnglat = fmt.Sprintf("%s,%s", FloatToString(result.Longitude), FloatToString(result.Latitude))

	res, err := UploadFile(handler2.Url, u)
	if err != nil {
		loglog.Handler.Warn("%s up unsuccessful err: %v,%s", handler2.Url, err, res)
		return false
	} else {
		loglog.Handler.Info("%s up successful err: %v,%s", handler2.Url, err, res)
	}
	return true
}

func do2V2() {

}
