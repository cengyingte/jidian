package protocol

import "time"

//抽烟，或者其他局部检测
type DetResults struct {
	Box         []float64 `json:"box"`         //位置信息，需要判断是否在里面
	Class_label int       `json:"class_label"` //类型
	Score       float64   `json:"score"`       //置信度
	Used        bool      `json:"used"`        //已经被使用过了
}

type PoseResults struct {
	Id    int       `json:"id"`    //追踪id 唯一id
	Box   []float64 `json:"box"`   //位置信息 左上角，右下角
	Pose  []float64 `json:"pose"`  //姿势检测点 51个点 x,y pose
	Score float64   `json:"score"` //置信度
}

//动作类型
type GcnResults struct {
}

type GeneralInfo struct {
	// Id int `json:"id"` //追踪id
	Id_s string `json:"id"` //追踪id

	Box      []float64 `json:"box"`      //位置信息
	Pose     []float64 `json:"pose"`     //姿势检测点 51个点 x,y pose
	Score    float64   `json:"score"`    //置信度
	Event    string    `json:"event"`    //事件名称
	SubEvent string    `json:"subevent"` //子事件名称(预留)
	// SubScore       string    `json:"Subscore"`   //子事件名称置信度(预留)
	Smoking        bool   `json:"smoking"`    //抽烟事件
	PickUp         bool   `json:"pickup"`     //拿货事件
	Enterlocaltime string `json:"entertime"`  //进入时间
	Outlocaltime   string `json:"outtime"`    //出去时间
	RegionId       int    `json:"region"`     //区域id -1:未驶过任意区域（默认）(根据点位计算)
	RegionName     string `json:"regionname"` //区域名字
	//活体检测
	FirstX, FirstY float64 //最初的位移位置
	MoveDis        float64 `json:"movedis"`  //移动距离 (根据点位计算)
	IsLiving       bool    `json:"isLiving"` //活体
}

// type PensonInfo struct {
// 	Is_static   int `json:"is_static"`   //是否静止
// 	Is_overtime int `json:"is_overtime"` //是否滞留
// }

type CameraInfo struct {
	CameraID string `json:"cameraID"` //摄像头编号
}

type EventInfo struct {
	// CameraInfo
	GeneralInfo
	// PensonInfo
	UpTime       time.Time //刷新时间
	SaveTime     time.Time //保存的时间,用来去重
	FirstAddTime string    //第一次添加的时间
}

type SourceInfo struct {
	DetResultsArry  []DetResults  `json:"det_results"`  //局部检测检测
	PoseResultsArry []PoseResults `json:"pose_results"` //人员和关节点
	GcnResultsArry  []GcnResults  `json:"gcn_results"`  //分类器
}

type EventsInfo struct {
	// DetResultsArry  []DetResults  `json:"det_results"`  //局部检测检测
	// PoseResultsArry []PoseResults `json:"pose_results"` //人员和关节点
	// GcnResultsArry  []GcnResults  `json:"gcn_results"`  //分类器
	SourceInfo
	Events      []EventInfo `json:"events"`      //所有事件刷新的时间
	RefreshTime time.Time   `json:"refreshtime"` //整体事件
	FreshTime   int         `json:"freshTime"`   //回调的帧数
}

// type TargetInfo struct {
// 	Id      int       `json:"id"`      //识别id
// 	ClassID int       `json:"classID"` //种类
// 	Box     []float32 `json:"box"`     //位置信息
// 	Score   float32   `json:"score"`   //置信度
// }

// type TargetRec struct {
// 	Num         int          `json:"num"`
// 	TargetInfos []TargetInfo `json:"targetInfo"`
// 	Time        string       `json:"time,omitempty"`
// }

type Attribute struct {
	Age                      string `json:"age,omitempty"`                          //年龄
	Gender                   string `json:"gender,omitempty"`                       //性别
	HairLength               string `json:"hair length,omitempty"`                  //头发长度
	ColorOfUpBodyClothing    string `json:"color of upper-body clothing,omitempty"` //上半身的颜色
	LengthOfSleeve           string `json:"length of sleeve,omitempty"`             //袖子长度
	WearingGlasses           string `json:"wearing glasses,omitempty"`              //是否带眼镜
	WearingTrousers          string `json:"wearing trousers,omitempty"`             //是否裤子
	ColorOfLowerBodyClothing string `json:"color of lower-body clothing,omitempty"` //下半身的颜色

	CarryingBag     string `json:"carrying bag,omitempty"`      //手提行李箱
	WearingHat      string `json:"wearing hat,omitempty"`       //是否戴帽子
	UpperClothType  string `json:"upper cloth type,omitempty"`  //上半身类型
	LowerClothType  string `json:"lower cloth type,omitempty"`  //下半身类型
	WearingShorts   string `json:"wearing shorts,omitempty"`    //穿着短裤
	WearingLongCoat string `json:"wearing long coat,omitempty"` //穿着长外套
	WearingBoots    string `json:"wearing boots,omitempty"`     //穿着靴子
	WearingDress    string `json:"wearing dress,omitempty"`     //穿着连衣裙
}
type BoxInfo struct {
	Box []float64
	T   time.Time
}

type TargetInfo struct {
	Id      int       `json:"track_id"`    //识别id
	ClassID int       `json:"class_label"` //种类  安检员：0；保洁员：1；乘客：2；遗落物：3
	Box     []float64 `json:"box"`         //位置信息
	Score   float32   `json:"score"`       //置信度

	Attribute   Attribute `json:"attribute,omitempty"`    //结构化的一些属性
	FaceFeature []float64 `json:"face_feature,omitempty"` //人脸特征

	PlateNO    string `json:"plateNO,omitempty"`    //车牌号
	PlateColor string `json:"plateColor,omitempty"` //车牌颜色
}

type TargetRec struct {
	Num         int          `json:"results_length"`
	TargetInfos []TargetInfo `json:"results"`
	Time        string       `json:"time,omitempty"`
}

type TargetInfoString struct {
	Id      int       `json:"track_id"`    //识别id
	ClassID string    `json:"class_label"` //种类  安检员：0；保洁员：1；乘客：2；遗落物：3
	Box     []float64 `json:"box"`         //位置信息
	Score   float32   `json:"score"`       //置信度

	Attribute   Attribute `json:"attribute,omitempty"`    //结构化的一些属性
	FaceFeature []float64 `json:"face_feature,omitempty"` //人脸特征
}

type TargetRecString struct {
	Num         int                `json:"results_length"`
	TargetInfos []TargetInfoString `json:"results"`
	Time        string             `json:"time,omitempty"`
}

const Main_biterate = (6144000)
const Sub_biterate = (819200)

const Main_stream = "main_ai"
const Sub_stream = "sub_ai"
