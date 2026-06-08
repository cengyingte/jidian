package platform

import "container/list"

type handlerT struct {
	post_chan  chan PushPara
	cache_list *list.List //队列，储存扫描的数据
	Imei       string     //唯一标志
	Url        string     //上传的url
}

var handler handlerT

type PushPara struct {
	UserId uint
}

type UploadPlat_Def struct {
	Base64      string `json:"base64"` //图片信息
	Code        string `json:"code"`   //imei唯一标识符
	EventTime   string `json:"eventTime"`
	Type        string `json:"type"` //
	Track       string `json:"track"`
	Ip          string `json:"ip"`
	CameraIp    string `json:"cameraIp"`
	AlarmState  string `json:"alarmState"`
	Description string `json:"description"`
	Labels      string `json:"labels"`
	BizData     string `json:"bizData"`
	Lnglat      string `json:"lnglat"`
}

type UploadPlat2_Def struct {
	Base64      string `json:"base64"` //图片信息
	Code        string `json:"code"`   //imei唯一标识符
	EventTime   int64  `json:"eventTime"`
	Type        string `json:"type"` //
	Track       string `json:"track"`
	Ip          string `json:"ip"`
	CameraIp    string `json:"cameraIp"`
	AlarmState  string `json:"alarmState"`
	Description string `json:"description"`
	Labels      string `json:"labels"`
	BizData     string `json:"bizData"`
	Lnglat      string `json:"lnglat"`
}
type BizData_Def struct {
	// EventId  uint   `json:"event_id"`
	EventId   string `json:"event_id"`
	Subevent  string `json:"subevent"`
	LocalName string `json:"localName"`
}
