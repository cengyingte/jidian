package routers

import (
	"net/http"
	"strings"
	"time"
	"yldetection/controllers"
	"yldetection/middleware"
	"yldetection/models"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/context"
	"github.com/astaxie/beego/plugins/cors"
)

// 用户是否登录判断的过滤函数
var FilterUser = func(ctx *context.Context) {
	tokenHeader := ctx.Request.Header.Get("Authorization")

	if ctx.Request.RequestURI != "/api/login/check" && ctx.Request.RequestURI != "/api/board/upload" && ctx.Request.RequestURI != "/api/board/autoupload" && !strings.Contains(ctx.Request.RequestURI, "/api/media") {

		//token不存在
		if tokenHeader == "" {
			code := models.ERROR_TOKEN_NOT_EXIST //token不存在
			ctx.RenderMethodResult(map[string]interface{}{
				"code":    code,
				"message": models.GetErrmsg(code),
			})
			//beego.Info("token不存在")
			return
		}

		//token字符串格式错误
		checkToken := strings.SplitN(tokenHeader, " ", 2)
		if len(checkToken) != 2 && checkToken[0] != "xmrbiUser" {
			code := models.ERROR_TOKEN_NOT_EXIST //token字符串格式错误
			ctx.RenderMethodResult(map[string]interface{}{
				"code":    code,
				"message": models.GetErrmsg(code),
			})
			//beego.Info("token字符串格式错误 : ", checkToken)
			return
		}

		//token验证失败
		key, tCode := middleware.CheckToken(checkToken[1])
		if tCode == models.ERROR {
			code := models.ERROR_TOKEN_NOT_EXIST //token验证失败
			ctx.RenderMethodResult(map[string]interface{}{
				"code":    code,
				"message": models.GetErrmsg(code),
			})
			//beego.Info("token验证失败")
			return
		}

		// token过期
		if time.Now().Unix() > key.ExpiresAt {
			code := models.ERROR_TOKEN_RUNTIME
			ctx.RenderMethodResult(map[string]interface{}{
				"code":    code,
				"message": models.GetErrmsg(code),
			})
			//beego.Info("token过期")
			return
		}

		//如果是新增或者删除用户,查询用户是否有权限此操作
		if ctx.Request.RequestURI == "/api/login/add&del" {
			user, _ := models.GetUser(key.Username)
			if user.Role != 1 {
				ctx.RenderMethodResult(map[string]interface{}{
					"code":    models.ERROR_USER_NO_RIGHT,
					"message": models.GetErrmsg(models.ERROR_USER_NO_RIGHT),
				})
				return
			}
		}

	}
	//beego.Info("token is successful")
}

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
	// beego.InsertFilter("/api/*", beego.BeforeRouter, FilterUser)

	//用户登录,修改,或者删除
	// beego.Router("/api/login/check", &controllers.LoginCheck{}, "post:Check")
	// beego.Router("/api/login/change", &controllers.LoginChange{}, "post:Change")
	// beego.Router("/api/login/add&del", &controllers.LoginAddDel{}, "get:GetAllUser;post:AddAndDelete")
	beego.Router("/api/login/check", &controllers.LoginCheck{}, "post:Check")
	beego.Router("/api/login/info", &controllers.LoginInfo{}, "get:GetInfo")
	beego.Router("/api/login/logout", &controllers.LoginLogout{}, "post:Logout")
	beego.Router("/api/login/change", &controllers.LoginChange{}, "post:Change")

	//获取系统运行信息,配置系统参数
	beego.Router("/api/board/system", &controllers.BoardSysInfo{}, "get:GetBoardSysInfo;post:SetBoardSysInfo")
	beego.Router("/api/board/reboot", &controllers.RebootCon{}, "post:Reboot")
	beego.Router("/api/board/upload", &controllers.UploadCon{}, "post:Upload;get:GetVersion")

	beego.Router("/api/board/autoupload/*", &controllers.AutoUploadCon{}, "post:Upload;get:GetNewVersion")
	//跟摄像头有关的参数
	//摄像头测试
	//beego.Router("/api/camera/test", &controllers.CameraTest{}, "get:GetCameraTest")
	//摄像头管理
	beego.Router("/api/camera/paras/*", &controllers.CameraParasCon{}, "get:GetCameraParasCon;post:PostCameraParasCon")
	//区域管理
	beego.Router("/api/camera/direction", &controllers.CameraDirectionCon{}, "post:PostCameraDirectionCon")
	//识别结果
	beego.Router("/api/camera/result", &controllers.CameraResultCon{}, "get:GetCameraResultCon;post:PostCameraResultCon")
	// //图片获取/api/camera/img
	// beego.Router("/api/camera/img", &controllers.CameraImgCon{}, "post:PostCameraImgCon")
	//返回base64
	beego.Router("/api/camera/img2", &controllers.CameraImgCon2{}, "post:PostCameraImgCon2")
	// //返回base64
	// beego.Router("/api/camera/imgShap", &controllers.CameraImgCon3{}, "post:PostCameraImgShapCon")

	//视频流获取/api/camera/flv
	beego.Router("/api/camera/flv", &controllers.CameraFlvCon{}, "post:PostCameraFlvCon")

	//历史记录查询
	beego.Router("/api/history/result", &controllers.HistoryResult{}, "post:PostHistoryReuslt")
	beego.Router("/api/history/img", &controllers.HistoryImg{}, "post:PostHistoryImg")
	beego.Router("/api/history/img2", &controllers.HistoryImg2{}, "post:PostHistoryImg2")

	beego.Handler("/api/media/*",
		http.StripPrefix(
			"/api/media/",
			s,
		),
	)

	beego.Router("/index/hook/*", &controllers.HookController{}, "post:Post")

	beego.Router("/ai/*", &controllers.AiController{}, "post:Post")
	beego.Router("/api/ai/*", &controllers.AiController{}, "post:Post")

	//测试post
	beego.Router("/api2/xiangwangji/post", &controllers.XianwangjiCon{}, "post:PostXiwangjiCon")
	beego.Router("/api2/xiangwangji_yhp/post", &controllers.XianwangjiYhpCon{}, "post:PostXiwangjiYhpCon")
	beego.Router("/api2/xiangwangji_zh/post", &controllers.XianwangjiZhCon{}, "post:PostXiwangjiZhCon")
}
