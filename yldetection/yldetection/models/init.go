package models

import (
	"os"
	"time"

	"gitee.com/wulalade/hwpack/loglog"
	"gitee.com/wulalade/hwpack/utils"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	relativePath = "/etc/"
	dbName       = "init.db"
)

type HashTable struct {
	// 表字段
	gorm.Model
	Section string `gorm:"type:varchar(256);not null" validate:"required"` //选区
	SKey    string `gorm:"type:varchar(256);not null" validate:"required"` //键值
	SValue  string `gorm:"type:varchar(256);not null" validate:"required"` //表值
}

var DbPath string

// DB 数据库链接单例
var DB *gorm.DB

func init() {
	var (
		db  *gorm.DB
		err error
	)
	//db, err = gorm.Open(mysql.Open("xmrbi:xmrbi@tcp(127.0.0.1:3306)/xmrbi?charset=utf8mb4&parseTime=True&loc=Local&timeout=5s&readTimeout=6s"),
	//	&gorm.Config{})

	db, err = gorm.Open(mysql.Open("xmrbi:xmrbi@tcp(127.0.0.1:3306)/xmrbi?charset=utf8mb4&parseTime=True&loc=Local&timeout=5s&readTimeout=6s"),
		&gorm.Config{})

	if err != nil {
		//相对路径
		DbPath = utils.GetWorkPath() + relativePath
		if _, err := os.Stat(DbPath); os.IsNotExist(err) {
			//创建目录
			os.MkdirAll(DbPath, os.ModePerm)
		}
		//增加文件名
		DbPath = DbPath + dbName
		db, err = gorm.Open(sqlite.Open(DbPath), &gorm.Config{})
		if err != nil {
			return
		}
	} else {
		//如果是mysql连接,设置连接超时时间
		sqlDB, err := db.DB()
		if err == nil {
			sqlDB.SetMaxIdleConns(10)  //空闲连接数
			sqlDB.SetMaxOpenConns(140) //最大连接数
			sqlDB.SetConnMaxLifetime(time.Minute)
		}
	}

	db.Config.Logger.LogMode(logger.Silent)
	DB = db

	//新表单
	//初始化默认hashTable
	// addDefaultHashTable()
	hashTableInit()

	//添加默认账户
	addDefaultUser()

	//摄像头,识别结果
	addDefaultCamera()
	addDefaultArea()
	addDefaultResult()
	addDefaultRecord()
	addDefaultTask()
	addDefaultImage()

	//初始化外挂硬盘
	//addDefaultMobileDiskDb()
	loglog.Handler.Info("models init successful")
}

func ReSetDefault() {
	//复位网络信息
	ReSetDefaultBoard()

	addDefaultPlat()

	addDefaultJpge()
}
