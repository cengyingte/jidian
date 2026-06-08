package protocol

type ReqProtocol struct {
	MsgId   int    `json:"msgId"`   // 信息的唯一标识符
	IpPort  string `json:"ipPort"`  // ip和端口
	Ip      string `json:"ip"`      // ip
	ReqType string `json:"reqtype"` // 请求的消息类别
	Data    []byte `json:"data"`    // 自定义数据地址
}

type RspProtocol struct {
	MsgId    int    `json:"msgId"`    // 信息的唯一标识符
	IpPort   string `json:"ipPort"`   // ip和端口
	Ip       string `json:"ip"`       // ip
	RspType  string `json:"rsptype"`  // 应答的消息类别
	CmdType  int    `json:"cmdtype"`  // 命令类型
	DeviceId string `json:"deviceId"` // 设备id
	Data     []byte `json:"data"`     // 自定义数据地址
}

const (
	Server_write_event      = "write_event"
	Server_disconnect_event = "disconnect_event"
)

const (
	TcpS_connect_rsp    = "server_accept_successful"
	TcpS_read_rsp       = "ReadFromTcpS"
	TcpS_disconnect_rsp = "disconnect_successful"
)

const (
	Server_Cmd_Heart        = 0
	Server_Cmd_Control      = 1
	Server_Cmd_CMD_ONE      = 2
	Server_Cmd_CMD_TWO      = 3
	Server_Cmd_registration = 4
	Server_Cmd_error        = 5
	Server_Cmd_data         = 6
)
