package mmmm

type AiCameraType struct {
	IP   string `gorm:"column:ai_camera_type_ip" json:"ai_camera_type_ip"`     // IP
	Port uint16 `gorm:"column:ai_camera_type_port" json:"ai_camera_type_port"` // 端口

	ConnectType int `gorm:"column:ai_camera_type_connect_type"  json:"ai_camera_type_connect_type"` // 连接方式

	Rtsp          string `gorm:"column:ai_camera_type_rtsp" json:"ai_camera_type_rtsp"`                   // rtsp   0
	Rtmp          string `gorm:"column:ai_camera_type_rtmp" json:"ai_camera_type_rtmp"`                   // rtmp   1
	Hls           string `gorm:"column:ai_camera_type_hls" json:"ai_camera_type_hls"`                     // hls    2
	Edgsdk        string `gorm:"column:ai_camera_type_edgsdk" json:"ai_camera_type_edgsdk"`               // edgsdk 3
	Usb           string `gorm:"column:ai_camera_type_usb" json:"ai_camera_type_usb"`                     // usb 4
	OnvifUrl      string `gorm:"column:ai_camera_type_onvif_url" json:"ai_camera_type_onvif_url"`         // onvif 5 http的方式
	HikOpenApiUrl string `gorm:"column:ai_camera_type_hkopenapi_url" json:"ai_camera_type_hkopenapi_url"` // 海康流媒体 6 http的方式
	SsrpjcApiUrl  string `gorm:"column:ai_camera_type_ssrpjcapi_url" json:"ai_camera_type_ssrpjcapi_url"` // 智慧工地流媒体 7 http的方式

	BackStream string `gorm:"column:ai_camera_type_back_stream" json:"ai_camera_type_back_stream"` // 备用码流

	NoAuto  bool `gorm:"column:ai_camera_type_no_auto" json:"ai_camera_type_no_auto"`
	AddTime bool `gorm:"column:ai_camera_type_add_time" json:"ai_camera_type_add_time"`
	AddGps  bool `gorm:"column:ai_camera_type_add_gps" json:"ai_camera_type_add_gps"`
	AddArea bool `gorm:"column:ai_camera_type_add_area" json:"ai_camera_type_add_area"` //画区域
	// IsOnline string `gorm:"column:ai_camera_type_is_online" json:"ai_camera_type_is_online"`

	Width  int `gorm:"column:ai_camera_type_width"  json:"ai_camera_type_width"`   // 宽
	Height int `gorm:"column:ai_camera_type_height"  json:"ai_camera_type_height"` // 高
	Fps    int `gorm:"column:ai_camera_type_fps"  json:"ai_camera_type_fps"`       // 频率

	Status bool `gorm:"column:ai_camera_type_status"  json:"ai_camera_type_status"` // 摄像头状态
}

// func (o *AiCameraType) Scan(value interface{}) error {
// 	b, ok := value.([]byte)
// 	if !ok {
// 		return errors.New("failed to unmarshal AiCameraType value")
// 	}
// 	var config AiCameraType
// 	err := json.Unmarshal(b, &config)
// 	if err != nil {
// 		return err
// 	}
// 	*o = config
// 	return nil
// }

// func (o AiCameraType) Value() (driver.Value, error) {
// 	return json.Marshal(o)
// }
