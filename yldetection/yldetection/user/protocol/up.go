package protocol

import "encoding/json"

const (
	// D_ProductId = "luxunxiaozhan"

	D_Node_Reg    = 0 //设备注册
	D_Node_Upload = 1 //设备信息上传

	D_Node_Download = 2 //设备信息下传

	D_Node_Heart = 3 //设备心跳上传

	D_Node_GPS = 10 //设备gps信息上报

	D_Node_MP4     = 11 //设备MP4消息请求
	D_Node_MP4_RSP = 12 //设备MP4消息请求

	D_Node_Data = 13 //数据

	D_Node_AI_START = 3001 //开始识别
	D_Node_AI_STOP  = 3002 //结束识别

	D_Node_AI_MODEL_REQ = 3003 //模型下发
	D_Node_AI_MODEL_RSP = 3004 //模型拉取完成应答

	D_Node_CLOUD_MODEL_REQ = 3005 //云端模型

	D_Node_Rsp = 99 //设备信息应答
)

// type RegCon struct {
// 	// RegDef   string `json:"reg_def"`
// 	RegLable string `json:"reg_lable"` //操作的标签值
// 	// RegValue string `json:"reg_value"` //当前值
// 	RegValue string `json:"status"` //当前值

// 	UpStatus string `json:"up_status"` //上报的标识符

// 	RegLimit string `json:"reg_limit"` //权限 读，写，读写
// 	RegCan   string `json:"reg_can"`   //允许操作的值

// 	RegDescription string `json:"reg_description"`
// }

type NodeBase struct {
	SerialId  string `json:"serial_id"`
	CmdType   int    `json:"cmdType"`   // 设备上报信息的类型
	ClientId  string `json:"clientId"`  // 设备ID
	ProductId string `json:"productId"` // 产品ID

	Live     string `json:"live,omitempty"`     // 是否存活
	DeviceId string `json:"deviceId,omitempty"` //具体是哪个设备
}

type NodeCon struct {
	NodeBase
	// Live string `json:"live"` // 是否存活
}

type NodeGetMp4 struct {
	NodeBase

	TaskId     string `json:"taskId"`     // 任务Id
	Start      int64  `json:"start"`      // 开始时间戳 按秒
	End        int64  `json:"end"`        // 结束时间戳 按秒
	Url        string `json:"url"`        // 附件地址
	Stream     string `json:"stream"`     // 码流名字  传空默认主码流,辅助流为subStream,主码流mainStream
	Percentage int    `json:"percentage"` //压缩比例 0-100 不传默认80
}

type NodeGetMp4Rsp struct {
	NodeBase

	TaskId     string `json:"taskId"` // 任务Id
	Message    string `json:"message"`
	Stream     string `json:"stream"`
	ErrMessage string `json:"errMessage"`
}

type NodeCon_GPS struct {
	NodeBase
	// Live string `json:"live"` // 是否存活

	// Time      nmea.Time `json:"time"`      // Time Stamp
	Current   int     `json:"current"`   // 1:当前 2:历史数据
	Time      string  `json:"time"`      // Time Stamp
	Latitude  float64 `json:"latitude"`  // 纬度 Latitude.
	Longitude float64 `json:"longitude"` // 经度 Longitude.
	Altitude  float64 `json:"heigh"`     // 海拔高度 Horizontal dilution of precision.
	Speed     float64 `json:"speed"`     // 时速 km/h Speed

	FixQuality    string  `json:"fixQuality"`    // Quality of fix.
	NumSatellites int64   `json:"numSatellites"` // Number of satellites in use.
	HDOP          float64 `json:"hDOP"`          // Horizontal dilution of precision.
	Separation    float64 `json:"separation"`    // Geoidal separation
	DGPSAge       string  `json:"dGPSAge"`       // Age of differential GPD data.
	DGPSId        string  `json:"dGPSId"`        // DGPS reference station ID.
}

// 关联任务中的检测项
type AssociationItem struct {
	Name        string `json:"name"`        // 检测项名称
	MatchType   string `json:"matchType"`   // 关联类型
	Role        string `json:"role"`        // 角色: primary(主要项) 或 secondary(次要项)
	SuccessWord string `json:"successWord"` // 成功修饰词
	FailureWord string `json:"failureWord"` // 失败修饰词
}

type Area struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type WhenReport_t struct {
	Name      string `json:"name"`       // 名字  是什么类型的规则
	RulesName string `json:"rules_name"` // 上报覆盖的名字

	DetectTime   int64 `json:"DetectTime,omitempty"`   //检测时间（毫秒），不同后处理类别下代表的意义不同
	DetectMaxCnt int64 `json:"DetectMaxCnt,omitempty"` //最大检测次数

	ImgCacheInterval int64 `json:"ImgCacheInterval,omitempty"` //后处理服务图片缓存间隔（毫秒）
	ImgCacheNum      int64 `json:"ImgCacheNum,omitempty"`      //后处理服务图片缓存数量

	AreasName   string `gorm:"column:AreasName;comment:区域名称" json:"AreasName"`    //区域名称
	AreasMax    int    `gorm:"column:areasMax;comment:点位最大值" json:"areasMax"`     //点位最大值
	AreasType   string `gorm:"column:areasType;comment:点位类型" json:"areasType"`    //点位类型
	Areas       []Area `gorm:"-"`                                                 //点位信息
	AreasWidth  int    `gorm:"column:areasWidth;comment:参考宽" json:"areasWidth"`   //参考宽
	AreasHeight int    `gorm:"column:areasHeight;comment:参考高" json:"areasHeight"` //参考高

	Items []AssociationItem `json:"items"`
}

type ModelTag_t struct {
	Name        string         `json:"name"`         // 名字
	Confidence  float64        `json:"confidence"`   // 阈值
	DisableDraw bool           `json:"disable_draw"` //禁止绘制
	WhenReport  []WhenReport_t `json:"when_report"`  // 上报方式
}

type ModelDetail_t struct {
	ModelCode    string       `json:"modelCode"`    // 算法ID
	UnuseTracker int          `json:"unuseTracker"` // 禁止使用跟踪
	Skip         int          `json:"skip"`         //跳帧 默认0
	ModelTag     []ModelTag_t `json:"modelTag"`     // 标签
}

type NodeAiControl struct {
	NodeBase

	TaskId string `json:"taskId"` // 任务Id
	// ModelCode []string `json:"modelCode"` // 算法ID,放空即全部
	ModelCode   string          `json:"modelCode"` // 算法ID,放空即全部 用逗号隔开
	ModelDetail []ModelDetail_t `json:"modelDetail"`
}

type NodeAiControlRsp struct {
	NodeBase
	Message string `json:"message"`
}

type NodeAiModel struct {
	NodeBase

	CommandId string `json:"commandId"` // 命令ID
	ModelCode string `json:"modelCode"` // 模型编码
	ModelUrl  string `json:"modelUrl"`  //模型下载地址
}

type NodeAiModelRsp struct {
	NodeBase
	CommandId  string `json:"commandId"`  // 命令ID
	Success    bool   `json:"success"`    //是否成功
	ErrMessage string `json:"errMessage"` //异常
}

type NodeRsp struct {
	NodeBase
	Message string `json:"message"`
}

type NodeCon_Data struct {
	NodeBase

	Data string `json:"data"`
	//Data any `json:"data"`
}

func DecodeCmd(date []byte, b interface{}) error {
	err := json.Unmarshal(date, b)
	return err
}

func EncodeCmd(b interface{}) ([]byte, error) {
	return json.Marshal(b)
}

func EncodeCmdStr(b interface{}) []byte {
	res, _ := json.Marshal(b)
	return res
}
