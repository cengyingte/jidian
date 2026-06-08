package gstate

import (
	"encoding/xml"
	"strings"
)

type Video_Type string

const (
	Video_AUTORECONNECT Video_Type = "auto_reconnect"
	Video_SOURCEWIDTH   Video_Type = "source_width"
	Video_SOURCEHEIGHT  Video_Type = "source_height"
	Video_SOURCEFPS     Video_Type = "source_fps"
)

type DJ_MediaCallBackType struct {
	CameraAttr       int     `json:"camera_attr"`
	CreateTime       int64   `json:"create_time"`
	FileName         string  `json:"file_name"`
	FilePath         string  `json:"file_path"` //绝对路径
	FileSize         int64   `json:"file_size"`
	FileType         int     `json:"file_type"` //类型
	GimbalYawDegree  float64 `json:"gimbal_yaw_degree"`
	ImageHeight      int     `json:"image_height"`
	ImageWidth       int     `json:"image_width"`
	Latitude         float64 `json:"latitude"`
	Longitude        float64 `json:"longitude"`
	AbsoluteAltitude float64 `json:"absolute_altitude"`
	RelativeAltitude float64 `json:"relative_altitude"`
	VideoDuration    int     `json:"video_duration"`
}

// RDF 结构体用于表示整个RDF文档
type DJ_RDF struct {
	XMLName     xml.Name       `xml:"RDF"`
	Description DJ_Description `xml:"Description"`
}

// DJ_Description 结构体用于表示RDF文档中的Description元素
type DJ_Description struct {
	About              string `xml:"about,attr"`
	ModifyDate         string `xml:"ModifyDate,attr"`
	CreateDate         string `xml:"CreateDate,attr"`
	Make               string `xml:"Make,attr"`
	Model              string `xml:"Model,attr"` //类型
	Format             string `xml:"format,attr"`
	Version            string `xml:"Version,attr"`
	ImageSource        string `xml:"ImageSource,attr"`
	GpsStatus          string `xml:"GpsStatus,attr"`
	AltitudeType       string `xml:"AltitudeType,attr"`
	GpsLatitude        string `xml:"GpsLatitude,attr"` //经纬度
	GpsLongitude       string `xml:"GpsLongitude,attr"`
	AbsoluteAltitude   string `xml:"AbsoluteAltitude,attr"`  //绝对高度
	RelativeAltitude   string `xml:"RelativeAltitude,attr"`  //相对高度
	GimbalRollDegree   string `xml:"GimbalRollDegree,attr"`  //飞机的航向角等 roll
	GimbalYawDegree    string `xml:"GimbalYawDegree,attr"`   //yaw
	GimbalPitchDegree  string `xml:"GimbalPitchDegree,attr"` //pitch
	FlightRollDegree   string `xml:"FlightRollDegree,attr"`  //云台的航向角 roll
	FlightYawDegree    string `xml:"FlightYawDegree,attr"`   //yaw
	FlightPitchDegree  string `xml:"FlightPitchDegree,attr"` //pitch
	FlightXSpeed       string `xml:"FlightXSpeed,attr"`
	FlightYSpeed       string `xml:"FlightYSpeed,attr"`
	FlightZSpeed       string `xml:"FlightZSpeed,attr"`
	CamReverse         string `xml:"CamReverse,attr"`
	GimbalReverse      string `xml:"GimbalReverse,attr"`
	SensorTemperature  string `xml:"SensorTemperature,attr"`
	ProductName        string `xml:"ProductName,attr"`
	SelfData           string `xml:"SelfData,attr"`
	RtkFlag            string `xml:"RtkFlag,attr"`
	RtkStdLon          string `xml:"RtkStdLon,attr"`
	RtkStdLat          string `xml:"RtkStdLat,attr"`
	RtkStdHgt          string `xml:"RtkStdHgt,attr"`
	RtkDiffAge         string `xml:"RtkDiffAge,attr"`
	SurveyingMode      string `xml:"SurveyingMode,attr"`
	UTCAtExposure      string `xml:"UTCAtExposure,attr"`
	ShutterType        string `xml:"ShutterType,attr"`
	CameraSerialNumber string `xml:"CameraSerialNumber,attr"`
	DroneModel         string `xml:"DroneModel,attr"`
	DroneSerialNumber  string `xml:"DroneSerialNumber,attr"`
	WhiteBalanceCCT    string `xml:"WhiteBalanceCCT,attr"`
	SensorFPS          string `xml:"SensorFPS,attr"`
	// CrsVersion         string `xml:"crs:Version,attr"`
	HasSettings    string `xml:"HasSettings,attr"`
	HasCrop        string `xml:"HasCrop,attr"`
	AlreadyApplied string `xml:"AlreadyApplied,attr"`
}

// 查找字符串中间的字符
func GetBetweenStr(str, start, end string) string {
	n := strings.Index(str, start)
	if n == -1 {
		n = 0
	} else {
		n = n + len(start) // 增加了else，不加的会把start带上
	}
	str = string([]byte(str)[n:])
	m := strings.Index(str, end)
	if m == -1 {
		m = len(str)
	}
	str = string([]byte(str)[:m])
	return str
}
