package mmmm

import (
	"encoding/json"
	"sort"
)

type AiModelType struct {
	MapOneToOne string `gorm:"column:ai_model_type_map_one_to_one;comment:映射关系" json:"ai_model_type_map_one_to_one"` //映射关系 映射关系
	Path        string `gorm:"column:ai_model_type_path;comment:目录" json:"ai_model_type_path"`                       // 保存路径
}

type AiModelTypeMapOneToOne struct {
	Key     int     //key值
	Value   string  //名字
	Remarks string  //说明
	Score   float64 //输出的阈值
	Draw    bool    //是否绘制

	Disable bool //是否关闭,关闭后不处理该函数相关
	PostId  uint //数据后处理的类型

	WhenReport WHENREPORTTYPE //何时上报

	AreaFormKey int //所属区域的key
}

func (o *AiModelType) Set(aiModelTypeMapOneToOne []AiModelTypeMapOneToOne) {
	if len(aiModelTypeMapOneToOne) != 0 {
		sort.Slice(aiModelTypeMapOneToOne, func(i, j int) bool {
			return aiModelTypeMapOneToOne[i].Key < aiModelTypeMapOneToOne[j].Key
		})
	}

	mbyte, err := json.Marshal(aiModelTypeMapOneToOne)
	if err == nil {
		o.MapOneToOne = string(mbyte)
	}
}

func (o *AiModelType) Get() (aiModelTypeMapOneToOne []AiModelTypeMapOneToOne) {
	json.Unmarshal([]byte(o.MapOneToOne), &aiModelTypeMapOneToOne)

	if len(aiModelTypeMapOneToOne) != 0 {
		sort.Slice(aiModelTypeMapOneToOne, func(i, j int) bool {
			return aiModelTypeMapOneToOne[i].Key < aiModelTypeMapOneToOne[j].Key
		})
	}
	return
}
