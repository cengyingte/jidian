package pushFlow

import (
	"gitee.com/wulalade/hwpack/utils"
	"github.com/astaxie/beego"
	"github.com/gogf/gf/os/gproc"
)

func init() {

	if utils.GetPlatformValue() == utils.Windows {
		handler.ip = utils.GetEthIp("WLAN")
	} else {
		handler.ip = utils.GetEthIp("eth0")
	}
	handler.Pub_ch = make(chan ControlPub, 5)

	handler.gprocManger = gproc.NewManager()

	media_type, _ := beego.AppConfig.Int("media")
	if media_type == 0 {
		handler.rtcUrl = "http://%s:%d/live?port=1935&app=live&stream=stream%d"
	} else if media_type == 1 {
		handler.rtcUrl = "http://%s:%d/live/stream%d.flv"
	} else if media_type == 2 {
		// handler.rtcUrl = "http://%s:40080/live/stream%d.live.flv"
		// handler.rtcUrl = "http://%s:%d/live/stream%d.live.flv"
		handler.rtcUrl = "http://%s:%d/live/stream%d.live.flv"
		// handler.rtcUrl = "http://%s:%d/api/media/stream%d.live.flv"
		handler.rtcUrl2 = "/api/media/stream%d.live.flv"
	}

	// go pushFlowProcess(&handler)
}
