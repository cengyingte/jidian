package models

type BoardSystemInfo struct {
	Model string `json:"model"` // 型号
	Time  string `json:"time"`  // 当前时间
	Ip    string `json:"ip"`    // 网络地址
	Mac   string `json:"mac"`   // MAC地址

	WanStatus bool `json:"wanStatus"` // 网口连接状态
	LanStatus bool `json:"lanStatus"` // 网口连接状态
}

type LanInfo struct {
	Ip      string `json:"ip"`      // 网络地址
	Mask    string `json:"mask"`    // 子网掩码
	Gateway string `json:"gateway"` // 网关地址
	Ip2     string `json:"ip2"`     // 第二个网络地址
	Dns     string `json:"dns"`     // dns
}

// type VersionInfo struct {
// 	Software_V string `json:"software"` //
// 	Hardware_V string `json:"hardware"` //
// 	Web_V      string `json:"web"`      //
// }
