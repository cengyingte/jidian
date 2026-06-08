package main

import (
	"fmt"
	"snpack/gcv"
	"snpack/gdo/gall/gmubiaojiance"
	"snpack/gdo/gimage"
	"snpack/gdo/gimage/imagenormal"
	"time"
)

func do(pub_chan chan gimage.Gimage) {
	mat := gcv.IMRead("./1.jpg", gcv.IMReadUnchanged)
	img := imagenormal.NewImageFromGcv(&mat, -1)
	pub_chan <- img
}
func main() {

	// zlmedia.Mk_env_init("c_api.ini", "default.pem")
	// // zlmedia.Mk_http_server_start(48080, 0)
	// // zlmedia.Mk_rtsp_server_start(554, 0)
	// // zlmedia.Mk_rtmp_server_start(1935, 0)
	// // zlmedia.Mk_rtc_server_start(8000)
	// zlmedia.Mk_events_listen()
	// defer zlmedia.Mk_stop_all_server()
	// zlmedia.InitFlag_change()

	// go func() {
	// 	time.Sleep(time.Second * 2)
	// 	zlmedia.Play()
	// }()

	pub_chan := make(chan gimage.Gimage, 5)

	ghandler_1 := gmubiaojiance.NewHandler("2", "/home/xmrbi/data/yldetection/etc/model/mubiao/0.853_yolo11x-metro.transd.onnx", 0, 0, pub_chan, nil, 0, 0)
	defer ghandler_1.Close()

	go func() {
		ghandler_1.StartSkip()
		do(pub_chan)
		time.Sleep(time.Second)
		ghandler_1.StopSkip()
		do(pub_chan)
		time.Sleep(time.Second)
	}()

	out_chan := ghandler_1.GetChan()
	for {
		value := <-out_chan
		ti := value.GetTime()
		detection := value.GetValue()
		fmt.Printf("time %s,%v\n", ti.Format(time.DateTime), detection)
	}
	select {}
}
