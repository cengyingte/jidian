package models

import (
	"time"

	"gorm.io/gorm"
)

type Result struct {
	gorm.Model

	Imei string //唯一标识符

	//设置的参数
	LogicNum  uint   `gorm:"index"` //逻辑编号
	LocalName string `gorm:"index"` //区域名字

	UpFlag bool //上传成功标志位

	//识别信息
	Whether    bool   //是否有车
	PlateNo    string //车牌号
	PlateColor string //车牌颜色
	CarType    string //车类型
	UserData   string //自定义的数据

	Direct int `json:"direct"` //方向（0:车辆由远到近,1:车尾方向(车辆由近到远),-1:待判断）

	// EventId  uint    `gorm:"index"` //事件ID
	EventId  string  `gorm:"index"` //事件ID
	Event    string  //事件类型
	BoxX1    float64 //点位信息x1
	BoxY1    float64 //点位信息Y1
	BoxX2    float64 //点位信息x2
	BoxY2    float64 //点位信息Y2
	Score    float64 `gorm:"type:decimal(10,2);"` //置信度
	SubEvent string  //子事件,用_做分割

	Speed float64 `gorm:"type:decimal(10,4);"`

	LastLatitude  float64 `gorm:"type:decimal(10,8);"` // Latitude.
	LastLongitude float64 `gorm:"type:decimal(10,8);"` // Longitude.
	Latitude      float64 `gorm:"type:decimal(10,8);"` // Latitude.
	Longitude     float64 `gorm:"type:decimal(10,8);"` // Longitude.

	ImgBase64 string `gorm:"type:longblob"` //图片内容
	ImgPath   string //图片地址

	UserID uint `gorm:"index:user_id"` //对应ipCamer的id
	AreaID uint `gorm:"index:area_id"` //对应area的id

	PostID         uint //绑定的postId
	AiSceneID      uint
	EventUnixMilli int64 //毫秒级时间戳

	TaskId  string `json:"taskId"`
	Points  string `gorm:"column:points;comment:区域点位" json:"points"`          //识别区域
	AllBoxs string `gorm:"column:all_boxs;comment:所有同类的识别点位" json:"all_boxs"` //所有同类点位

	BigFlag       bool   //大图标志   大图不参与线索计算
	ClueFlag      bool   //线索使用记录
	ExternMessage string //额外的信息

	Width  int //宽
	Height int //高
}

func addDefaultResult() {
	if !DB.Migrator().HasTable(&Result{}) {
		DB.Migrator().CreateTable(&Result{})
	}

	DB.AutoMigrate(&Result{})

}

// 新建
func (result *Result) Create() (uint, error) {
	if err := DB.Create(result).Error; err != nil {
		return 0, err
	}
	return result.ID, nil

}

// 获取设备信息
func GetResultByFlagOne(last bool) (*Result, error) {
	result := &Result{}
	var ret error
	if last {
		ret = DB.Where("up_flag = ? ", false).Last(result).Error
	} else {
		ret = DB.Where("up_flag = ? ", false).First(result).Error
	}

	return result, ret
}

func GetResultByFlagWithPostIDOne(last bool, post_id uint) (*Result, error) {
	result := &Result{}
	var ret error
	if last {
		ret = DB.Where("up_flag = ? and post_id = ?", false, post_id).Last(result).Error
	} else {
		ret = DB.Where("up_flag = ? and post_id = ?", false, post_id).First(result).Error
	}

	return result, ret
}

func GetResultByIdOne(id uint) (*Result, error) {
	result := &Result{}
	// ret := DB.Find(result, id).Error

	// return result, ret
	if err := DB.Where("id = ?", id).First(result).Error; err != nil {
		return nil, err
	}
	return result, nil
}

// 更新上传成功的值
func (result *Result) ChangeUpFlag() error {
	return DB.Model(&result).Update("up_flag", true).Error
}

func (result *Result) ChangeUpFlagFalse() error {
	return DB.Model(&result).Update("up_flag", false).Error
}

// 根据摄像头对应的id,逻辑编号logic_num获取检测值信息
func GetResultByUserID(user_id uint, logic_num uint) (*Result, error) {
	result := &Result{}

	ret := DB.Select([]string{
		"id",
		"created_at",
		"updated_at",
		"deleted_at",
		"logic_num",
		"local_name",
		"whether",
		"plate_no",
		"plate_color",
		"car_type",
		"user_data",
		"event_id",
		"event",
		"box_x1",
		"box_y1",
		"box_x2",
		"box_y2",
		"score",
		"sub_event",
		"img_path",
		"up_flag",
		"user_id",
		"area_id"}).Where("user_id = ? and logic_num = ?", user_id, logic_num).Last(result)

	//ret := DB.Where("user_id = ? and logic_num = ?", user_id, logic_num).Last(result)
	return result, ret.Error
}

// 根据摄像头对应的id,逻辑编号logic_num获取检测值信息
func GetResultByUserIDWithJPG(user_id uint, logic_num uint) (*Result, error) {
	result := &Result{}
	ret := DB.Where("user_id = ? and logic_num = ?", user_id, logic_num).Last(result)
	return result, ret.Error
}

// 根据摄像头对应的id,事件id获取储存信息
func GetResultByEventId(user_id uint, event_id uint, created_at string) (*Result, error) {
	if created_at == "" {
		//只获取1小时内相同id
		created_at = time.Now().Add(-time.Hour).Format("2006-01-02 15:04:05")
	}
	result := &Result{}
	ret := DB.Where("user_id = ? and event_id = ? created_at >= ?", user_id, event_id, created_at).Last(result)
	return result, ret.Error
}

// 根据摄像头对应的id的图片地址
func GetResultImgPathByUserID(user_id uint) string {
	result := &Result{}
	ret := DB.Where("user_id = ? ", user_id).Last(result)
	if ret.Error == nil {
		return result.ImgPath
	}
	return ""
}

func GetResultCount(end_time string) int64 {
	var total int64
	dbChain := DB.Model(&Result{}).Select([]string{
		"id"}).Where("created_at <= ?", end_time)
	dbChain.Count(&total)
	return total
}

// 数据删除
func ResultsRemove(end_time string, limit int) error {
	var (
		results []Result
		ids     []uint
		err     error
	)
	err = DB.Limit(limit).Select([]string{"id"}).Where("created_at <= ?", end_time).Find(&results).Error

	for _, result := range results {
		ids = append(ids, result.ID)
	}

	if len(ids) > 0 {
		err = DB.Where("id in (?)", ids).Unscoped().Delete(&Result{}).Error
	}

	return err
}

// 删除数据
func ResultsRemoves(ids []uint) error {
	var (
		err error
	)
	if len(ids) > 0 {
		err = DB.Where("id in (?)", ids).Delete(&Result{}).Error
	}
	return err
}

// 获取数据
func ListResultsEventId(user_id, logic_num uint, page, pageSize int, order string, start_time, end_time string, event_id int) ([]Result, int64) {
	var (
		results []Result
		total   int64
	)
	dbChain := DB
	if user_id == 0 {
		if event_id == 0 {
			dbChain = dbChain.Model(&Result{})
		} else {
			dbChain = dbChain.Model(&Result{}).Where("event_id = ?", event_id)
		}
	} else if logic_num == 0xff {
		if event_id == 0 {
			dbChain = dbChain.Model(&Result{}).Where("user_id = ?", user_id)
		} else {
			dbChain = dbChain.Model(&Result{}).Where("user_id = ? and event_id = ?", user_id, event_id)
		}
	} else {
		if event_id == 0 {
			dbChain = dbChain.Model(&Result{}).Where("user_id = ? and logic_num = ?", user_id, logic_num)
		} else {
			dbChain = dbChain.Model(&Result{}).Where("user_id = ? and logic_num = ? and event_id = ?", user_id, logic_num, event_id)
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
	dbChain.Limit(pageSize).Offset((page - 1) * pageSize).Order(order).Find(&results)
	return results, total
}

// 获取数据
func ListResults(user_id, logic_num uint, page, pageSize int, order string, start_time, end_time string) ([]Result, int64) {
	var (
		results []Result
		total   int64
	)
	dbChain := DB
	if user_id == 0 {
		dbChain = dbChain.Model(&Result{}).Select([]string{
			"id",
			"created_at",
			"updated_at",
			"deleted_at",
			"logic_num",
			"local_name",
			"whether",
			"plate_no",
			"plate_color",
			"car_type",
			"user_data",
			"event_id",
			"event",
			"box_x1",
			"box_y1",
			"box_x2",
			"box_y2",
			"score",
			"sub_event",
			"img_path",
			"up_flag",
			"user_id",
			"area_id"})
	} else if logic_num == 0xff {
		dbChain = dbChain.Model(&Result{}).Select([]string{
			"id",
			"created_at",
			"updated_at",
			"deleted_at",
			"logic_num",
			"local_name",
			"whether",
			"plate_no",
			"plate_color",
			"car_type",
			"user_data",
			"event_id",
			"event",
			"box_x1",
			"box_y1",
			"box_x2",
			"box_y2",
			"score",
			"sub_event",
			"img_path",
			"up_flag",
			"user_id",
			"area_id"}).Where("user_id = ?", user_id)
	} else {
		dbChain = dbChain.Model(&Result{}).Select([]string{
			"id",
			"created_at",
			"updated_at",
			"deleted_at",
			"logic_num",
			"local_name",
			"whether",
			"plate_no",
			"plate_color",
			"car_type",
			"user_data",
			"event_id",
			"event",
			"box_x1",
			"box_y1",
			"box_x2",
			"box_y2",
			"score",
			"sub_event",
			"img_path",
			"up_flag",
			"user_id",
			"area_id"}).Where("user_id = ? and logic_num = ?", user_id, logic_num)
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
	dbChain.Limit(pageSize).Offset((page - 1) * pageSize).Order(order).Find(&results)
	return results, total
}

// 获取数据
func ListResultsByAiSceneID2Event(aiSceneID uint, event string, pageNo, pageSize int, orderBy string, start_time, end_time string) ([]Result, int64) {
	var (
		results []Result
		total   int64
	)
	dbChain := DB.Model(&Result{})

	if aiSceneID != 0 {
		dbChain = dbChain.Where("ai_scene_id = ?", aiSceneID)
	}
	if event != "" {
		dbChain = dbChain.Where("event like ?", "%"+event+"%")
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

func GetResultByFlagWithPostIDWithTimeOne(last bool, post_id uint, before_creat string) (*Result, error) {
	result := &Result{}
	var ret error
	// if last {
	// 	ret = DB.Where("created_at < ? and up_flag = ? and post_id = ?", before_creat, false, post_id).Last(result).Error
	// } else {
	// 	ret = DB.Where("created_at < ? and up_flag = ? and post_id = ?", before_creat, false, post_id).First(result).Error
	// }

	if last {
		ret = DB.Where("updated_at < ? and up_flag = ? and post_id = ?", before_creat, false, post_id).Last(result).Error
	} else {
		ret = DB.Where("updated_at < ? and up_flag = ? and post_id = ?", before_creat, false, post_id).First(result).Error
	}

	return result, ret
}

// 获取数据
func ListResultsEventIdWithImagePath(page, pageSize int, order string, start_time, end_time string, event string, img_path string, ai_scene_id uint) ([]Result, int64) {
	var (
		results []Result
		total   int64
	)
	dbChain := DB

	if event != "" && img_path != "" && ai_scene_id != 0 {
		dbChain = dbChain.Model(&Result{}).Where("event = ? and img_path = ? and ai_scene_id = ? and up_flag = ?", event, img_path, ai_scene_id, false)
	} else {
		// dbChain = dbChain.Model(&Result{}).Where("event = ? and up_flag = ?", event, false)
		dbChain = dbChain.Model(&Result{}).Where("up_flag = ?", false)
		if event != "" {
			dbChain = dbChain.Where("event = ?", event)
		}
		if img_path != "" {
			dbChain = dbChain.Where("img_path = ?", img_path)
		}
		if ai_scene_id != 0 {
			dbChain = dbChain.Where("ai_scene_id = ?", ai_scene_id)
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
	dbChain.Limit(pageSize).Offset((page - 1) * pageSize).Order(order).Find(&results)
	return results, total
}

// 更新线索使用标志
func (result *Result) ChangeClueFlag() error {
	return DB.Model(&result).Update("clue_flag", true).Error
}

// func (result *Result) ChangeAiSceneFlagFalse() error {
// 	return DB.Model(&result).Update("ai_scene_flag", false).Error
// }

// // 获取数据(非大图即线索数据)
// func ListResultsByAiSceneID2NoBig2NoAiSeneFlag(aiSceneID uint, pageNo, pageSize int, orderBy string, start_time, end_time string) ([]Result, int64) {
// 	var (
// 		results []Result
// 		total   int64
// 	)
// 	dbChain := DB.Model(&Result{})

// 	if aiSceneID != 0 {
// 		dbChain = dbChain.Where("ai_scene_id = ?", aiSceneID)
// 	}
// 	//线索要非大图
// 	dbChain = dbChain.Where("big_flag = ?", false)
// 	//线索要没使用过的
// 	dbChain = dbChain.Where("clue_flag = ?", false)

// 	if start_time != "" && end_time != "" {
// 		dbChain = dbChain.Where("created_at >= ? and created_at <= ?", start_time, end_time)
// 	} else if start_time != "" {
// 		dbChain = dbChain.Where("created_at >= ?", start_time)
// 	} else if end_time != "" {
// 		dbChain = dbChain.Where("created_at <= ?", end_time)
// 	}
// 	// 计算总数用于分页
// 	dbChain.Count(&total)

// 	// 查询记录
// 	dbChain.Limit(pageSize).Offset((pageNo - 1) * pageSize).Order(orderBy).Find(&results)
// 	return results, total
// }

// 获取数据(非大图即线索数据)
func ListResultsByAiSceneID2NoBig2NoAiSeneFlag(aiSceneID uint, pageNo, pageSize int, orderBy string, start_time, end_time time.Time) ([]Result, int64) {
	var (
		results []Result
		total   int64
	)
	dbChain := DB.Model(&Result{})

	if aiSceneID != 0 {
		dbChain = dbChain.Where("ai_scene_id = ?", aiSceneID)
	}
	//线索要非大图
	dbChain = dbChain.Where("big_flag = ?", false)
	//线索要没使用过的
	dbChain = dbChain.Where("clue_flag = ?", false)

	// if start_time != 0 && end_time != 0 {
	dbChain = dbChain.Where("created_at >= ? and created_at <= ?", start_time, end_time)
	// } else if start_time != 0 {
	// 	dbChain = dbChain.Where("created_at >= ?", start_time)
	// } else if end_time != 0 {
	// 	dbChain = dbChain.Where("created_at <= ?", end_time)
	// }
	// 计算总数用于分页
	dbChain.Count(&total)

	// 查询记录
	dbChain.Limit(pageSize).Offset((pageNo - 1) * pageSize).Order(orderBy).Find(&results)
	return results, total
}
