package main

import (
	"yldetection/models"
	_ "yldetection/routers"
	"yldetection/work"

	"gitee.com/wulalade/hwpack/loglog"
	"gitee.com/wulalade/hwpack/utils"

	//"net/http"
	//_ "net/http/pprof"

	"github.com/astaxie/beego"
)

//	func init() {
//		absPath := utils.GetWorkPath()
//		if _, err := os.Stat(absPath + "/init.sh"); !os.IsNotExist(err) {
//			os.Chmod(absPath+"/init.sh", 0x777)
//			gproc.ShellExec(absPath + "/init.sh")
//		}
//	}

var (
	AppName     string // 应用名称
	AppVersion  string // 应用版本
	AppPlatform string // 运行的硬件
	DES         string //用来区分是哪个平台的
	// BuildTime  string // 编译时间
	// GoVersion  string // Golang信息
)

func main() {
	//在线调试工具
	//go func() {
	//	log.Println(http.ListenAndServe(":8081", nil))
	//}()
	//PrivateTmp=true

	loglog.Handler.Info("yldetection start !!!")
	work.Init(AppVersion, AppPlatform, DES, AppName)
	models.StartInitBoard()

	go work.Work()

	//获取当前路径,增加后可绝对路径运行beego的程序
	// relativePath := utils.GetWorkPath()
	// staticPath := relativePath + "/static"
	// beego.SetStaticPath("/static", staticPath)
	// viewsPath := relativePath + "/views"
	// beego.SetViewsPath(viewsPath)
	// beego.LoadAppConfig("ini", relativePath+"/conf/app.conf")
	dir := utils.GetWorkPath()
	beego.LoadAppConfig("ini", dir+"/conf/app.conf")
	beego.SetStaticPath("/static", dir+"/dist/static")
	beego.SetStaticPath("/", dir+"/dist")
	beego.SetViewsPath(dir + "/dist")

	// beego.SetLevel(beego.LevelError)
	beego.BConfig.MaxMemory = 512 << 20
	beego.Run()

}
