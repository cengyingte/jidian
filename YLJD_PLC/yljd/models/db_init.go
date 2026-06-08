package models

import (
	"os"
	"yljd/pkg/logtool"
	"yljd/pkg/utilstool"

	"gorm.io/driver/sqlite"
	// "github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// type UserModel struct {
// 	USERDATA  string `gorm:"primarykey"`
// 	CreatedAt time.Time
// 	UpdatedAt time.Time
// 	DeletedAt gorm.DeletedAt `gorm:"index"`
// }

const (
	relativePath = "/etc/"
	dbName       = "init.db"
)

var DbPath string

// DB 数据库链接单例
var DB *gorm.DB

func dbTableInit() {
	var (
		db  *gorm.DB
		err error
	)
	//相对路径
	DbPath = utilstool.GetAbsPath() + relativePath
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
	db.Config.Logger.LogMode(logger.Silent)
	DB = db
	// 设置连接池大小

	sqlDB, err := db.DB()
	if err == nil {
		sqlDB.SetMaxIdleConns(6)
		sqlDB.SetMaxOpenConns(64)
	}

	addDefaultDb()

	logtool.Handler.Info("models db init successful")
}

func addDefaultDb() {
	if !DB.Migrator().HasTable(&DeviceTable{}) {
		DB.Migrator().CreateTable(&DeviceTable{})
	}
	if !DB.Migrator().HasTable(&NodeTable{}) {
		DB.Migrator().CreateTable(&NodeTable{})
	}
	if !DB.Migrator().HasTable(&RegisterTable{}) {
		DB.Migrator().CreateTable(&RegisterTable{})
	}
	if !DB.Migrator().HasTable(&PlatformTable{}) {
		DB.Migrator().CreateTable(&PlatformTable{})
		// addDefaultMap()
	}
	DB.AutoMigrate(&DeviceTable{})
	DB.AutoMigrate(&NodeTable{})
	DB.AutoMigrate(&RegisterTable{})
	DB.AutoMigrate(&PlatformTable{})

	if !DB.Migrator().HasTable(&JobTable{}) {
		DB.Migrator().CreateTable(&JobTable{})
	}
	DB.AutoMigrate(&JobTable{})
	//devices, _ := GetAllDevice(false, false)
	//ExportExcel(devices, []NodeTable{}, []RegisterTable{}, "test.xlsx")
}
