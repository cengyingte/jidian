package mmmm

import (
	"gorm.io/gorm"
)

const TableNameAiSourceDatum = "ai_source_data"

// AiSourceDatum ai加工源数据
type AiSourceDatum struct {
	gorm.Model
	TimeLocation  int64  `gorm:"column:time_location;comment:时间坐标" json:"time_location"`       // 时间坐标
	ImagePath     string `gorm:"column:image_path;comment:截图地址" json:"image_path"`             // 截图地址
	Labels        string `gorm:"column:labels;comment:标注坐标" json:"labels"`                     // 标注坐标
	SceneCameraID string `gorm:"column:scene_camera_id;comment:场景相机id" json:"scene_camera_id"` // 场景相机id
	ModelID       string `gorm:"column:model_id;comment:算法id" json:"model_id"`                 // 算法id
	ModelCode     string `gorm:"column:model_code;comment:算法编号" json:"model_code"`             // 算法编号
	SceneCode     string `gorm:"column:scene_code;comment:场景编码" json:"scene_code"`             // 场景编码
}

// TableName AiSourceDatum's table name
func (*AiSourceDatum) TableName() string {
	return TableNameAiSourceDatum
}

// add
func (detail *AiSourceDatum) Create() error {

	if err := my_init(); err != nil {
		return err
	}

	if err := my_DB.Create(detail).Error; err != nil {
		return err
	}
	return nil
}

// 删除
func (detail *AiSourceDatum) Delete() (uint, error) {
	if err := my_init(); err != nil {
		return 0, err
	}
	err := my_DB.Where("id = ?", detail.ID).Delete(&AiSourceDatum{}).Error
	return detail.ID, err
}
