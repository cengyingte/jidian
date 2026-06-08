package models

import (
	"time"

	"gorm.io/gorm"
)

// 任务下发记录
type Image struct {
	gorm.Model

	AiSceneID      uint
	EventUnixMilli int64  //毫秒级时间戳
	BigFlag        bool   //大图标志   大图不参与线索计算
	ExternMessage  string //额外的信息

	UpFlag bool //上传成功标志位

	Imei    string //唯一标识符
	ImgPath string //图片地址
	Width   int    //宽
	Height  int    //高

	TaskId string `json:"taskId"`
}

func addDefaultImage() {
	if !DB.Migrator().HasTable(&Image{}) {
		DB.Migrator().CreateTable(&Image{})
	}

	DB.AutoMigrate(&Image{})

}

// 新建
func (image *Image) Create() (uint, error) {
	if err := DB.Create(image).Error; err != nil {
		return 0, err
	}
	return image.ID, nil

}

func AddNewImage(AiSceneID uint, EventUnixMilli int64, externMessage string, bigFlag bool, t time.Time, ImgPath string, Width, Height int, taskId string) {
	var image Image
	image.AiSceneID = AiSceneID
	image.EventUnixMilli = EventUnixMilli
	image.ExternMessage = externMessage
	image.BigFlag = bigFlag
	image.CreatedAt = t
	// image.Imei = Imei
	image.ImgPath = ImgPath
	image.Width = Width
	image.Height = Height
	image.TaskId = taskId
	image.Create()
}

// 更新上传成功的值
func (image *Image) ChangeUpFlag() error {
	return DB.Model(&image).Update("up_flag", true).Error
}

func (image *Image) ChangeUpFlagFalse() error {
	return DB.Model(&image).Update("up_flag", false).Error
}

func GetImageByFlagWithAiSceneIDWithTimeOne(last bool, before_creat string) (*Image, error) {
	image := &Image{}
	var ret error
	if last {
		ret = DB.Where("created_at < ? and up_flag = ?", before_creat, false).Last(image).Error
	} else {
		ret = DB.Where("created_at < ? and up_flag = ?", before_creat, false).First(image).Error
	}

	return image, ret
}
