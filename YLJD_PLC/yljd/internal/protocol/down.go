package protocol

import "encoding/json"

const (
	CMD_GET_STATE        = 201 //获取状态
	CMD_GET_SOURCE_STATE = 202 //获取原始状态
	CMD_SET_STATE        = 203 //设置状态
	CMD_REBOOT_WHB       = 204 //重启对应的维护宝

	CMD_REBOOT  = 300 //重启软件
	CMD_UPGRADE = 301 //软件升级
	CMD_GETINFO = 302 //获取系统信息
	CMD_SETINFO = 303 //配置系统信息
)

type CmdTypeReq struct {
	CmdType int `json:"cmdType"`
}

type GetStateReq struct {
	CmdType int `json:"cmdType"`
	// Ip      string `json:"ip"`
	Id string `json:"id"`
}

type GetSourceStateReq struct {
	CmdType int `json:"cmdType"`
	// Ip      string `json:"ip"`
	Id string `json:"id"`
}

type StateCon struct {
	// Ip        string `json:"ip"`        // 设备ip
	Id      string `json:"id"`      // 唯一标识符
	Control bool   `json:"control"` // gpio状态
	// Control_1 int    `json:"control_1"` // gpio状态
	// Control_2 int    `json:"control_2"` // gpio状态
	// Control_3 int    `json:"control_3"` // gpio状态
	// Control_4 int    `json:"control_4"` // gpio状态
	// Release   int    `json:"release"`
}

type SetStateReq struct {
	CmdType int  `json:"cmdType"`
	UserWeb bool `json:"userweb"` //判断是否是用户web发送的控制信号
	// Release   int        `json:"release"`
	// Control   int        `json:"control"`
	Control   bool       `json:"control"` // gpio状态
	StateCons []StateCon `json:"devices"`
}

type RebootWHBReq struct {
	CmdType int `json:"cmdType"`
	// Ip      string `json:"ip"`
	Id string `json:"id"`
}

type UpgradeReq struct {
	CmdType int    `json:"cmdType"`
	FileUrl string `json:"fileUrl"`
	FileMd5 string `json:"fileMd5"`
	ShUrl   string `json:"shUrl"`
	ShMd5   string `json:"shMd5"`
	Md5Flag bool   `json:"md5Flag"`
	Version string `json:"version"`
}

type GetParaRsp struct {
	Code         int    `json:"code"`
	VersionInfo  string `json:"versionInfo"`
	PlatfromInfo string `json:"platfromInfo"`
	LanInfo      string `json:"lanInfo"`
	DeviceInfo   string `json:"deviceInfo"`
}

type SetParaReq struct {
	CmdType      int    `json:"cmdType"`
	PlatfromInfo string `json:"platfromInfo"`
	DeviceInfo   string `json:"deviceInfo"`
	LanInfo      string `json:"lanInfo"`
}

func DecodeCmd(date []byte, b interface{}) error {
	err := json.Unmarshal(date, b)
	return err
}

func EncodeCmd(b interface{}) ([]byte, error) {
	return json.Marshal(b)
}
