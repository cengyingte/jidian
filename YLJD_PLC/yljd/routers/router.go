package routers

import (
	"yljd/controllers"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/plugins/cors"
)

func init() {

	beego.InsertFilter("*", beego.BeforeRouter, cors.Allow(&cors.Options{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"POST", "GET", "PUT", "DELETE", "PATCH"},
		AllowHeaders:     []string{"Origin", "Authorization", "Access-Control-Allow-Origin", "Content-Type", "access_token"},
		ExposeHeaders:    []string{"Content-Length", "Access-Control-Allow-Origin"},
		AllowCredentials: true,
	}))

	beego.Router("/", &controllers.MainController{})

	//启用用户登录拦截器
	beego.InsertFilter("/api/*", beego.BeforeRouter, FilterUser)

	//用户登录
	beego.Router("/api/login/check", &controllers.LoginCheck{}, "post:Check")
	beego.Router("/api/login/info", &controllers.LoginInfo{}, "get:GetInfo")
	beego.Router("/api/login/logout", &controllers.LoginLogout{}, "post:Logout")
	beego.Router("/api/login/change", &controllers.LoginChange{}, "post:Change")

	//获取系统运行信息,配置系统参数
	//beego.Router("/api/board/system", &controllers.BoardSysInfo{}, "get:GetBoardSysInfo;post:SetBoardSysInfo")
	//beego.Router("/api/board/reboot", &controllers.RebootCon{}, "post:Reboot")

	//测试
	// beego.Router("/api/app/example", &controllers.AppExample{}, "post:Example")

	//获取系统运行信息,配置系统参数
	beego.Router("/api/board/system", &controllers.BoardSysInfo{}, "get:GetBoardSysInfo;post:SetBoardSysInfo")
	beego.Router("/api/board/upload", &controllers.UploadCon{}, "post:Upload;get:GetVersion")
	beego.Router("/api/board/reboot", &controllers.RebootCon{}, "post:Reboot")

	//beego.Router("/api/test", &controllers.TestCon{}, "post:TestPost;get:TestGet")
	beego.Router("/api/device", &controllers.DeviceCon{}, "post:DevicePost;get:DeviceGet")
}
