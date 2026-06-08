package models

import (
	"encoding/json"
)

type WhbInfo struct {
	// Id       int    `json:"id"`
	DeviceId string `json:"deviceId"`
	Ip       string `json:"ip"` //临时，可变
	// Num      int    `json:"num"` //0-8

}

const (
	whb_setction = "whb_setction"
)

const (
	default_whb_ip1 = "192.168.1.245"
	default_whb_ip2 = "192.168.1.246"
	default_whb_ip3 = "192.168.1.247"
)

func (c *WhbInfo) Read(deviceId string) error {
	// idStr := strconv.Itoa(id)

	whbInfoStr := ReadTable(whb_setction, deviceId)
	err := json.Unmarshal([]byte(whbInfoStr), c)

	return err
}

func (c *WhbInfo) compare() bool {

	var last WhbInfo
	last.Read(c.Ip)

	return last != *c
}

func (c *WhbInfo) Change() {

	if c.compare() {
		cByte, err := json.Marshal(c)
		if err == nil {
			// idStr := strconv.Itoa(c.Id)
			WriteTable(whb_setction, c.DeviceId, string(cByte))
			SaveTableToFile()
		}
	}
}

func GetWhbInfo(deviceId string) WhbInfo {
	var whbInfo WhbInfo
	whbInfo.Read(deviceId)
	return whbInfo
}

func GetAllWhbInfo() []WhbInfo {
	var whbInfos []WhbInfo
	kv := ReadTables(whb_setction)
	for _, v := range kv {
		var whbInfo WhbInfo
		err := json.Unmarshal([]byte(v), &whbInfo)
		if err == nil {
			whbInfos = append(whbInfos, whbInfo)
		}
	}
	return whbInfos
}

func addDefaultWhb() {
	// whbInfo := WhbInfo{
	// 	Id:       1,
	// 	Ip:       default_whb_ip1,
	// 	DeviceId: "",
	// 	Num:      0,
	// }
	// whbInfo.Change()

}
