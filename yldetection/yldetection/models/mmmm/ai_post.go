package mmmm

import (
	"encoding/json"

	"gorm.io/gorm"
)

type AiPost struct {
	gorm.Model
	Name string `gorm:"column:name;comment:名称" json:"name"` // 名称
	Code string `gorm:"column:code;comment:编码" json:"code"` // 编码

	Url      string `gorm:"column:url;comment:上报地址" json:"url"`             //上报地址
	PostType string `gorm:"column:post_type;comment:上报类型" json:"post_type"` //上报类型  http上报 0

	MapOneToOne string `gorm:"column:map_one_to_one;comment:映射关系" json:"map_one_to_one"`
	Used        bool   `gorm:"column:used;comment:是否禁用" json:"used"`
}

func (detail *AiPost) Create() error {
	if err := my_init(); err != nil {
		return err
	}
	if err := my_DB.Create(detail).Error; err != nil {
		return err
	}
	return nil
}

// 删除
func (detail *AiPost) Delete() (uint, error) {
	if err := my_init(); err != nil {
		return 0, err
	}
	err := my_DB.Where("id = ?", detail.ID).Delete(&AiPost{}).Error
	return detail.ID, err
}

func GetAiPostByID(ID uint) (*AiPost, error) {
	detail := &AiPost{}
	if err := my_init(); err != nil {
		return detail, err
	}
	if err := my_DB.Where("id = ?", ID).First(detail).Error; err != nil {
		return nil, err
	}
	return detail, nil
}

func GetAiPostByCode(code string) (*AiPost, error) {
	detail := &AiPost{}
	if err := my_init(); err != nil {
		return detail, err
	}
	if err := my_DB.Where("code = ?", code).First(detail).Error; err != nil {
		return nil, err
	}
	return detail, nil
}

func (detail *AiPost) UpdateAiPost(para string, status interface{}) error {
	if err := my_init(); err != nil {
		return err
	}
	return my_DB.Model(&detail).Update(para, status).Error
}

func (detail *AiPost) UpdateAiPosts(paras map[string]interface{}) error {
	if err := my_init(); err != nil {
		return err
	}
	return my_DB.Model(&detail).Updates(paras).Error
}

func (detail *AiPost) UpallAiPost() error {
	if err := my_init(); err != nil {
		return err
	}
	// return my_DB.Updates(detail).Error
	return my_DB.Save(detail).Error
}

// 获取数据
func ListAiPosts(name, code string, post_type string, pageNo, pageSize int, orderBy string, start_time, end_time string, url string) ([]AiPost, int64) {
	var (
		results []AiPost
		total   int64
	)
	if err := my_init(); err != nil {
		return results, total
	}
	dbChain := my_DB.Model(&AiPost{})

	if name != "" {
		dbChain = dbChain.Where("name like ?", "%"+name+"%")
	}
	if code != "" {
		dbChain = dbChain.Where("code like ?", "%"+code+"%")
	}
	if post_type != "" {
		dbChain = dbChain.Where("post_type = ?", post_type)
	}
	if url != "" {
		dbChain = dbChain.Where("url like ?", "%"+url+"%")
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
func RecordsAiPosts(ids []uint) error {
	var (
		err error
	)

	if len(ids) > 0 {
		err = my_DB.Where("id in (?)", ids).Delete(&AiPost{}).Error
	}

	return err
}

func GetAiPostAll() ([]AiPost, error) {

	detail := []AiPost{}
	if err := my_init(); err != nil {
		return detail, err
	}
	dbChain := my_DB.Model(&AiPost{})

	if err := dbChain.Find(&detail).Error; err != nil {
		return nil, err
	}

	return detail, nil
}

type AiPostTypeMapOneToOne struct {
	Key   string //key值
	Value string //名字
}

func (o *AiPost) Get() (aiPostTypeMapOneToOne []AiPostTypeMapOneToOne) {
	json.Unmarshal([]byte(o.MapOneToOne), &aiPostTypeMapOneToOne)
	return
}
