package protocol

// type NodeInfo struct {
// 	Live  bool              //是否在线
// 	Node  *models.NodeTable //信息表
// 	Count int               //低下几个reg
// }

// type DeviceInfo struct {
// 	Live   bool                //是否在线
// 	Device *models.DeviceTable //信息表
// 	Count  int                 //低下几个node
// }
type ControlInfo_t struct {
	RegUserdata string `json:"register_userdata"` //唯一标识符
	Exceptvalue string `json:"except_value"`      //值
}

type ControlInfos_t struct {
	ControlInfos []ControlInfo_t
	Count        int //低下几个信息
	Priority     int //越低优先级越高
}

// type WebControl struct {
// 	DeviceUser  string `json:"device_user"`  //设备信息
// 	RegUserdata string `json:"reg_user"`     //reg的信息
// 	Exceptvalue string `json:"except_value"` //期望值
// }
