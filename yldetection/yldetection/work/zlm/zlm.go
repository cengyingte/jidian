package zlm

import (
	"fmt"
	"net/url"
)

type mediaOnline struct {
	Code   int  `json:"code"`
	Online bool `json:"online"`
}
type mediaRsp struct {
	Code int `json:"code"`
}

// zlm 获取是否存在
func ZlmGetIsMediaOnline(live, stream string) bool {
	res := mediaOnline{}
	body, err := GetRequest(config.Media.RESTFUL + "/index/api/isMediaOnline?secret=" + config.Media.Secret + "&schema=rtmp&vhost=__defaultVhost__" + "&app=" + live + "&stream=" + stream)
	if err != nil {
		// logrus.Errorln("get stream rtpInfo fail,", err)
		//fmt.Printf("get stream rtpInfo fail1,%v\n", err)
		return false
	}
	if err = JSONDecode(body, &res); err != nil {
		// logrus.Errorln("get stream rtpInfo fail,", err)
		//fmt.Printf("get stream rtpInfo fail2,%v\n", err)
		return false
	}
	if res.Code != 0 || res.Online == false {
		return false
	}
	return true
}

// 开始推送rtp流
func ZlmStartPushRtp(app, stream string, ssrc int, dst_url string, dst_port int, is_udp int) bool {
	url := fmt.Sprintf(
		// "%s/index/api/startSendRtp?secret=%s&vhost=__defaultVhost__&app=%s&stream=%s&ssrc=%d&dst_url=%s&dst_port=%d&is_udp=1&src_port=%d",
		// "%s/index/api/startSendRtp?secret=%s&vhost=__defaultVhost__&app=%s&stream=%s&ssrc=%d&dst_url=%s&dst_port=%d&is_udp=1",
		// "%s/index/api/startSendRtp?secret=%s&vhost=__defaultVhost__&app=%s&stream=%s&ssrc=%d&dst_url=%s&dst_port=%d&is_udp=0",
		"%s/index/api/startSendRtp?secret=%s&vhost=__defaultVhost__&app=%s&stream=%s&ssrc=%d&dst_url=%s&dst_port=%d&is_udp=%d",
		config.Media.RESTFUL,
		config.Media.Secret,
		app,
		stream,
		ssrc,
		dst_url,
		dst_port,
		is_udp,
		// dst_port,
	)
	res := mediaRsp{}
	body, err := GetRequest(url)
	if err != nil {
		// logrus.Errorln("get stream rtpInfo fail,", err)
		return false
	}
	if err = JSONDecode(body, &res); err != nil {
		// logrus.Errorln("get stream rtpInfo fail,", err)
		return false
	}
	if res.Code != 0 {
		return false
	}
	return true
}

// 开始推送rtp流
func ZlmStartPushRtpMp4(app, stream string, ssrc int, dst_url string, dst_port int, is_udp int) bool {
	url := fmt.Sprintf(
		// "%s/index/api/startSendRtp?secret=%s&vhost=__defaultVhost__&app=%s&stream=%s&ssrc=%d&dst_url=%s&dst_port=%d&is_udp=1&src_port=%d&from_mp4=1",
		// "%s/index/api/startSendRtp?secret=%s&vhost=__defaultVhost__&app=%s&stream=%s&ssrc=%d&dst_url=%s&dst_port=%d&is_udp=1&from_mp4=1",
		// "%s/index/api/startSendRtp?secret=%s&vhost=__defaultVhost__&app=%s&stream=%s&ssrc=%d&dst_url=%s&dst_port=%d&is_udp=0&from_mp4=1",
		"%s/index/api/startSendRtp?secret=%s&vhost=__defaultVhost__&app=%s&stream=%s&ssrc=%d&dst_url=%s&dst_port=%d&is_udp=%d&from_mp4=1",
		config.Media.RESTFUL,
		config.Media.Secret,
		app,
		stream,
		ssrc,
		dst_url,
		dst_port,
		// dst_port,
		is_udp,
	)
	res := mediaRsp{}
	body, err := GetRequest(url)
	if err != nil {
		// logrus.Errorln("get stream rtpInfo fail,", err)
		return false
	}
	if err = JSONDecode(body, &res); err != nil {
		// logrus.Errorln("get stream rtpInfo fail,", err)
		return false
	}
	if res.Code != 0 {
		return false
	}
	return true
}

// 停止推送
func ZlmStopPushRtp(app, stream string) bool {
	url := fmt.Sprintf(
		"%s/index/api/stopSendRtp?secret=%s&vhost=__defaultVhost__&app=%s&stream=%s",
		config.Media.RESTFUL,
		config.Media.Secret,
		app,
		stream,
	)
	res := mediaRsp{}
	body, err := GetRequest(url)
	if err != nil {
		// logrus.Errorln("get stream rtpInfo fail,", err)
		return false
	}
	if err = JSONDecode(body, &res); err != nil {
		// logrus.Errorln("get stream rtpInfo fail,", err)
		return false
	}
	if res.Code != 0 {
		return false
	}
	return true
}

// 添加zlm推流代理
func ZlmAddStreamProxy(app, stream string, src string, auto_close bool, enable_mp4 bool) bool {
	url := fmt.Sprintf(
		"%s/index/api/addStreamProxy?secret=%s&vhost=__defaultVhost__&app=%s&stream=%s&url=%s&auto_close=%v&enable_mp4=%v",
		config.Media.RESTFUL,
		config.Media.Secret,
		app,
		stream,
		url.QueryEscape(src),
		auto_close, //自动关闭
		enable_mp4, //是否开启MP4录制
	)
	res := mediaRsp{}
	body, err := GetRequest(url)
	if err != nil {
		// logrus.Errorln("get stream rtpInfo fail,", err)
		return false
	}
	if err = JSONDecode(body, &res); err != nil {
		// logrus.Errorln("get stream rtpInfo fail,", err)
		return false
	}
	if res.Code != 0 {
		return false
	}
	return true
}

// // 关闭ffmpeg
// func ZlmCloseFFmpeg(app, stream string) bool {
// 	url := fmt.Sprintf(
// 		"%s/index/api/close_stream?secret=%s&schema=rtmp&vhost=__defaultVhost__&app=%s&stream=%s",
// 		config.Media.RESTFUL,
// 		config.Media.Secret,
// 		app,
// 		stream,
// 	)
// 	res := mediaRsp{}
// 	body, err := GetRequest(url)
// 	if err != nil {
// 		// logrus.Errorln("get stream rtpInfo fail,", err)
// 		return false
// 	}
// 	if err = JSONDecode(body, &res); err != nil {
// 		// logrus.Errorln("get stream rtpInfo fail,", err)
// 		return false
// 	}
// 	if res.Code != 0 {
// 		return false
// 	}
// 	return true
// }

// //发送mp4到rtmp
// func ZlmStartPushMp4ToRtmp(src_url string, stream string) bool {
// 	url := fmt.Sprintf(
// 		"%s/index/api/addFFmpegSource?secret=%s&src_url=%s&dst_url=rtmp://127.0.0.1:1935/live/%s&timeout_ms=5000&enable_hls=0&enable_mp4=0&ffmpeg_cmd_key=copy_ffmpeg.cmd",
// 		config.Media.RESTFUL,
// 		config.Media.Secret,
// 		src_url,
// 		stream,
// 	)
// 	res := mediaRsp{}
// 	body, err := GetRequest(url)
// 	if err != nil {
// 		return false
// 	}
// 	if err = JSONDecode(body, &res); err != nil {
// 		// logrus.Errorln("get stream rtpInfo fail,", err)
// 		return false
// 	}
// 	if res.Code != 0 {
// 		return false
// 	}
// 	return true
// }
