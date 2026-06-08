package models

type DeviceTable_t struct {
	DeviceTable
	Live bool `json:"live"` //是否在线
}

type NodeTable_t struct {
	NodeTable
	Live bool `json:"live"` //是否在线
}
