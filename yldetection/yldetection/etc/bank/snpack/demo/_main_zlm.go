package main

import (
	"snpack/zlmedia"
	"time"
)

func main() {

	zlmedia.Mk_env_init("c_api.ini", "default.pem")
	// zlmedia.Mk_http_server_start(48080, 0)
	// zlmedia.Mk_rtsp_server_start(554, 0)
	// zlmedia.Mk_rtmp_server_start(1935, 0)
	// zlmedia.Mk_rtc_server_start(8000)
	zlmedia.Mk_events_listen()
	defer zlmedia.Mk_stop_all_server()
	zlmedia.InitFlag_change()

	go func() {
		time.Sleep(time.Second * 2)
		zlmedia.Play()
	}()
	select {}
}
