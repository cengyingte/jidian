package mmmm

import (
	"encoding/json"

	"gorm.io/gorm"
)

const TableNameAiModelLabel = "ai_model_label"

// AiModelLabel 模型label
type AiModelLabel struct {
	gorm.Model

	Name string `gorm:"column:name;comment:名称" json:"name"` // 名称
	Code string `gorm:"column:code;comment:编码" json:"code"` // 编码

	// Labels string `gorm:"column:labels;comment:算法区域" json:"labels"` // 算法区域
	Paras     string `gorm:"column:paras;comment:参数信息" json:"paras"` // 参数信息
	Interval  int    //几帧才进行一次识别
	NoTrack   bool   `gorm:"column:NoTrack;comment:是否关闭追踪" json:"NoTrack"`   //是否关闭追踪
	TrackType int    `gorm:"column:TrackType;comment:追踪类型" json:"TrackType"` //追踪类型
	ImageType int    `gorm:"column:ImageType;comment:图片类型" json:"ImageType"` //图片类型
	SaveDb    int    `gorm:"column:SaveDb;comment:保存数据库" json:"SaveDb"`      //保存数据库

	Remarks string `gorm:"column:remarks;comment:备注信息" json:"remarks"`                // 备注信息
	DelFlag string `gorm:"column:del_flag;comment:逻辑删除标记(0:显示,1:隐藏)" json:"del_flag"` // 逻辑删除标记(0:显示,1:隐藏)

	AiModelID uint `gorm:"index:ai_model_id"` //对应模型的id

	Num       int  `gorm:"column:num;comment:顺序" json:"num"` // 顺序
	AiSceneID uint `gorm:"index:ai_scene_id"`                //对应场景的id
}

func (*AiModelLabel) TableName() string {
	return TableNameAiModelLabel
}

// add
func (detail *AiModelLabel) Create() error {
	if err := my_init(); err != nil {
		return err
	}
	if err := my_DB.Create(detail).Error; err != nil {
		return err
	}
	return nil
}

// 删除
func (detail *AiModelLabel) Delete() (uint, error) {
	if err := my_init(); err != nil {
		return 0, err
	}
	err := my_DB.Where("id = ?", detail.ID).Delete(&AiModelLabel{}).Error
	return detail.ID, err
}

func GetAiModelLabelByID(ID uint) (*AiModelLabel, error) {
	detail := &AiModelLabel{}
	if err := my_init(); err != nil {
		return detail, err
	}
	if err := my_DB.Where("id = ?", ID).First(detail).Error; err != nil {
		return nil, err
	}
	return detail, nil
}

func (detail *AiModelLabel) UpdateAiModelLabel(para string, status interface{}) error {
	if err := my_init(); err != nil {
		return err
	}
	return my_DB.Model(&detail).Update(para, status).Error
}

func (detail *AiModelLabel) UpdateAiModelLabels(paras map[string]interface{}) error {
	if err := my_init(); err != nil {
		return err
	}
	return my_DB.Model(&detail).Updates(paras).Error
}

func GetAiModelLabelByAiSceneID2Order(ai_scene_id uint, num int) (*AiModelLabel, error) {
	detail := &AiModelLabel{}
	if err := my_init(); err != nil {
		return detail, err
	}
	if err := my_DB.Where("ai_scene_id = ? and num = ?", ai_scene_id, num).First(detail).Error; err != nil {
		return nil, err
	}
	return detail, nil
}

func GetAiModelLabelByAiSceneID2AiModelID(ai_scene_id uint, ai_model_id uint) (*AiModelLabel, error) {
	detail := &AiModelLabel{}
	if err := my_init(); err != nil {
		return detail, err
	}
	if err := my_DB.Where("ai_scene_id = ? and ai_model_id = ?", ai_scene_id, ai_model_id).First(detail).Error; err != nil {
		return nil, err
	}
	return detail, nil
}

func GetAiModelLabelByAiSceneID(ai_scene_id uint) ([]AiModelLabel, error) {
	detail := []AiModelLabel{}
	if err := my_init(); err != nil {
		return detail, err
	}
	if err := my_DB.Where("ai_scene_id = ?", ai_scene_id).Find(&detail).Error; err != nil {
		return nil, err
	}
	return detail, nil
}

func DeleteAiModelLabelByAiSceneID(ai_scene_id uint) error {
	if err := my_init(); err != nil {
		return err
	}
	if err := my_DB.Where("ai_scene_id = ?", ai_scene_id).Delete(&AiModelLabel{}).Error; err != nil {
		return err
	}

	return nil
}

// func (o *AiModelLabel) Set(aiModelLabelPara []AiModelLabelPara) {
// 	mbyte, err := json.Marshal(aiModelLabelPara)
// 	if err == nil {
// 		o.Paras = string(mbyte)
// 	}
// }

func (o *AiModelLabel) Get(ai_scene_id uint) (aiModelLabelPara []AiModelLabelPara) {
	// json.Unmarshal([]byte(o.Paras), &aiModelLabelPara)
	// //每个点位重新赋值
	// for i := 0; i < len(aiModelLabelPara); i++ {
	// 	json.Unmarshal([]byte(aiModelLabelPara[i].Points), &aiModelLabelPara[i].Areas)
	// }

	all_aiModelLabelPara, _ := GetAiModelLabelParaByAiSceneID(ai_scene_id)
	for i := 0; i < len(all_aiModelLabelPara); i++ {
		if all_aiModelLabelPara[i].Code == o.Code {
			json.Unmarshal([]byte(all_aiModelLabelPara[i].Points), &all_aiModelLabelPara[i].Areas)
			aiModelLabelPara = append(aiModelLabelPara, all_aiModelLabelPara[i])
		}
	}

	return aiModelLabelPara
}

type AiModelLabelParaWithStream struct {
	Stream_1 bool `json:"stream_1"`
	Stream_2 bool `json:"stream_2"`
	Stream_3 bool `json:"stream_3"`
	Stream_4 bool `json:"stream_4"`
}

func (o *AiModelLabel) GetAiModelLabelParaWithStream() (aiModelLabelPara AiModelLabelParaWithStream) {
	json.Unmarshal([]byte(o.Paras), &aiModelLabelPara)
	return
}
