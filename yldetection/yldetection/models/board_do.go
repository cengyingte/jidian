package models

import (
	"net"
	"time"

	"gitee.com/wulalade/hwpack/utils"
)

type WanInfo struct {
	NmcliName string `json:"nmcliname"` // nmcli里面的名字
	Ip        string `json:"ip"`        // 网络地址
	Mask      string `json:"mask"`      // 子网掩码
	Gateway   string `json:"gateway"`   // 网关地址
	Ip2       string `json:"ip2"`       // 第二个网络地址
	Dns       string `json:"dns"`       // dns
	Wireless  bool   `json:"wireless"`  // wireless
}

const (
	lan_name_key = "lan_name_key"

	lan_nmcliName_key = "lan_nmcliName_key"
	lan_ip_key        = "lan_ip_key"
	lan_mask_key      = "lan_mask_key"
	lan_gateway_key   = "lan_gateway_key"
	lan_ip2_key       = "lan_ip2_key"
	lan_mask2_key     = "lan_mask2_key"
	lan_dns1_key      = "lan_dns1_key"
	lan_dns2_key      = "lan_dns2_key"
	lan_wireless_key  = "lan_wireless_key"
)
const (
	default_lan_ip       = "192.168.1.79"
	default_lan_mask     = "255.255.255.0"
	default_lan_gateway  = "192.168.1.1"
	default_lan_ip2      = ""
	default_lan_mask2    = ""
	default_lan_dns1     = "10.10.10.1"
	default_lan_dns2     = "114.114.114.114"
	default_lan_wireless = false
)

func GetBoardSystemInfo() BoardSystemInfo {
	var boardInfo BoardSystemInfo
	boardInfo.Model = "yl仓库管理"
	boardInfo.Time = time.Now().Format("2006-01-02 15:04:05")

	var w WanInfo
	w.Read()
	boardInfo.Ip = w.Ip
	boardInfo.Mac, _ = utils.GetEthMac("eth0")
	return boardInfo
}

// wan读取和写入
func (w *WanInfo) Read() {
	w.NmcliName = ReadTable(lan_name_key, lan_nmcliName_key)
	w.Ip = ReadTable(lan_name_key, lan_ip_key)
	w.Mask = ReadTable(lan_name_key, lan_mask_key)
	w.Gateway = ReadTable(lan_name_key, lan_gateway_key)
	w.Ip2 = ReadTable(lan_name_key, lan_ip2_key)
	w.Dns = ReadTable(lan_name_key, lan_dns1_key)
	if ReadTable(lan_name_key, lan_wireless_key) == "0" {
		w.Wireless = false
	} else {
		w.Wireless = true
	}
}

func (w *WanInfo) Change(force bool) {
	var flag bool
	if w.NmcliName != ReadTable(lan_name_key, lan_nmcliName_key) {
		WriteTable(lan_name_key, lan_nmcliName_key, w.NmcliName)
		flag = true
	}
	if net.ParseIP(w.Ip) != nil && w.Ip != ReadTable(lan_name_key, lan_ip_key) {
		WriteTable(lan_name_key, lan_ip_key, w.Ip)
		flag = true
	}
	if net.ParseIP(w.Mask) != nil && w.Mask != ReadTable(lan_name_key, lan_mask_key) {
		WriteTable(lan_name_key, lan_mask_key, w.Mask)
		flag = true
	}
	if net.ParseIP(w.Gateway) != nil && w.Gateway != ReadTable(lan_name_key, lan_gateway_key) {
		WriteTable(lan_name_key, lan_gateway_key, w.Gateway)
		flag = true
	}
	if net.ParseIP(w.Ip2) != nil && w.Ip2 != ReadTable(lan_name_key, lan_ip2_key) {
		WriteTable(lan_name_key, lan_ip2_key, w.Ip2)
		flag = true
	}
	if net.ParseIP(w.Dns) != nil && w.Dns != ReadTable(lan_name_key, lan_dns1_key) {
		WriteTable(lan_name_key, lan_dns1_key, w.Dns)
		flag = true
	}
	wireLess := ReadTable(lan_name_key, lan_wireless_key)
	if w.Wireless && wireLess != "1" {
		WriteTable(lan_name_key, lan_wireless_key, "1")
		flag = true
	} else if !w.Wireless && wireLess != "0" {
		WriteTable(lan_name_key, lan_wireless_key, "0")
		flag = true
	}
	if flag {
		SaveTableToFile()
	}

}
