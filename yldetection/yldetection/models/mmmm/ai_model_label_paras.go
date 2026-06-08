package mmmm

import (
	"yldetection/user/protocol"

	"gorm.io/gorm"
)

// type Area struct {
// 	X float64 `json:"x"`
// 	Y float64 `json:"y"`
// }

type AiModelLabelPara struct {
	gorm.Model

	Code string `gorm:"column:code;comment:编码" json:"code"` // 编码

	//设置的参数
	Region string `gorm:"column:region;comment:区域名称" json:"region"` //区域名字

	Name string `gorm:"column:name;comment:名称" json:"name"` //算法的名字
	Key  int    `gorm:"column:key;comment:索引" json:"key"`   //-1代表所有算法 //AiModelTypeMapOneToOne的key值

	KeyName string `gorm:"column:keyName;comment:索引备注" json:"keyName"` //-1代表所有算法 //AiModelTypeMapOneToOne的key值
	// Points []image.Point //点位信息
	Points string `gorm:"column:points;comment:区域点位" json:"points"` //点位信息
	// Areas     []Area `gorm:"-"`                                              //点位信息
	Areas      [8]protocol.Area `gorm:"-"`                                              //点位信息
	PointsCala string           `gorm:"-"`                                              //计算后的点位信息,需要结合真实的坐标进行计算
	RealWidth  int              `gorm:"-"`                                              //当前的宽
	RealHeight int              `gorm:"-"`                                              //当前的高
	AreasType  string           `gorm:"column:areasType;comment:点位类型" json:"areasType"` //点位类型
	AreasMax   int              `gorm:"column:areasMax;comment:点位最大值" json:"areasMax"`  //点位最大值

	Width  int `gorm:"column:width;comment:参考宽" json:"width"`   //参考宽
	Height int `gorm:"column:height;comment:参考高" json:"height"` //参考高

	// AiModelID uint `gorm:"index:ai_model_id"` //对应模型的id
	// AiSceneID uint `gorm:"index:ai_scene_id"` //对应场景的id
	AiModelID uint `gorm:"column:ai_model_id;comment:对应模型的id" json:"ai_model_id"` //对应模型的id
	AiSceneID uint `gorm:"column:ai_scene_id;comment:对应场景的id" json:"ai_scene_id"` //对应场景的id

	//私有定制
	Disable bool    //是否关闭
	Score   float64 //阈值
	PostId  uint    //数据后处理的类型
}

func (detail *AiModelLabelPara) Create() error {
	if err := my_init(); err != nil {
		return err
	}
	if err := my_DB.Create(detail).Error; err != nil {
		return err
	}
	return nil
}

// 删除
func (detail *AiModelLabelPara) Delete() (uint, error) {
	if err := my_init(); err != nil {
		return 0, err
	}
	err := my_DB.Where("id = ?", detail.ID).Delete(&AiModelLabelPara{}).Error
	return detail.ID, err
}

func GetAiModelLabelParaByID(ID uint) (*AiModelLabelPara, error) {
	detail := &AiModelLabelPara{}
	if err := my_init(); err != nil {
		return detail, err
	}
	if err := my_DB.Where("id = ?", ID).First(detail).Error; err != nil {
		return nil, err
	}
	return detail, nil
}

func (detail *AiModelLabelPara) UpdateAiModelLabelPara(para string, status interface{}) error {
	if err := my_init(); err != nil {
		return err
	}
	return my_DB.Model(&detail).Update(para, status).Error
}

func (detail *AiModelLabelPara) UpdateAiModelLabelParas(paras map[string]interface{}) error {
	if err := my_init(); err != nil {
		return err
	}
	return my_DB.Model(&detail).Updates(paras).Error
}

// 删除数据
func RemoveAiModelLabelParas(ids []uint) error {
	var (
		err error
	)

	if len(ids) > 0 {
		err = my_DB.Where("id in (?)", ids).Delete(&AiModelLabelPara{}).Error
	}

	return err
}

// 根据场景获取所有
func GetAiModelLabelParaByAiSceneID(ai_scene_id uint) ([]AiModelLabelPara, error) {
	detail := []AiModelLabelPara{}
	if err := my_init(); err != nil {
		return detail, err
	}
	dbChain := my_DB.Model(&AiModelLabelPara{})
	if ai_scene_id != 0 {
		if err := dbChain.Where("ai_scene_id = ?", ai_scene_id).Find(&detail).Error; err != nil {
			return nil, err
		}
	} else {
		if err := dbChain.Find(&detail).Error; err != nil {
			return nil, err
		}
	}
	// if err := my_DB.Where("ai_scene_id = ?", ai_scene_id).Find(&detail).Error; err != nil {
	// 	return nil, err
	// }
	return detail, nil
}
