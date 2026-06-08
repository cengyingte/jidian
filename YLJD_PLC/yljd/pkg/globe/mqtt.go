package globe

const (
	//消息类型
	MSG_INIT = 0 //连接初始化

	MSG_ALARM      = 1 //设备上报
	MSG_ALARM_RESP = 2 //上报应答

	MSG_TIME_REQ  = 3 //心跳请求
	MSG_TIME_RESP = 4 //心跳应答

	MSG_CTRL      = 5 //指令下发
	MSG_CTRL_RESP = 6 //消息应答
)

type MsgPack struct {
	SerialId  string `json:"serialId"` //{parkNo}{imei}{timestamp}{msgType}
	Group     string `json:"group"`
	ParkNo    string `json:"parkNo"`
	Imei      string `json:"imei"`
	Timestamp int64  `json:"timestamp"`
	MsgType   int    `json:"msgType"`
	Sign      string `json:"sign"` //md5({serialId}{data(string)})
	Data      string `json:"data"`
}

type MsgRspData struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Text string `json:"text"`
}

type HeartbeatRsp struct {
	TimeStr string `json:"timeStr"`
}
