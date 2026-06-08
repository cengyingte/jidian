package mmmm

import (
	"gorm.io/gorm"
)

// 流媒体记录
type AiStream struct {
	gorm.Model

	Name string `gorm:"column:name;comment:名称" json:"name"` // 名称
	Code string `gorm:"column:code;comment:编码" json:"code"` // 编码  101 102 103 104
	Url  string `gorm:"column:url;comment:地址" json:"url"`

	GbID     string `gorm:"column:gbID;comment:国标对应的编码" json:"gbID"`        //国标对应的编码
	Status   string `gorm:"column:status;comment:设备状态" json:"status"`       //设备状态  ON OFF
	SaveFlag bool   `gorm:"column:save_flag;comment:保存录像" json:"save_flag"` //是否保存录像

	Remarks string `gorm:"column:remarks;comment:备注信息" json:"remarks"`                // 备注信息
	DelFlag string `gorm:"column:del_flag;comment:逻辑删除标记(0:显示,1:隐藏)" json:"del_flag"` // 逻辑删除标记(0:显示,1:隐藏)

	Num            int  `gorm:"column:num;comment:第几路" json:"num"` // 1, 2, 3, 4
	AiSceneID      uint `gorm:"index:ai_scene_id"`                 //对应场景的id
	AiModelID      uint `gorm:"index:ai_model_id"`                 //对应模型的id
	AiModelLabelID uint `gorm:"index:ai_model_label_id"`           //label的id
}

func (detail *AiStream) Create() error {
	if err := my_init(); err != nil {
		return err
	}
	if err := my_DB.Create(detail).Error; err != nil {
		return err
	}
	return nil
}

// 删除
func (detail *AiStream) Delete() (uint, error) {
	if err := my_init(); err != nil {
		return 0, err
	}
	err := my_DB.Where("id = ?", detail.ID).Delete(&AiStream{}).Error
	return detail.ID, err
}

func GeAiStreamByID(ID uint) (*AiStream, error) {
	detail := &AiStream{}
	if err := my_init(); err != nil {
		return detail, err
	}
	if err := my_DB.Where("id = ?", ID).First(detail).Error; err != nil {
		return nil, err
	}
	return detail, nil
}

func (detail *AiStream) UpdateAiStream(para string, status interface{}) error {
	if err := my_init(); err != nil {
		return err
	}
	return my_DB.Model(&detail).Update(para, status).Error
}

func (detail *AiStream) UpdateAiStreams(paras map[string]interface{}) error {
	if err := my_init(); err != nil {
		return err
	}
	return my_DB.Model(&detail).Updates(paras).Error
}

func (detail *AiStream) UpallAiStream() error {
	if err := my_init(); err != nil {
		return err
	}
	// return my_DB.Updates(detail).Error
	return my_DB.Save(detail).Error
}

func GeAiStreamByCode(code string) (*AiStream, error) {
	detail := &AiStream{}
	if err := my_init(); err != nil {
		return detail, err
	}
	if err := my_DB.Where("code = ?", code).First(detail).Error; err != nil {
		return detail, err
	}
	return detail, nil
}

// 删除数据
func RemoveAiStreams(ai_scene_ids []uint) error {
	var (
		err error
	)
	if len(ai_scene_ids) > 0 {
		err = my_DB.Where("ai_scene_id in (?)", ai_scene_ids).Delete(&AiStream{}).Error
	}
	return err
}

// 获取数据
func ListAiStreams(name, code string, scene_type string, pageNo, pageSize int, orderBy string, start_time, end_time string) ([]AiStream, int64) {
	var (
		results []AiStream
		total   int64
	)
	if err := my_init(); err != nil {
		return results, total
	}
	dbChain := my_DB.Model(&AiStream{})

	if name != "" {
		dbChain = dbChain.Where("name like ?", "%"+name+"%")
	}
	if code != "" {
		dbChain = dbChain.Where("code like ?", "%"+code+"%")
	}
	// if scene_type != "" {
	// 	dbChain = dbChain.Where("scene_type = ?", scene_type)
	// }

	if start_time != "" && end_time != "" {
		dbChain = dbChain.Where("created_at >= ? and created_at <= ?", start_time, end_time)
	} else if start_time != "" {
		dbChain = dbChain.Where("created_at >= ?", start_time)
	} else if end_time != "" {
		dbChain = dbChain.Where("created_at <= ?", end_time)
	}
	// 计算总数用于分页
	dbChain.Count(&total)

	// 查询记录
	dbChain.Limit(pageSize).Offset((pageNo - 1) * pageSize).Order(orderBy).Find(&results)
	return results, total
}

// 获取数据
func GetAllStreams() ([]AiStream, int64) {
	var (
		results []AiStream
		total   int64
	)
	if err := my_init(); err != nil {
		return results, total
	}
	dbChain := my_DB.Model(&AiStream{})
	dbChain.Where("LENGTH(gbID) = ?", 20)
	dbChain.Find(&results)
	total = int64(len(results))

	return results, total
}
