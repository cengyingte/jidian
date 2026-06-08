package flow

import "encoding/json"

type DataCameraTask struct {
	Id_str   string `json:"id"`
	ID       uint   `json:"ID"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Interval int    `json:"interval"`
}
type DataAPITask struct {
	Id_str string `json:"id"`
	ID     uint   `json:"ID"`
	Code   string `json:"code"`
	Name   string `json:"name"`
}

type DataDetectionNode struct {
	Id_str    string `json:"id"`
	ID        uint   `json:"ID"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Version   string `json:"version"`
	Interval  int    `json:"interval"`
	Paras     string `json:"paras"`
	NoTrack   bool   `json:"NoTrack"`
	TrackType int    `json:"TrackType"`
	ImageType int    `json:"ImageType"`
	AiModelId int    `json:"ai_model_id"` //模型
}

type DataDataTask struct {
	Id_str string `json:"id"`
	ID     uint   `json:"ID"`
	Code   string `json:"code"`
	Name   string `json:"name"`
}

type DataStreamTask struct {
	Id_str   string `json:"id"`
	ID       uint   `json:"ID"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Interval int    `json:"interval"`
	Paras    string `json:"paras"`
}

type DataHttpReqTaskHandler struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}
type DataHttpReqTask struct {
	Id_str    string                   `json:"id"`
	ID        uint                     `json:"ID"`
	Code      string                   `json:"code"`
	Name      string                   `json:"name"`
	Interval  int                      `json:"interval"`
	Url       string                   `json:"url"`
	Method    string                   `json:"method"`
	Params    []DataHttpReqTaskHandler `json:"params"`
	Headers   []DataHttpReqTaskHandler `json:"headers"`
	Bodys     []DataHttpReqTaskHandler `json:"bodys"`
	Responses []DataHttpReqTaskHandler `json:"responses"`
	Body      string                   `json:"body"`
	// Paras string `json:"paras"`
}

type DataSelectReqTask struct {
	Id_str        string `json:"id"`
	ID            uint   `json:"ID"`
	Code          string `json:"code"`
	Name          string `json:"name"`
	Interval      int    `json:"interval"`
	ConditionList []any  `json:"conditionList"`
}

type DataFilterateTask struct {
	Id_str   string `json:"id"`
	ID       uint   `json:"ID"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Interval int    `json:"interval"`
	Paras    string `json:"paras"`
}

type DataAddTimeTask struct {
	Id_str    string `json:"id"`
	ID        uint   `json:"ID"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Interval  int    `json:"interval"`
	ImageType int    `json:"ImageType"`
	Paras     string `json:"paras"`
}

type DataSaveImageTask struct {
	Id_str    string `json:"id"`
	ID        uint   `json:"ID"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Interval  int    `json:"interval"`
	ImageType int    `json:"ImageType"`
	SaveDb    int    `json:"SaveDb"`
	Paras     string `json:"paras"`
}

type DataRmqTask struct {
	Id_str   string `json:"id"`
	ID       uint   `json:"ID"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Interval int    `json:"interval"`
	Paras    string `json:"paras"`
}

type DataRuslutTask struct {
	Id_str   string `json:"id"`
	ID       uint   `json:"ID"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Interval int    `json:"interval"`
}

// 关联任务节点数据结构
type AssociationItem struct {
	Key         int    `json:"key"`         // 检测项的Key
	Name        string `json:"name"`        // 检测项的名称
	Role        string `json:"role"`        // 角色: primary(主要项) 或 secondary(次要项)
	Priority    int    `json:"priority"`    // 优先级
	SuccessWord string `json:"successWord"` // 成功修饰词
	FailureWord string `json:"failureWord"` // 失败修饰词
}

// 关联组数据结构
type AssociationGroup struct {
	Id                          int64             `json:"id"`                                    // 唯一ID
	Name                        string            `json:"name"`                                  // 关联组名称
	ReportType                  string            `json:"reportType"`                            // 关联报告类型
	MainKey                     string            `json:"mainKey,omitempty"`                     // 主键
	Items                       []AssociationItem `json:"items"`                                 // 检测项列表
	MainCacheDetectIntervalTime int64             `json:"mainCacheDetectIntervalTime,omitempty"` // 主键缓存检测间隔时间(毫秒)
	SubCacheClearIntervalTime   int64             `json:"subCacheClearIntervalTime,omitempty"`   // 子键缓存清除间隔时间(毫秒)
	MainSubMaxDetectTimeDiff    int64             `json:"mainSubMaxDetectTimeDiff,omitempty"`    // 主子键最大检测时间差(毫秒)
	MainCacheDetectMaxNum       int64             `json:"mainCacheDetectMaxNum,omitempty"`       // 主键缓存检测最大次数
	ReportSuccess               bool              `json:"reportSuccess,omitempty"`               // 关联成功上报
	ReportFailure               bool              `json:"reportFailure,omitempty"`               // 关联失败上报
	MergeReport                 bool              `json:"mergeReport,omitempty"`                 // 合并上报
}

// 关联任务节点数据结构
type DataAssociationNode struct {
	Id_str                      string             `json:"id"`                          // 节点ID
	ID                          uint               `json:"ID"`                          // 数据库ID
	Code                        string             `json:"code"`                        // 关联任务编码
	Name                        string             `json:"name"`                        // 关联任务名称
	Description                 string             `json:"description"`                 // 关联任务描述
	AssociationGroups           []AssociationGroup `json:"associationGroups"`           // 关联组列表
	Data                        interface{}        `json:"data"`                        // 已序列化的关联组数据
	AssociationClearCacheTime   int                `json:"associationClearCacheTime"`   // 关联服务清除检测项缓存时间(秒)
	AssociationImgCacheInterval int                `json:"associationImgCacheInterval"` // 关联服务图片缓存间隔(毫秒)
	AssociationImgCacheNum      int                `json:"associationImgCacheNum"`      // 关联服务图片缓存数量
}

func JSONEncode(data interface{}) []byte {
	d, _ := json.Marshal(data)

	return d
}

// JSONDecode JSONDecode
func JSONDecode(data []byte, obj interface{}) error {
	return json.Unmarshal(data, obj)
}
