package models

import (
	"strconv"

	"gorm.io/gorm"
)

const (
	// Offline 设备离线
	Offline = iota
	// Online 设备在线
	Online
)

//摄像头的字段
type Camera struct {
	// 表字段
	gorm.Model

	Name     string // 标签名
	Ip       string // ip地址
	User     string `gorm:"type:text"` //设备用户名
	Password string `gorm:"type:text"` //设备密码

	SrcLedIp string //本身led的IP
	Num      uint   //启动的几个区域

	Mode   uint8 //运行模式，0内置灯，1外置灯，2特殊模式
	DstLed uint  //交叉控制对应的id 0表示未设置即自己

	WhetherYes  uint8 //有车
	WhetherNo   uint8 //默认无车绿，结合led查看颜色,如果为0xfx 第一个f代表闪烁
	SpecialMode uint8 //特殊模式颜色

	//不可更改的数据
	VisitIp     string //直接访问的ip
	Status      uint   //当前运行状态
	Xaddr       string //onvif的xaddr
	ShapshotUrl string //获取到的图片地址
	StreamUrl   string //获取到的视频流地址

	PostUrl string //post上传数据的地址

	//连接两个数据库的链接
	Result []Result `gorm:"FOREIGNKEY:UserID;ASSOCIATION_FOREIGNKEY:ID"` //识别结果
	Area   []Area   `gorm:"FOREIGNKEY:UserID;ASSOCIATION_FOREIGNKEY:ID"` //区域
}

func addDefaultCamera() {
	if !DB.Migrator().HasTable(&Camera{}) {
		DB.Migrator().CreateTable(&Camera{})
		//初始化32个摄像头
		for i := 0; i < MaxCamera; i++ {
			camera := Camera{
				Name: "camera" + strconv.Itoa(i+1),
				//Ip:       "192.168.40." + strconv.Itoa(i+151),
				//User:     "admin",
				//Password: "Xmrbi3967968",
				Ip:          "192.168.253." + strconv.Itoa(i+21),
				User:        "admin",
				Password:    "xmrbi3967968",
				SrcLedIp:    "192.168.253." + strconv.Itoa(i+91),
				Status:      Offline,
				Mode:        0,
				WhetherYes:  0x00, //默认有车红
				WhetherNo:   0x01, //默认无车绿，结合ledCon查看颜色
				SpecialMode: 0x10, //红色闪烁
				DstLed:      0,    //0为未启用
				PostUrl:     "",
			}
			camera.Create()
		}

	}
	DB.AutoMigrate(&Camera{})
}

//新建
func (camera *Camera) Create() (uint, error) {
	if err := DB.Create(camera).Error; err != nil {
		return 0, err
	}
	return camera.ID, nil
}

//根据ID获取摄像头下面的信息,如果auto为true则自动推断该摄像头下面所有的区域
func GetCameraByID(id uint, auto bool) (Camera, error) {
	var camera Camera
	result := DB.Preload("Area").Find(&camera, id)
	//result := DB.Set("gorm:auto_preload", auto).Find(&camera, id)
	return camera, result.Error
}

//获取所有信息,如果auto为true则自动推断该摄像头下面所有的区域
func GetAllCamera(auto bool) ([]Camera, error) {
	var cameras []Camera
	var result *gorm.DB
	if auto {
		result = DB.Preload("Area").Find(&cameras)
	} else {
		result = DB.Find(&cameras)
	}
	//result := DB.Set("gorm:auto_preload", auto).Find(&cameras)
	return cameras, result.Error
}

//更新UpCameraPara的数据 (单个数据)
func (camera *Camera) UpCameraPara(para string, status interface{}) error {
	return DB.Model(&camera).Update(para, status).Error
}

//更新UpCameraParas的数据 (多个数据)
func (camera *Camera) UpCameraParas(paras map[string]interface{}) error {
	return DB.Model(&camera).Updates(paras).Error
}

//获取实际上摄像头对应的ip
func (camera *Camera) GetCameraConLedIp() string {
	var conLedIp string
	if camera.DstLed == 0 {
		conLedIp = camera.SrcLedIp

	} else {
		dstCamera, err := GetCameraByID(camera.DstLed, false)
		if err == nil {
			conLedIp = dstCamera.SrcLedIp
		}
	}
	return conLedIp
}
