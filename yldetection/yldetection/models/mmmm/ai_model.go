package mmmm

import (
	"gorm.io/gorm"
)

const TableNameAiModel = "ai_model"

// AiModel 识别模型
type AiModel struct {
	gorm.Model

	Name string `gorm:"column:name;comment:名称" json:"name"` // 名称
	Code string `gorm:"column:code;comment:编码" json:"code"` // 编码

	BaseType BASETYPE `gorm:"column:base_type;comment:类型" json:"base_type"` // 类型  模型识别,数据过滤类型
	Version  string   `gorm:"column:version;comment:版本" json:"version"`     // 版本信息

	Remarks string `gorm:"column:remarks;comment:备注信息" json:"remarks"`                // 备注信息
	DelFlag string `gorm:"column:del_flag;comment:逻辑删除标记(0:显示,1:隐藏)" json:"del_flag"` // 逻辑删除标记(0:显示,1:隐藏)

	AiModelType
	AiCameraType
	AiDataType

	AiDeviceType
	AiNodeType

	AiRmqType
	// AiModelType  AiModelType  `gorm:"type:json" json:"ai_model_type" `
	// AiCameraType AiCameraType `gorm:"type:json" json:"ai_camera_type" `

	BaseName string `gorm:"-" json:"base_name"` //文件的名字
	Base64   string `gorm:"-" json:"base64"`    //文件的base64

	AiModelLabel []AiModelLabel `gorm:"FOREIGNKEY:AiModelID;ASSOCIATION_FOREIGNKEY:ID"` //

}

type BASETYPE string

const (
	BASETYPE_NONE      BASETYPE = ""                   //未设置
	BASETYPE_MODEL     BASETYPE = "BASETYPE_MODEL"     //模型
	BASETYPE_CAMERA    BASETYPE = "BASETYPE_CAMERA"    //摄像头
	BASETYPE_DATA      BASETYPE = "BASETYPE_DATA"      //数据处理
	BASETYPE_HTTP      BASETYPE = "BASETYPE_HTTP"      //http处理
	BASETYPE_OUTRTMP   BASETYPE = "BASETYPE_OUTRTMP"   //输出RTMP流
	BASETYPE_API       BASETYPE = "BASETYPE_API"       //输入API
	BASETYPE_DECISION  BASETYPE = "BASETYPE_DECISION"  //判断器
	BASETYPE_FILTERATE BASETYPE = "BASETYPE_FILTERATE" //过滤器

	BASETYPE_MAINDEVICE BASETYPE = "BASETYPE_MAINDEVICE" //主设备
	BASETYPE_NODEDEVICE BASETYPE = "BASETYPE_NODEDEVICE" //节点设备

	BASETYPE_ADDTIME   BASETYPE = "BASETYPE_ADDTIME"   //添加时间水印事件
	BASETYPE_SAVEIMAGE BASETYPE = "BASETYPE_SAVEIMAGE" //保存图片功能

	BASETYPE_AMQP BASETYPE = "BASETYPE_AMQP" //mq队列的信息

	BASETYPE_RESULT BASETYPE = "BASETYPE_RESULT" //输入是数据结果

	BASETYPE_ASSOCIATION BASETYPE = "BASETYPE_ASSOCIATION" //关联事件

	BASETYPE_CLOUDMODEL BASETYPE = "BASETYPE_CLOUDMODEL" //云端模型 根据云端的下发来决定使用的模型
)

// TableName AiModel's table name
func (*AiModel) TableName() string {
	return TableNameAiModel
}

func (detail *AiModel) Create() error {
	if err := my_init(); err != nil {
		return err
	}
	if err := my_DB.Create(detail).Error; err != nil {
		return err
	}
	return nil
}

// 删除
func (detail *AiModel) Delete() (uint, error) {
	if err := my_init(); err != nil {
		return 0, err
	}
	err := my_DB.Where("id = ?", detail.ID).Delete(&AiModel{}).Error
	return detail.ID, err
}

func GetAiModelByID(ID uint) (*AiModel, error) {
	detail := &AiModel{}
	if err := my_init(); err != nil {
		return detail, err
	}
	if err := my_DB.Where("id = ?", ID).First(detail).Error; err != nil {
		return nil, err
	}
	return detail, nil
}

func (detail *AiModel) UpdateAiModel(para string, status interface{}) error {
	if err := my_init(); err != nil {
		return err
	}
	return my_DB.Model(&detail).Update(para, status).Error
}

func (detail *AiModel) UpdateAiModels(paras map[string]interface{}) error {
	if err := my_init(); err != nil {
		return err
	}
	return my_DB.Model(&detail).Updates(paras).Error
}

func (detail *AiModel) UpallAiModel() error {
	if err := my_init(); err != nil {
		return err
	}
	// return my_DB.Updates(detail).Error
	return my_DB.Save(detail).Error
}

func GetAiModelByCode(code string) (*AiModel, error) {
	detail := &AiModel{}
	if err := my_init(); err != nil {
		return detail, err
	}
	if err := my_DB.Where("code = ?", code).First(detail).Error; err != nil {
		return nil, err
	}
	return detail, nil
}

func GetAiModelByCodeLast(code string) (*AiModel, error) {
	detail := &AiModel{}
	if err := my_init(); err != nil {
		return detail, err
	}
	if err := my_DB.Where("code = ?", code).Last(detail).Error; err != nil {
		return nil, err
	}
	return detail, nil
}

// 获取数据
func ListAimodels(name, code string, base_type string, pageNo, pageSize int, orderBy string, start_time, end_time string, ip string, status string) ([]AiModel, int64) {
	var (
		results []AiModel
		total   int64
	)
	if err := my_init(); err != nil {
		return results, total
	}
	dbChain := my_DB.Model(&AiModel{})

	if name != "" {
		dbChain = dbChain.Where("name like ?", "%"+name+"%")
	}
	if code != "" {
		dbChain = dbChain.Where("code like ?", "%"+code+"%")
	}
	if base_type != "" {
		dbChain = dbChain.Where("base_type = ?", base_type)
	}
	if ip != "" {
		dbChain = dbChain.Where("ai_camera_type_ip = ?", ip)
	}
	if status != "" {
		if status == "on" {
			dbChain = dbChain.Where("ai_camera_type_status = ?", true)
		} else if status == "off" {
			dbChain = dbChain.Where("ai_camera_type_status = ?", false)
		}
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

// 获取数据
func ListAimodelsNolike(name, code string, base_type string, pageNo, pageSize int, orderBy string, start_time, end_time string, ip string, status string) ([]AiModel, int64) {
	var (
		results []AiModel
		total   int64
	)
	if err := my_init(); err != nil {
		return results, total
	}
	dbChain := my_DB.Model(&AiModel{})

	if name != "" {
		dbChain = dbChain.Where("name like ?", "%"+name+"%")
	}
	if code != "" {
		dbChain = dbChain.Where("code = ?", code)
	}
	if base_type != "" {
		dbChain = dbChain.Where("base_type = ?", base_type)
	}
	if ip != "" {
		dbChain = dbChain.Where("ai_camera_type_ip = ?", ip)
	}
	if status != "" {
		if status == "on" {
			dbChain = dbChain.Where("ai_camera_type_status = ?", true)
		} else if status == "off" {
			dbChain = dbChain.Where("ai_camera_type_status = ?", false)
		}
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

// 获取数据
func ListAimodelsNolike2(name, code string, base_type string, pageNo, pageSize int, orderBy string, start_time, end_time string, ip string, status string) ([]AiModel, int64) {
	var (
		results []AiModel
		total   int64
	)
	if err := my_init(); err != nil {
		return results, total
	}
	dbChain := my_DB.Model(&AiModel{})

	if name != "" {
		dbChain = dbChain.Where("name like ?", "%"+name+"%")
	}
	// if code != "" {
	dbChain = dbChain.Where("code = ?", code)
	//}
	if base_type != "" {
		dbChain = dbChain.Where("base_type = ?", base_type)
	}
	if ip != "" {
		dbChain = dbChain.Where("ai_camera_type_ip = ?", ip)
	}
	if status != "" {
		if status == "on" {
			dbChain = dbChain.Where("ai_camera_type_status = ?", true)
		} else if status == "off" {
			dbChain = dbChain.Where("ai_camera_type_status = ?", false)
		}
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
func RecordsAimodels(ids []uint) error {
	var (
		err error
	)

	if len(ids) > 0 {
		err = my_DB.Where("id in (?)", ids).Delete(&AiModel{}).Error
	}

	return err
}

// 获取数据
func ListAimodelsBySene(scene uint, name, code string, base_type string, pageNo, pageSize int, orderBy string, start_time, end_time string) ([]AiModel, int64) {
	var (
		results []AiModel
		total   int64
	)
	if err := my_init(); err != nil {
		return results, total
	}
	aiModelLabels, err := GetAiModelLabelByAiSceneID(scene)
	if err == nil {
		// fmt.Printf("GetAiModelLabelByAiSceneID %+v\n", aiModelLabels)
		for i := 0; i < len(aiModelLabels); i++ {
			var aiModel *AiModel
			if aiModelLabels[i].AiModelID == 0 {
				aiModel, err = GetAiModelByCodeLast(aiModelLabels[i].Code)
				aiModel.ID = 0
			} else {
				aiModel, err = GetAiModelByID(aiModelLabels[i].AiModelID)
			}
			if err == nil {
				// fmt.Printf("GetAiModelByID %+v\n", aiModel)
				if aiModel.BaseType == BASETYPE(base_type) {
					results = append(results, *aiModel)
				}
			}
		}
	}
	total = int64(len(results))
	return results, total
}
