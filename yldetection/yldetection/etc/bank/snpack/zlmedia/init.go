package zlmedia

import "sync/atomic"

var flag int32 = 0

func InitFlag_change() {
	atomic.StoreInt32(&flag, 1)
}

func init() {
	go task()
}

func task() {
	Mk_env_init("c_api.ini", "default.pem")
	// Mk_http_server_start(48080, 0)
	// Mk_rtsp_server_start(554, 0)
	// Mk_rtmp_server_start(1935, 0)
	// Mk_rtc_server_start(8000)
	Mk_events_listen()
	defer Mk_stop_all_server()
	atomic.StoreInt32(&flag, 1)
	select {}
}
