package middleware

import (
	"strings"
	"time"
	"yljd/models"

	"github.com/astaxie/beego"
	"github.com/dgrijalva/jwt-go"
)

var jk = beego.AppConfig.String("jwtkey")
var JwtKey = []byte(jk)

var code int

type MyClaims struct {
	Username string `json:"username"`
	jwt.StandardClaims
}

// 生成token
func SetToken(username string) (string, int) {
	//expireTime := time.Now().Add(5 * time.Second) //过期时间5s
	expireTime := time.Now().Add(24 * time.Hour) //过期时间24小时
	// expireTime := time.Now().Add(1 * time.Hour) //过期时间1小时
	// expireTime := time.Now().Add(5 * time.Second) //过期时间5秒
	setClaim := MyClaims{
		Username: username,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expireTime.Unix(), //过期时间（时间戳）
			Issuer:    "xmrbi",           //发行者
		},
	}

	reqClaim := jwt.NewWithClaims(jwt.SigningMethodHS256, setClaim) //生成token
	token, err := reqClaim.SignedString(JwtKey)                     //转换为字符串
	if err != nil {
		return "", models.ERROR
	}
	return token, models.SUCCSE
}

// 验证token
func CheckToken(token string) (*MyClaims, int) {
	setToken, _ := jwt.ParseWithClaims(token, &MyClaims{}, func(token *jwt.Token) (interface{}, error) {
		return JwtKey, nil
	})

	if key, _ := setToken.Claims.(*MyClaims); setToken.Valid {
		return key, models.SUCCSE
	} else {
		// return nil, models.ERROR
		return key, models.ERROR
	}

}

// 从token获取用户名
func FromTokenGetName(tokenHeader, index string) string {
	//token不存在
	if tokenHeader == "" {
		return ""
	}

	//token字符串格式错误
	checkToken := strings.SplitN(tokenHeader, " ", 2)
	if len(checkToken) != 2 && checkToken[0] != index {
		return ""
	}

	//token验证失败
	key, tCode := CheckToken(checkToken[1])
	if tCode == models.ERROR {
		return ""
	}

	// token过期
	if time.Now().Unix() > key.ExpiresAt {
		return ""
	}

	return key.Username
}
