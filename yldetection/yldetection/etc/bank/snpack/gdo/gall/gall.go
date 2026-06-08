package gall

import "encoding/json"

type Gall interface {
}

type DetectionInfo struct {
	TaskId                string `json:"task_id"`                  //任务id, 0检测、1车牌识别、2关键点识别等
	ModelRepositoryOrPath string `json:"model_repository_or_path"` //模型路径，如果是目录，程序会自动选择目录下最新的模型
	IsInt8                bool   `json:"int8"`                     //int8: 默认为false。确保onnx模型为int8的格式，才指定为true。                     //位置信息
	// UseTracker            bool   `json:"use_tracker"`              //use_tracker: 是否启用跟踪，默认false
	// UseTracker int    `json:"use_tracker"` //use_tracker: 是否启用跟踪，默认false
	UseTracker string `json:"use_tracker"` //use_tracker: 是否启用跟踪，默认false
	DeviceId   string `json:"device_id"`   //默认0

	UseFaceFeature bool `json:"use_face_feature"` //使用人脸特征

	TrackFrateRate string `json:"track_frate_rate"` //追踪频率 默认0
}

func EncodePack(m interface{}) []byte {
	d, _ := json.Marshal(m)
	return d
}

func EncodePackIndent(m interface{}) []byte {
	d, _ := json.MarshalIndent(m, "", "\t")
	return d
}

func DecodeCmd(date []byte, b interface{}) error {
	err := json.Unmarshal(date, b)
	return err
}
