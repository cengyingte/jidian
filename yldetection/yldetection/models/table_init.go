package models

import (
	"os"

	"gitee.com/wulalade/hwpack/utils"
	"github.com/astaxie/beego"
	"github.com/astaxie/beego/config"
)

var (
	confiPath string
	conf      config.Configer
	confFlag  bool
)

func hashTableInit() {
	confiPath = utils.GetWorkPath() + "/conf/user.conf"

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
		// addDefaultDevice()
		// addDefaultLan()
		// addDefaultPerson()
		// addDefaultPlatfrom()
		// addDefaultCamera()
		ReSetDefault()
	}

	// addDefaultVersion()

	// addIptables()
}
