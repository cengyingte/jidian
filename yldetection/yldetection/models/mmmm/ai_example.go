package mmmm

import (
	"gorm.io/gorm"
)

const TableNameExample = "ai_example"

// AiExample 识别场景例子
type AiExample struct {
	gorm.Model
	Name string `gorm:"column:name;comment:场景名称" json:"name"` // 场景名称
	Code string `gorm:"column:code;comment:场景编码" json:"code"` // 场景编码

	SceneType SCENETYPE `gorm:"column:scene_type" json:"scene_type"` // 场景类型

	Remarks string `gorm:"column:remarks;comment:备注信息" json:"remarks"`                // 备注信息
	DelFlag string `gorm:"column:del_flag;comment:逻辑删除标记(0:显示,1:隐藏)" json:"del_flag"` // 逻辑删除标记(0:显示,1:隐藏)

	Source string `gorm:"column:source;comment:原始信息" json:"source"`
}

// TableName AiExample's table name
func (*AiExample) TableName() string {
	return TableNameExample
}

// add
func (detail *AiExample) Create() error {
	if err := my_init(); err != nil {
		return err
	}
	if err := my_DB.Create(detail).Error; err != nil {
		return err
	}
	return nil
}

// 删除
func (detail *AiExample) Delete() (uint, error) {
	if err := my_init(); err != nil {
		return 0, err
	}
	err := my_DB.Where("id = ?", detail.ID).Delete(&AiExample{}).Error
	return detail.ID, err
}

func GetAiExampleByID(ID uint) (*AiExample, error) {

	detail := &AiExample{}
	if err := my_init(); err != nil {
		return detail, err
	}
	dbChain := my_DB.Model(&AiExample{})

	if err := dbChain.Where("id = ?", ID).First(detail).Error; err != nil {
		return nil, err
	}

	return detail, nil
}

func (detail *AiExample) UpdateAiExample(para string, status interface{}) error {
	if err := my_init(); err != nil {
		return err
	}
	return my_DB.Model(&detail).Update(para, status).Error
}

func (detail *AiExample) UpdateAiExamples(paras map[string]interface{}) error {
	if err := my_init(); err != nil {
		return err
	}
	return my_DB.Model(&detail).Updates(paras).Error
}

func (detail *AiExample) UpallAiExample() error {
	if err := my_init(); err != nil {
		return err
	}
	// return my_DB.Updates(detail).Error
	return my_DB.Save(detail).Error
}

func GetAiExampleAll() ([]AiExample, error) {

	detail := []AiExample{}
	if err := my_init(); err != nil {
		return detail, err
	}
	dbChain := my_DB.Model(&AiExample{})

	if err := dbChain.Find(&detail).Error; err != nil {
		return nil, err
	}

	return detail, nil
}

func GetAiExampleByCode(code string) (*AiExample, error) {

	detail := &AiExample{}
	if err := my_init(); err != nil {
		return detail, err
	}
	dbChain := my_DB.Model(&AiExample{})

	if err := dbChain.Where("code = ?", code).First(detail).Error; err != nil {
		return nil, err
	}

	return detail, nil
}

// 获取数据
func ListAiExamples(name, code string, scene_type string, pageNo, pageSize int, orderBy string, start_time, end_time string) ([]AiExample, int64) {
	var (
		results []AiExample
		total   int64
	)
	if err := my_init(); err != nil {
		return results, total
	}
	dbChain := my_DB.Model(&AiExample{})

	if name != "" {
		dbChain = dbChain.Where("name like ?", "%"+name+"%")
	}
	if code != "" {
		dbChain = dbChain.Where("code like ?", "%"+code+"%")
	}
	if scene_type != "" {
		dbChain = dbChain.Where("scene_type = ?", scene_type)
	}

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

// 删除数据
func RemoveAiExamples(ids []uint) error {
	var (
		err error
	)

	if len(ids) > 0 {
		err = my_DB.Where("id in (?)", ids).Delete(&AiExample{}).Error
	}

	return err
}
