package models

import (
	"os"
	"yljd/pkg/logtool"
	"yljd/pkg/utilstool"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/config"
)

var (
	confiPath string
	conf      config.Configer
	confFlag  bool
)

func hashTableInit() {
	confiPath = utilstool.GetAbsPath() + "/conf/user.conf"

	if _, err := os.Stat(confiPath); os.IsNotExist(err) {
		os.Create(confiPath)
		confFlag = true
	}

	c, err := config.NewConfig("ini", confiPath)
	if err != nil {
		beego.Error("hashTable init err")
		return
	}
	conf = c

	if confFlag {
		addDefaultDevice()
		addDefaultLan()
		addDefaultPerson()
		addDefaultPlatfrom()
		addDefaultWhb()
	}

	addDefaultVersion()

	addIptables()

	logtool.Handler.Info("models table init successful")
}
