package routers

import (
	"strings"
	"time"
	"yljd/middleware"
	"yljd/models"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/context"
)

// 用户是否登录判断的过滤函数
var FilterUser = func(ctx *context.Context) {
	//beego.Info("FilterUser")
	tokenHeader := ctx.Request.Header.Get("Authorization")

	if ctx.Request.RequestURI != "/api/login/check" && ctx.Request.RequestURI != "/api/board/upload" && ctx.Request.RequestURI != "/api/test" && ctx.Request.RequestURI != "/api/device" {

		//token不存在
		if tokenHeader == "" {
			code := models.ERROR_TOKEN_WRONG //token不存在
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
			code := models.ERROR_TOKEN_WRONG //token字符串格式错误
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
			code := models.ERROR_TOKEN_WRONG //token验证失败
			ctx.RenderMethodResult(map[string]interface{}{
				"code":    code,
				"message": models.GetErrmsg(code),
			})
			//beego.Info("token验证失败")
			return
		}

		// token过期
		if time.Now().Unix() > key.ExpiresAt {
			// code := models.ERROR_TOKEN_WRONG
			code := models.ERROR_TOKEN_RUNTIME
			ctx.RenderMethodResult(map[string]interface{}{
				"code":    code,
				"message": models.GetErrmsg(code),
			})
			beego.Info("token过期")
			return
		}

	}
	//beego.Info("token is successful")
}
