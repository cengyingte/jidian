package savejpg

import (
	"crypto/tls"
	"net/url"
	"time"

	"gitee.com/wulalade/hwpack/loglog"
	"github.com/astaxie/beego/httplib"
	"github.com/icholy/digest"
)

// 获取地址的图片
func GetHttpJpge(src_url string, timeout_sec int) (bool, []byte) {

	// 解析用户名
	var new_url, user, pass string
	u, err := url.Parse(src_url)
	if err == nil && u.User != nil {
		user = u.User.Username()
		pass, _ = u.User.Password()
		u.User = nil
		new_url = u.String()
	}

	if new_url != "" && user != "" && pass != "" {
		req := httplib.Get(new_url)
		req.SetTimeout(time.Second*5, time.Second*time.Duration(timeout_sec))
		req.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
		req.SetTransport(&digest.Transport{
			Username: user,
			Password: pass,
		})

		body, err := req.Bytes()
		if err != nil {
			loglog.Handler.Info("GetHttpJpge %s: err %v\n", src_url, err)
			return false, []byte{}
		}

		return true, body
	}

	req := httplib.Get(src_url)
	req.SetTimeout(time.Second*5, time.Second*time.Duration(timeout_sec))
	req.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})

	body, err := req.Bytes()
	if err != nil {
		loglog.Handler.Info("GetHttpJpge %s: err %v\n", src_url, err)
		return false, []byte{}
	}

	return true, body
}
