package models

import (
	"encoding/json"
)

type PlatfromInfo struct {
	// Id  int    `json:"id"`
	Url string `json:"mqtt_url"`
	// ClientId  string `json:"mqtt_clientId"`
	User      string `json:"mqtt_user"`
	Pass      string `json:"mqtt_pass"`
	AcceptTcp string `json:"acceptTcp"`
	TcpPort   int    `json:"tcpPort"` //tcp监听的端口号

	NtpSwitch bool   `json:"ntp_switch"` //ntp服务的开关
	NtpUrl    string `json:"ntp_url"`    //ntp的地址
	NtpChange int    `json:"ntp_change"` //偏差调整
}

const (
	platform_section = "platform_section"
	D_platform_id    = "0"
)

const (
	default_platform_url = "tcp://zhenjiawulala.picp.vip:1883"
	// default_platform_clientId = ""
	default_platform_user = "admin"
	default_platform_pass = "123456"
)

func (c *PlatfromInfo) Read() error {
	platfromInfoStr := ReadTable(platform_section, D_platform_id)
	err := json.Unmarshal([]byte(platfromInfoStr), c)

	return err
}

func (c *PlatfromInfo) compare() bool {

	var last PlatfromInfo
	last.Read()

	return last != *c
}

func (c *PlatfromInfo) Change() {

	if c.compare() {
		cByte, err := json.Marshal(c)
		if err == nil {
			WriteTable(platform_section, D_platform_id, string(cByte))
			SaveTableToFile()
		}
	}
}

func addDefaultPlatfrom() {
	// deviceInfo := DeviceInfo{}
	// deviceInfo.Read()

	platfromInfo := PlatfromInfo{
		Url: default_platform_url,
		// ClientId: deviceInfo.Imei,
		User:    default_platform_user,
		Pass:    default_platform_pass,
		TcpPort: 45000,
	}
	platfromInfo.Change()
}

func addIptables() {
	platfromInfo := PlatfromInfo{}
	platfromInfo.Read()
	if platfromInfo.AcceptTcp != "" {
		FireWallSet(&platfromInfo.AcceptTcp)
	}
}
