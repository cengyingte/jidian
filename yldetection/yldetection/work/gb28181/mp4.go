package gb28181

import (
	"fmt"
	"strings"
	"yldetection/models"
	"yldetection/work/zlm"
)

var push_time int32 = 0
var last_app string = ""
var last_stream string = ""

func pushMp4ToPS(r models.Record, pt, ssrc int, serverip string, serverport int) {
	// defer atomic.AddInt32(&push_time, -1)
	app := r.App
	stream := r.Stream
	if app == "" {
		app = "record"
	}
	if stream == "" {
		stream = strings.Replace(r.FilePath, record_path, "", -1)
	}
	last_app = app
	last_stream = stream
	start_ok := zlm.ZlmStartPushRtpMp4(app, stream, ssrc, serverip, serverport, rtp_udp)
	fmt.Printf("pushMp4ToPS %s: %v,ssrc :%d,serverip :%s,serverport :%d\n",
		r.FilePath,
		start_ok,
		ssrc,
		serverip,
		serverport,
	)

}
