package mmmm

// type AiSceneAiModelLabels struct {
// 	gorm.Model
// 	AiSceneID      uint `gorm:"column:ai_scene_id" json:"ai_scene_id"`             // AiScene 外键
// 	AiModelLabelID uint `gorm:"column:ai_model_label_id" json:"ai_model_label_id"` // AiModelLabel 外键
// 	Order          int  `gorm:"column:order" json:"order"`                         // 顺序
// }

// // add
// func (detail *AiSceneAiModelLabels) Create() error {

// 	if err := my_init(); err != nil {
// 		return err
// 	}

// 	if err := my_DB.Create(detail).Error; err != nil {
// 		return err
// 	}
// 	return nil
// }

// // 删除
// func (detail *AiSceneAiModelLabels) Delete() (uint, error) {
// 	if err := my_init(); err != nil {
// 		return 0, err
// 	}
// 	err := my_DB.Where("id = ?", detail.ID).Delete(&AiSceneAiModelLabels{}).Error
// 	return detail.ID, err
// }

// func GetAiSceneAiModelLabelsByID(ID uint) (*AiSceneAiModelLabels, error) {
// 	detail := &AiSceneAiModelLabels{}
// 	if err := my_init(); err != nil {
// 		return detail, err
// 	}
// 	if err := my_DB.Where("id = ?", ID).First(detail).Error; err != nil {
// 		return nil, err
// 	}
// 	return detail, nil
// }

type WHENREPORTTYPE string

const (
	// WHENREPORTTYPE_NONE                WHENREPORTTYPE = ""                                   //未设置
	// WHENREPORTTYPE_FIRST               WHENREPORTTYPE = "WHENREPORTTYPE_FIRST"               //第一次出现上报
	// WHENREPORTTYPE_FIRST2LAST          WHENREPORTTYPE = "WHENREPORTTYPE_FIRST2LAST"          //第一次出现和最后一次出现上报
	// WHENREPORTTYPE_FIRST2LAST2WITHEXIT WHENREPORTTYPE = "WHENREPORTTYPE_FIRST2LAST2WITHEXIT" //第一次出现和最后一次出现上报 以及存在的频率

	// WHENREPORTTYPE_BEST WHENREPORTTYPE = "WHENREPORTTYPE_BEST" //出现最好的一次,会延迟
	// WHENREPORTTYPE_STOP WHENREPORTTYPE = "WHENREPORTTYPE_STOP" //出现停止的时候上报

	// WHENREPORTTYPE_SPORT             WHENREPORTTYPE = "WHENREPORTTYPE_SPORT"             //运动状态
	// WHENREPORTTYPE_ASSOCIATION_CACHE WHENREPORTTYPE = "WHENREPORTTYPE_ASSOCIATION_CACHE" //关联事件
	WHENREPORTTYPE_NONE                WHENREPORTTYPE = ""                    //未设置
	WHENREPORTTYPE_FIRST               WHENREPORTTYPE = "FIRST"               //第一次出现上报
	WHENREPORTTYPE_FIRST2LAST          WHENREPORTTYPE = "FIRST2LAST"          //第一次出现和最后一次出现上报
	WHENREPORTTYPE_FIRST2LAST2WITHEXIT WHENREPORTTYPE = "FIRST2LAST2WITHEXIT" //第一次出现和最后一次出现上报 以及存在的频率

	WHENREPORTTYPE_BEST WHENREPORTTYPE = "BEST" //出现最好的一次,会延迟
	WHENREPORTTYPE_STOP WHENREPORTTYPE = "STOP" //出现停止的时候上报

	WHENREPORTTYPE_SPORT             WHENREPORTTYPE = "SPORT"            //运动状态
	WHENREPORTTYPE_ASSOCIATION_CACHE WHENREPORTTYPE = "ASSOCIATIONCACHE" //关联事件

	WHENREPORTTYPE_STOP2PLATENO WHENREPORTTYPE = "STOP2PLATENO" //出现停止的时候调用车牌上报
	WHENREPORTTYPE_CAR          WHENREPORTTYPE = "CAR"          //车辆检测功能 检测进入车辆,并识别车牌号  厦大白城、停车区域拥堵检测
)

const (
	ASSOCIATION_REPORT_TYPE_NONE        string = ""           //无关联
	ASSOCIATION_REPORT_TYPE_HEAD        string = "HEAD"       //次项位于主项内部,并且中心在主项中心上部
	ASSOCIATION_REPORT_TYPE_BODY        string = "BODY"       //次项位于主项内部,并且中心在主项中心中部
	ASSOCIATION_REPORT_TYPE_FOOT        string = "FOOT"       //次项位于主项内部,并且中心在主项中心下部
	ASSOCIATION_REPORT_TYPE_MIDDLE_UP   string = "MIDDLEUP"   //次项位于主项内部,并且中心在主项检测框中上部
	ASSOCIATION_REPORT_TYPE_MIDDLE_DOWN string = "MIDDLEDOWN" //次项位于主项内部,并且中心主项检测框中下部
	ASSOCIATION_REPORT_TYPE_ANY         string = "ANY"        //次项位于主项内部,并且中心在主项中心任意位置

)
