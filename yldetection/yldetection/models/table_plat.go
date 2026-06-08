package models

import (
	"encoding/json"
)

type PlatInfo struct {
	// Id   string `json:"id"`
	// ConnectType string `json:"connect_type"` //连接的类型
	// ConnectUrl  string `json:"connect_url"`  //连接的地址
	// ConnectUse  bool   `json:"connect_use"`  //连接是否启用

	//基础信息
	Imei        string  `json:"imei"`
	MaxSaveSize int     `json:"maxSaveSize"` // 最大保存的文件大小MB
	CAMERA      string  `json:"camera"`      // 摄像头地址
	Url         string  `json:"url"`         // 上报的服务器
	Num         float64 `json:"num"`         // 上报阈值
	ConnectUrl  string  `json:"connect_url"` // 第二个上报的地址
	Width       int     `json:"width"`       //宽
	Height      int     `json:"height"`      //高

	//mqtt相关
	Mqtt_Switch   bool   `json:"mqtt_Switch"`   // mqtt开关
	Mqtt_sslUrl   string `json:"mqtt_sslUrl"`   // mqtt连接地址
	Mqtt_clientId string `json:"mqtt_clientId"` // mqtt clientId
	Mqtt_userName string `json:"mqtt_userName"` // mqtt 用户名
	Mqtt_passWord string `json:"mqtt_passWord"` // mqtt 密码

	//国标相关
	GbSwitch   bool   `json:"gbSwitch"`   // gb的开关
	ServerID   string `json:"serverID"`   //国标的地址
	Realm      string `json:"realm"`      //国标的地址
	ServerIp   string `json:"serverIp"`   //服务器公网IP
	ServerPort uint16 `json:"serverPort"` //服务器公网端口
	UserName   string `json:"userName"`   //服务器账号
	Password   string `json:"passWord"`   //服务器密码
	Transport  string `json:"transport"`  //传输层协议(目前只支持UDP,TCP)
	RtpType    string `json:"rtpType"`    //当是TCP的时候默认是TCP发送
	GBID       string `json:"gbID"`       //设备国标ID 20位 "350200000107" + getImme(platInfo.IMME)
}

const (
	plat_setction = "plat_setction"
)

const (
	default_plat_info = "0"
)

func (c *PlatInfo) read(ip string) error {

	whbInfoStr := ReadTable(plat_setction, ip)
	err := json.Unmarshal([]byte(whbInfoStr), c)

	return err
}

func (c *PlatInfo) compare() bool {

	var last PlatInfo
	last.Read()

	return last != *c
}

func (c *PlatInfo) Read() {
	c.read(default_plat_info)
}
func (c *PlatInfo) Change() {

	if c.compare() {
		cByte, err := json.Marshal(c)
		if err == nil {
			WriteTable(plat_setction, default_plat_info, string(cByte))
			SaveTableToFile()
		}
	}
}

func addDefaultPlat() {
	platInfo := PlatInfo{
		// Id:   default_plat_info,
		Url:         "http://172.16.180.64:8084/xmrbi-jee-vue/open/api/terminal-event",
		Imei:        "cangku123",
		Num:         0.65,
		MaxSaveSize: (30 * 1024), //30GB

		//mqtt相关
		Mqtt_Switch:   false,
		Mqtt_sslUrl:   "tcp://zhenjiawulala.picp.vip:1883",
		Mqtt_clientId: "111222",
		Mqtt_userName: "boxadmin",
		Mqtt_passWord: "1sepYkOlrOZh",

		//国标相关
		ServerID:   "44010200492000000032",
		Realm:      "4401020049",
		ServerIp:   "117.29.161.2",
		ServerPort: 5566,
		UserName:   "WVP_PWD",
		Password:   "admin123",
		Transport:  "UDP",
		GBID:       "35020000010712345678", //"350200000107" + getImme(platInfo.IMME)
		CAMERA:     "/dev/video",
	}
	platInfo.Change()

}
