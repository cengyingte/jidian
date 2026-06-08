package mmmm

import (
	"os"

	"gitee.com/wulalade/hwpack/loglog"
	"gitee.com/wulalade/hwpack/utils"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 数据库链接单例
var my_DB *gorm.DB

func init() {
	my_init()
}

const (
	relativePath = "/etc/"
	dbName       = "mmmm.db"
)

var DbPath string

func my_init() error {
	if my_DB != nil {
		return nil
	}
	var (
		db  *gorm.DB
		err error
	)
	//db, err = gorm.Open(mysql.Open("xmrbi:xmrbi@tcp(127.0.0.1:3306)/xmrbi?charset=utf8mb4&parseTime=True&loc=Local&timeout=5s&readTimeout=6s"),
	//	&gorm.Config{})
	// var jInfo models.JpgeInfo
	// jInfo.Read()
	// url := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&timeout=10s&readTimeout=10s", jInfo.SqlUser, jInfo.SqlPass, jInfo.SqlIp, jInfo.SqlBase)
	// // db, err = gorm.Open(mysql.Open("epms:xmrbi.EPMS@3967968@tcp(172.16.180.51:3306)/xmrbi-ai-app-test?charset=utf8mb4&parseTime=True&loc=Local&timeout=5s&readTimeout=6s"),
	// // 	&gorm.Config{})
	// db, err = gorm.Open(mysql.Open(url),
	// 	&gorm.Config{})
	// if err == nil {
	// 	//如果是mysql连接,设置连接超时时间
	// 	sqlDB, err := db.DB()
	// 	if err == nil {
	// 		sqlDB.SetMaxIdleConns(16) //空闲连接数
	// 		// sqlDB.SetMaxOpenConns(500) //最大连接数
	// 		sqlDB.SetMaxOpenConns(96) //最大连接数
	// 		sqlDB.SetConnMaxLifetime(time.Minute)
	// 	}
	// 	db.Config.Logger.LogMode(logger.Silent)
	// 	my_DB = db
	// 	fmt.Printf("mysql init successful\n")
	// } else {
	// 	return err
	// }
	DbPath = utils.GetWorkPath() + relativePath
	if _, err := os.Stat(DbPath); os.IsNotExist(err) {
		//创建目录
		os.MkdirAll(DbPath, os.ModePerm)
	}
	//增加文件名
	DbPath = DbPath + dbName
	db, err = gorm.Open(sqlite.Open(DbPath), &gorm.Config{})
	if err != nil {
		return err
	}

	db.Config.Logger.LogMode(logger.Silent)
	my_DB = db

	autoMigrate()

	return nil
}

func autoMigrate() {
	if err := my_DB.AutoMigrate(&AiModel{}); err != nil {
		loglog.Handler.Info("auto err: %v", err)
	}
	// if err := my_DB.AutoMigrate(&AiScene{}, &AiModelLabel{}, &AiSceneAiModelLabels{}); err != nil {
	// 	loglog.Handler.Info("auto err: %v", err)
	// }
	if err := my_DB.AutoMigrate(&AiScene{}, &AiModelLabel{}); err != nil {
		loglog.Handler.Info("auto err: %v", err)
	}
	if err := my_DB.AutoMigrate(&AiPost{}); err != nil {
		loglog.Handler.Info("auto err: %v", err)
	}

	if err := my_DB.AutoMigrate(&AiStream{}); err != nil {
		loglog.Handler.Info("auto err: %v", err)
	}
	if err := my_DB.AutoMigrate(&AiModelLabelPara{}); err != nil {
		loglog.Handler.Info("auto err: %v", err)
	}
	if err := my_DB.AutoMigrate(&AiShowList{}); err != nil {
		loglog.Handler.Info("auto err: %v", err)
	}
	if err := my_DB.AutoMigrate(&AiExample{}); err != nil {
		loglog.Handler.Info("auto err: %v", err)
	}
}
