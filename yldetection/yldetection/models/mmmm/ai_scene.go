package mmmm

import (
	"sort"

	"gorm.io/gorm"
)

const TableNameAiScene = "ai_scene"

// AiScene 识别场景
type AiScene struct {
	gorm.Model
	Name string `gorm:"column:name;comment:场景名称" json:"name"` // 场景名称
	Code string `gorm:"column:code;comment:场景编码" json:"code"` // 场景编码

	IsUse     bool      `gorm:"column:is_use;comment:是否启用" json:"is_use"` // 是否启用
	SceneType SCENETYPE `gorm:"column:scene_type" json:"scene_type"`      // 场景类型

	Remarks string `gorm:"column:remarks;comment:备注信息" json:"remarks"`                // 备注信息
	DelFlag string `gorm:"column:del_flag;comment:逻辑删除标记(0:显示,1:隐藏)" json:"del_flag"` // 逻辑删除标记(0:显示,1:隐藏)

	Source string `gorm:"column:source;comment:原始信息" json:"source"`

	PlayChannel int `gorm:"column:play_channel;comment:播放码流" json:"play_channel"` // 播放码流

	AiModelLabel []AiModelLabel `gorm:"FOREIGNKEY:AiSceneID;ASSOCIATION_FOREIGNKEY:ID"`

	// AiModelLabels []AiModelLabel `gorm:"many2many:ai_scene_ai_model_labels;"` // 关联的 AiModelLabel 列表

}

type SCENETYPE string

const (
	SCENETYPE_NONE       SCENETYPE = ""                     //未设置
	SCENETYPE_HTTP       SCENETYPE = "SCENETYPE_HTTP"       //http服务
	SCENETYPE_CAMERA     SCENETYPE = "SCENETYPE_CAMERA"     //实时视频分析
	SCENETYPE_SNAP       SCENETYPE = "SCENETYPE_SNAP"       //定时抓图模块 用于比较长时间抓图分析(减少带宽),如何需要短时间抓图使用实时视频分析
	SCENETYPE_POINTTABLE SCENETYPE = "SCENETYPE_POINTTABLE" //点表编辑

	SCENETYPE_GUIDAOXIANWANG SCENETYPE = "SCENETYPE_GUIDAOXIANWANG" //轨道线网级

	SCENETYPE_GUIDAOXIANWANG_YOUHUIPIAO SCENETYPE = "SCENETYPE_GUIDAOXIANWANG_YOUHUIPIAO" //轨道线网级
	SCENETYPE_GUIDAOXIANWANG_ZH         SCENETYPE = "SCENETYPE_GUIDAOXIANWANG_ZH"         //轨道线网级

	SCENETYPE_RESULT SCENETYPE = "SCENETYPE_RESULT" //数据结果分析

	SCENETYPE_CAMERA_WURENJI SCENETYPE = "SCENETYPE_CAMERA_WURENJI"
)

// TableName AiScene's table name
func (*AiScene) TableName() string {
	return TableNameAiScene
}

// add
func (detail *AiScene) Create() error {
	if err := my_init(); err != nil {
		return err
	}
	if err := my_DB.Create(detail).Error; err != nil {
		return err
	}
	return nil
}

// 删除
func (detail *AiScene) Delete() (uint, error) {
	if err := my_init(); err != nil {
		return 0, err
	}
	err := my_DB.Where("id = ?", detail.ID).Delete(&AiScene{}).Error
	return detail.ID, err
}

func GetAiSceneByID(ID uint, auto bool) (*AiScene, error) {

	detail := &AiScene{}
	if err := my_init(); err != nil {
		return detail, err
	}
	dbChain := my_DB.Model(&AiScene{})
	if auto {
		if err := dbChain.Where("id = ?", ID).Preload("AiModelLabel").First(detail).Error; err != nil {
			return nil, err
		}
		if len(detail.AiModelLabel) != 0 {
			sort.Slice(detail.AiModelLabel, func(j, k int) bool {
				return detail.AiModelLabel[j].Num < detail.AiModelLabel[k].Num
			})
		}
	} else {
		if err := dbChain.Where("id = ?", ID).First(detail).Error; err != nil {
			return nil, err
		}
	}
	return detail, nil
}

func (detail *AiScene) UpdateAiScene(para string, status interface{}) error {
	if err := my_init(); err != nil {
		return err
	}
	return my_DB.Model(&detail).Update(para, status).Error
}

func (detail *AiScene) UpdateAiScenes(paras map[string]interface{}) error {
	if err := my_init(); err != nil {
		return err
	}
	return my_DB.Model(&detail).Updates(paras).Error
}

func (detail *AiScene) UpallAiScene() error {
	if err := my_init(); err != nil {
		return err
	}
	// return my_DB.Updates(detail).Error
	return my_DB.Save(detail).Error
}

func GetAiSceneAll(auto bool) ([]AiScene, error) {

	detail := []AiScene{}
	if err := my_init(); err != nil {
		return detail, err
	}
	dbChain := my_DB.Model(&AiScene{})
	if auto {
		if err := dbChain.Preload("AiModelLabel").Find(&detail).Error; err != nil {
			return nil, err
		}
		for i := 0; i < len(detail); i++ {
			if len(detail[i].AiModelLabel) != 0 {
				sort.Slice(detail[i].AiModelLabel, func(j, k int) bool {
					return detail[i].AiModelLabel[j].Num < detail[i].AiModelLabel[k].Num
				})
			}
		}
	} else {
		if err := dbChain.Find(&detail).Error; err != nil {
			return nil, err
		}
	}
	return detail, nil
}

func GetAiSceneByCode(code string, auto bool) (*AiScene, error) {

	detail := &AiScene{}
	if err := my_init(); err != nil {
		return detail, err
	}
	dbChain := my_DB.Model(&AiScene{})
	if auto {
		if err := dbChain.Where("code = ?", code).Preload("AiModelLabel").First(detail).Error; err != nil {
			return nil, err
		}
		if len(detail.AiModelLabel) != 0 {
			sort.Slice(detail.AiModelLabel, func(j, k int) bool {
				return detail.AiModelLabel[j].Num < detail.AiModelLabel[k].Num
			})
		}
	} else {
		if err := dbChain.Where("code = ?", code).First(detail).Error; err != nil {
			return nil, err
		}
	}
	return detail, nil
}

// 获取数据
func ListAiScenes(name, code string, scene_type string, pageNo, pageSize int, orderBy string, start_time, end_time string) ([]AiScene, int64) {
	var (
		results []AiScene
		total   int64
	)
	if err := my_init(); err != nil {
		return results, total
	}
	// dbChain := my_DB.Model(&AiScene{})
	dbChain := my_DB.Model(&AiScene{}).Select([]string{
		"id",
		"created_at",
		"updated_at",
		"deleted_at",
		"name",
		"code",
		"is_use",
		"scene_type",
		"remarks",
		"del_flag",
		// "source",
		"play_channel",
	})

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
func RemoveAiScenes(ids []uint) error {
	var (
		err error
	)

	if len(ids) > 0 {
		err = my_DB.Where("id in (?)", ids).Delete(&AiScene{}).Error
	}

	return err
}
