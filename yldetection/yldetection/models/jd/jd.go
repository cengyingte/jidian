package jd

import (
	// "github.com/glebarez/sqlite"
	"os"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func addDefaultDb(db *gorm.DB) {
	if !db.Migrator().HasTable(&DeviceTable{}) {
		db.Migrator().CreateTable(&DeviceTable{})
	}
	if !db.Migrator().HasTable(&NodeTable{}) {
		db.Migrator().CreateTable(&NodeTable{})
	}
	if !db.Migrator().HasTable(&RegisterTable{}) {
		db.Migrator().CreateTable(&RegisterTable{})
	}
	if !db.Migrator().HasTable(&PlatformTable{}) {
		db.Migrator().CreateTable(&PlatformTable{})
	}
	if !db.Migrator().HasTable(&JobTable{}) {
		db.Migrator().CreateTable(&JobTable{})
	}
	db.AutoMigrate(&DeviceTable{})
	db.AutoMigrate(&NodeTable{})
	db.AutoMigrate(&RegisterTable{})
	db.AutoMigrate(&PlatformTable{})
	db.AutoMigrate(&JobTable{})
}

func NewJdDb(path, name string) (*gorm.DB, error) {
	var (
		db  *gorm.DB
		err error
	)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		//创建目录
		os.MkdirAll(path, os.ModePerm)
	}
	dbPath := path + "/" + name
	db, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return db, err
	}
	db.Config.Logger.LogMode(logger.Silent)
	sqlDB, err := db.DB()
	if err == nil {
		sqlDB.SetMaxIdleConns(6)
		sqlDB.SetMaxOpenConns(64)
	}

	addDefaultDb(db)

	return db, err
}
