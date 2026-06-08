package zlm

import (
	"fmt"
	"net/url"
)

// http://127.0.0.1/index/api/getSnap?url=rtmp://127.0.0.1/record/robot.mp4&timeout_sec=10&expire_sec=3
// 抓图 地址,按秒,希望保存时间
func ZlmSnap(src_url string, timeout_sec int, expire_sec int) (bool, []byte) {
	url := fmt.Sprintf(
		"%s/index/api/getSnap?secret=%s&url=%s&timeout_sec=%d&expire_sec=%d",
		config.Media.RESTFUL,
		config.Media.Secret,
		url.QueryEscape(src_url),
		timeout_sec,
		expire_sec,
	)
	body, err := GetRequest(url)
	if err != nil {
		// logrus.Errorln("get stream rtpInfo fail,", err)
		return false, []byte{}
	}
	return true, body
}
