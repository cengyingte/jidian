package mmmm

import (
	"encoding/json"

	"gorm.io/gorm"
)

const TableNameAiShowList = "ai_show_list"

// AiShowList 展示模型
type AiShowList struct {
	gorm.Model

	// Uuid string `gorm:"column:name;comment:uuid" json:"uuid"` // 平台内部的唯一标识符
	Name string `gorm:"column:name;comment:名称" json:"name"` // 名称
	Code string `gorm:"column:code;comment:编码" json:"code"` // 编码

	AiModelID uint `gorm:"column:ai_model_id;comment:ai模型id" json:"ai_model_id"` //ai模型id 0为最新的code的id

	MapOneToOne string `gorm:"column:map_one_to_one;comment:映射关系" json:"map_one_to_one"` //离线版本的映射关系
	// UseVersion string `gorm:"column:version;comment:版本" json:"use_version"` // 使用版本   空格为最新

	Remarks string `gorm:"column:remarks;comment:备注信息" json:"remarks"`                // 备注信息
	DelFlag string `gorm:"column:del_flag;comment:逻辑删除标记(0:显示,1:隐藏)" json:"del_flag"` // 逻辑删除标记(0:显示,1:隐藏)

	RemoteId string `gorm:"column:remote_id;comment:remote_id" json:"remote_id"` //远端下载的信息
}

// TableName AiShowList's table name
func (*AiShowList) TableName() string {
	return TableNameAiShowList
}

func (detail *AiShowList) Create() error {
	if err := my_init(); err != nil {
		return err
	}
	if err := my_DB.Create(detail).Error; err != nil {
		return err
	}
	return nil
}

// 删除
func (detail *AiShowList) Delete() (uint, error) {
	if err := my_init(); err != nil {
		return 0, err
	}
	err := my_DB.Where("id = ?", detail.ID).Delete(&AiStream{}).Error
	return detail.ID, err
}

func GeAiShowListByID(ID uint) (*AiShowList, error) {
	detail := &AiShowList{}
	if err := my_init(); err != nil {
		return detail, err
	}
	if err := my_DB.Where("id = ?", ID).First(detail).Error; err != nil {
		return nil, err
	}
	return detail, nil
}

func (detail *AiShowList) UpdateAiShowList(para string, status interface{}) error {
	if err := my_init(); err != nil {
		return err
	}
	return my_DB.Model(&detail).Update(para, status).Error
}

func (detail *AiShowList) UpdateAiShowLists(paras map[string]interface{}) error {
	if err := my_init(); err != nil {
		return err
	}
	return my_DB.Model(&detail).Updates(paras).Error
}

func (detail *AiShowList) UpallAiShowList() error {
	if err := my_init(); err != nil {
		return err
	}
	// return my_DB.Updates(detail).Error
	return my_DB.Save(detail).Error
}

func GeAiShowListByCode(code string) (*AiShowList, error) {
	detail := &AiShowList{}
	if err := my_init(); err != nil {
		return detail, err
	}
	if err := my_DB.Where("code = ?", code).First(detail).Error; err != nil {
		return detail, err
	}
	return detail, nil
}

// 获取数据
func ListAiShows(name, code string, ai_type string, pageNo, pageSize int, orderBy string, start_time, end_time string) ([]AiShowList, int64) {
	var (
		results []AiShowList
		total   int64
	)
	if err := my_init(); err != nil {
		return results, total
	}
	dbChain := my_DB.Model(&AiShowList{})

	if name != "" {
		dbChain = dbChain.Where("name like ?", "%"+name+"%")
	}
	if code != "" {
		dbChain = dbChain.Where("code like ?", "%"+code+"%")
	}
	if ai_type != "" {
		dbChain = dbChain.Where("ai_type = ?", ai_type)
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
func RemoveAiShowLists(ids []uint) error {
	var (
		err error
	)
	if len(ids) > 0 {
		err = my_DB.Where("id in (?)", ids).Delete(&AiShowList{}).Error
	}
	return err
}

type AiShowTypeMapOneToOne struct {
	ID      string `json:"id"`      //下载的id值,不一定能请求得通,请求不到的话,使用version来请求
	Version string `json:"version"` //版本号
}

func (detail *AiShowList) Get() (aiShowTypeMapOneToOne []AiShowTypeMapOneToOne) {
	json.Unmarshal([]byte(detail.MapOneToOne), &aiShowTypeMapOneToOne)
	return
}

// 生成AiShowList
func AiShowListGenerate(aiShowTypeMapOneToOne []AiShowTypeMapOneToOne) string {
	mbyte, err := json.Marshal(aiShowTypeMapOneToOne)
	if err == nil {
		return string(mbyte)
	}
	return ""
}
