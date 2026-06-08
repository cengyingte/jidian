package flow

type JSONData struct {
	Cells []Cells `json:"cells"`
}

type TerminalData struct {
	Cell string `json:"cell"`
	Port string `json:"port"`
}

type Cells struct {
	Source TerminalData `json:"source,omitempty"`
	Target TerminalData `json:"target,omitempty"`
	Shape  string       `json:"shape,omitempty"`

	Id       string      `json:"id,omitempty"`
	CellType string      `json:"type,omitempty"`
	Data     interface{} `json:"data,omitempty"`
}

const (
	Shape_EDGE string = "edge"
	//和其他
)

const (
	CellType_ApiServer string = "ApiServer" //api服务器

	CellType_CameraTask    string = "CameraTask"    //摄像头
	CellType_DetectionNode string = "DetectionNode" //目标检测
	CellType_DataTask      string = "DataTask"      //数据处理节点
	CellType_StreamTask    string = "StreamTask"    //流输出

	CellType_HttpRequest string = "HttpRequest" //http请求节点
	CellType_decision    string = "decision"    //decision判断器

	CellType_FilterateTask string = "FilterateTask" //过滤器

	CellType_SaveImageTask   string = "SaveImageTask" //图片保存
	CellType_AddTimeTaskTask string = "AddTimeTask"   //时间水印添加

	CellType_DeviceNode string = "DeviceNode" //主设备
	CellType_NodeNode   string = "NodeNode"   //节电设备

	CellType_RmqTask  string = "RmqTask"  //mq
	CellType_RmqTask2 string = "RmqTask2" //mq2

	CellType_ResultTask string = "ResultTask" //结果的二次识别

	CellType_CloudDetectionNode string = "CloudDetectionNode" //云端下发的模型

	CellType_AssociationNode string = "AssociationNode" //数据关联分析节点
)
