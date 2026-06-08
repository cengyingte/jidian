package protocol

const (
	D_Node_Reg    = 0 //设备注册
	D_Node_Upload = 1 //设备信息上传

	D_Node_Download = 2 //设备信息下传

	D_Node_Heart = 3 //设备心跳上传

	D_Node_Rsp = 99 //设备信息应答
)

type RegCon struct {
	// RegDef   string `json:"reg_def"`
	RegLable string `json:"reg_lable"` //操作的标签值
	// RegValue string `json:"reg_value"` //当前值
	RegValue string `json:"status"` //当前值

	UpStatus string `json:"up_status"` //上报的标识符

	RegLimit string `json:"reg_limit"` //权限 读，写，读写
	RegCan   string `json:"reg_can"`   //允许操作的值

	Unit string `json:"unit"` // 单位
	// Factor float32 `json:"factor"` // 系数 不配置默认为1
	Factor float64 `json:"factor"` // 系数 不配置默认为1

	RegDescription string `json:"reg_description"`
}

type NodeCon struct {
	SerialId string `json:"serial_id"`
	CmdType  int    `json:"cmdType"`  // 设备上报信息的类型
	ClientId string `json:"clientId"` // 设备ID

	NodeDescription string `json:"description"` // 设备描述
	// NodeUserdata    string `json:"node_userdata"`
	NodeUserdata string `json:"deviceId"`

	FormIndex string `json:"form_index"` // 设备类型所属
	Live      string `json:"live"`       // 是否存活

	RegCons []RegCon `json:"reg_cons"` //寄存器注册值
}

type NodeRsp struct {
	SerialId string `json:"serial_id"`
	CmdType  int    `json:"cmdType"`  // 设备上报信息的类型
	ClientId string `json:"clientId"` // 设备ID
	Message  string `json:"message"`
}

// const (
// 	D_DeviceReg  = 0 //设备注册
// 	D_DeviceCon  = 1 //gpio原始状态上传
// 	D_DeviceGpio = 2 //gpio原始状态上传
// )

// type DeviceLive struct {
// 	CmdType int    `json:"cmdType"` // 设备上报信息的类型
// 	Ip      string `json:"ip"`      // 设备ip
// 	Id      string `json:"id"`      // 唯一标识符
// 	Status  string `json:"status"`  // 状态
// }

// type DeviceCons struct {
// 	CmdType    int         `json:"cmdType"`    // 设备上报信息的类型
// 	DeviceCons []DeviceCon `json:"DeviceCons"` // 设备的详细信息
// }

// type DeviceCon struct {
// 	Ip     string `json:"ip"`     // 设备ip
// 	Id     string `json:"id"`     // 唯一标识符
// 	Status string `json:"status"` // 状态
// 	// Control_1     int    `json:"control_1"` // gpio状态
// 	// Control_2     int    `json:"control_2"` // gpio状态
// 	// Control_3     int    `json:"control_3"` // gpio状态
// 	// Control_4     int    `json:"control_4"` // gpio状态
// 	// Mode_1        int    `json:"mode_1"`    // gpio状态
// 	// Mode_2        int    `json:"mode_2"`    // gpio状态
// 	// Mode_3        int    `json:"mode_3"`    // gpio状态
// 	// Mode_4        int    `json:"mode_4"`    // gpio状态
// 	// Num           int    `json:"num"`
// 	// PositiveClose int    `json:"positive_close"` // 状态
// 	Loudian float32 //漏电电流

// 	A_Used          bool
// 	A_Dianliu       float32 //电流
// 	A_Dianya        float32 //电压
// 	A_Yongdianliang float32 //用电量
// 	A_Wendu         float32 //温度

// 	B_Used          bool
// 	B_Dianliu       float32 //电流
// 	B_Dianya        float32 //电压
// 	B_Yongdianliang float32 //用电量
// 	B_Wendu         float32 //温度

// 	C_Used          bool
// 	C_Dianliu       float32 //电流
// 	C_Dianya        float32 //电压
// 	C_Yongdianliang float32 //用电量
// 	C_Wendu         float32 //温度
// }

// // type Selfdevicecon struct {
// // 	Index int `json:"index"`
// // 	DeviceCon
// // }

// type DeviceGpios struct {
// 	CmdType     int          `json:"cmdType"`     // 设备上报信息的类型
// 	DeviceGpios []DeviceGpio `json:"deviceGpios"` // 唯一标识符
// }

// type DeviceGpio struct {
// 	Ip            string `json:"ip"`       // 设备ip
// 	Id            string `json:"id"`       // 唯一标识符
// 	Status        string `json:"status"`   // 状态
// 	Output_1      int    `json:"output_1"` // gpio状态
// 	Output_2      int    `json:"output_2"` // gpio状态
// 	Output_3      int    `json:"output_3"` // gpio状态
// 	Output_4      int    `json:"output_4"` // gpio状态
// 	Output_5      int    `json:"output_5"` // gpio状态
// 	Output_6      int    `json:"output_6"` // gpio状态
// 	Output_7      int    `json:"output_7"` // gpio状态
// 	Output_8      int    `json:"output_8"` // gpio状态
// 	Input_1       int    `json:"input_1"`  // gpio状态
// 	Input_2       int    `json:"input_2"`  // gpio状态
// 	Input_3       int    `json:"input_3"`  // gpio状态
// 	Input_4       int    `json:"input_4"`  // gpio状态
// 	Input_5       int    `json:"input_5"`  // gpio状态
// 	Input_6       int    `json:"input_6"`  // gpio状态
// 	Input_7       int    `json:"input_7"`  // gpio状态
// 	Input_8       int    `json:"input_8"`  // gpio状态
// 	Num           int    `json:"num"`
// 	PositiveClose int    `json:"positive_close"` // 状态
// }
