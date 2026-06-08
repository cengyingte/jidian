package models

type LanInfo struct {
	Name     string `json:"name"`     // 网卡的名字
	Ip       string `json:"ip"`       // 网络地址
	Mask     string `json:"mask"`     // 子网掩码
	Gateway  string `json:"gateway"`  // 网关地址
	Ip2      string `json:"ip2"`      // 第二个网络地址
	Mask2    string `json:"mask2"`    // 第二个网络地址
	Dns1     string `json:"dns1"`     // dns1
	Dns2     string `json:"dns2"`     // dns2
	Wireless bool   `json:"wireless"` // 无线网络
}

const (
	lan_setction = "lan_setction"
)
const (
	lan_name_key = "lan_name_key"

	lan_ip_key       = "lan_ip_key"
	lan_mask_key     = "lan_mask_key"
	lan_gateway_key  = "lan_gateway_key"
	lan_ip2_key      = "lan_ip2_key"
	lan_mask2_key    = "lan_mask2_key"
	lan_dns1_key     = "lan_dns1_key"
	lan_dns2_key     = "lan_dns2_key"
	lan_wireless_key = "lan_wireless_key"
)
const (
	default_lan_ip       = "192.168.1.101"
	default_lan_mask     = "255.255.255.0"
	default_lan_gateway  = "192.168.1.1"
	default_lan_ip2      = ""
	default_lan_mask2    = ""
	default_lan_dns1     = "223.5.5.5"
	default_lan_dns2     = "119.29.29.29"
	default_lan_wireless = false
)

func (l *LanInfo) Read() {
	l.Name = ReadTable(lan_setction, lan_name_key)
	l.Ip = ReadTable(lan_setction, lan_ip_key)
	l.Mask = ReadTable(lan_setction, lan_mask_key)
	l.Gateway = ReadTable(lan_setction, lan_gateway_key)
	l.Ip2 = ReadTable(lan_setction, lan_ip2_key)
	l.Mask2 = ReadTable(lan_setction, lan_mask2_key)
	l.Dns1 = ReadTable(lan_setction, lan_dns1_key)
	l.Dns2 = ReadTable(lan_setction, lan_dns2_key)
	l.Wireless = hashValueToBool(ReadTable(lan_setction, lan_wireless_key))
}

func (l *LanInfo) Change() {
	flag := false
	//读取默认的参数
	last_lanInfo := LanInfo{}
	last_lanInfo.Read()

	if last_lanInfo.Name != l.Name {
		WriteTable(lan_setction, lan_name_key, l.Name)
	}
	if last_lanInfo.Ip != l.Ip {
		WriteTable(lan_setction, lan_ip_key, l.Ip)
		flag = true
	}
	if last_lanInfo.Mask != l.Mask {
		WriteTable(lan_setction, lan_mask_key, l.Mask)
		flag = true
	}
	if last_lanInfo.Gateway != l.Gateway {
		WriteTable(lan_setction, lan_gateway_key, l.Gateway)
		flag = true
	}
	if last_lanInfo.Ip2 != l.Ip2 {
		WriteTable(lan_setction, lan_ip2_key, l.Ip2)
		flag = true
	}
	if last_lanInfo.Mask2 != l.Mask2 {
		WriteTable(lan_setction, lan_mask2_key, l.Mask2)
		flag = true
	}
	if last_lanInfo.Dns1 != l.Dns1 {
		WriteTable(lan_setction, lan_dns1_key, l.Dns1)
		flag = true
	}
	if last_lanInfo.Dns2 != l.Dns2 {
		WriteTable(lan_setction, lan_dns2_key, l.Dns2)
		flag = true
	}
	if last_lanInfo.Wireless != l.Wireless {
		WriteTable(lan_setction, lan_wireless_key, boolToHashValue(l.Wireless))
		flag = true
	}
	if flag {
		SaveTableToFile()
		//StartInitBoard(false)
	}

}

func addDefaultLan() {
	lanInfo := LanInfo{
		Name:     "",
		Ip:       default_lan_ip,
		Mask:     default_lan_mask,
		Gateway:  default_lan_gateway,
		Ip2:      default_lan_ip2,
		Mask2:    default_lan_mask2,
		Dns1:     default_lan_dns1,
		Dns2:     default_lan_dns2,
		Wireless: default_lan_wireless,
	}
	lanInfo.Change()

}
