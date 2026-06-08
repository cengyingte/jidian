package main

import (
	"yljd/models"
	"yljd/pkg/configure"
	"yljd/pkg/logtool"
	"yljd/pkg/utilstool"
	_ "yljd/routers"
	"yljd/work"

	"github.com/astaxie/beego"
)

// CC=/usr/local/arm/arm-2014.05/bin/arm-none-linux-gnueabi-gcc CGO_ENABLED=1 GOOS=linux GOARCH=arm go build -ldflags="-w -s"
// CC=/usr/local/arm/gcc-linaro-5.5.0-2017.10-x86_64_arm-linux-gnueabihf/bin/arm-linux-gnueabihf-gcc CGO_ENABLED=1 GOOS=linux GOARCH=arm go build -ldflags="-w -s"
// CGO_ENABLED=0 GOOS=linux GOARCH=arm go build -ldflags="-w -s"
// go build -ldflags="-w -s"
// bee pack -ba="-ldflags "-s" -ldflags "-w""
// bee pack -ba="-ldflags "-s" -ldflags "-w"" -be CGO_ENABLED=0 -be GOOS=linux -be GOARCH=arm
// bee pack -ba="-ldflags "-s" -ldflags "-w"" -be CC=/usr/local/arm/gcc-linaro-5.5.0-2017.10-x86_64_arm-linux-gnueabihf/bin/arm-linux-gnueabihf-gcc -be CGO_ENABLED=1 -be GOOS=linux -be GOARCH=arm

// bee pack -ba="-ldflags "-s" -ldflags "-w"" -be CC=/usr/local/arm/arm-2011.03/bin/arm-none-linux-gnueabi-gcc -be CGO_ENABLED=1 -be GOOS=linux -be GOARCH=arm
// CC=/usr/local/arm/arm-2011.03/bin/arm-none-linux-gnueabi-gcc CGO_ENABLED=1 GOOS=linux GOARCH=arm go build -ldflags="-w -s"

// bee pack -ba="-ldflags "-s" -ldflags "-w"" -be CC=/usr/local/arm/arm-2014.05/bin/arm-none-linux-gnueabi-gcc -be CGO_ENABLED=1 -be GOOS=linux -be GOARCH=arm
// CC=/usr/local/arm/arm-2014.05/bin/arm-none-linux-gnueabi-gcc CGO_ENABLED=1 GOOS=linux GOARCH=arm go build -ldflags="-w -s"

//CGO_ENABLED="1" GOOS=linux GOARCH=arm CC=$CC CXX=$CXX go build -ldflags="-w -s"

func main() {
	configure.Init()
	models.StartInitBoard(true)
	logtool.Handler.Info("yljd init start")
	go work.Run()

	dir := utilstool.GetAbsPath()

	beego.LoadAppConfig("ini", dir+"/conf/app.conf")

	//原始的映射
	//beego.SetStaticPath("/static", dir+"/static")
	//beego.SetViewsPath(dir + "/views")

	//vue admin的映射
	beego.SetStaticPath("/static", dir+"/dist/static")
	beego.SetStaticPath("/", dir+"/dist")
	beego.SetViewsPath(dir + "/dist")

	beego.SetLevel(beego.LevelError)
	beego.Run()
}
