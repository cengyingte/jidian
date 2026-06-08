package main

import (
	"fmt"
	"image"
	"snpack/gcv"
)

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

	roi := image.Rect(10, 90, 367-10, 716-90) // 这里可以根据需求修改裁剪区域

	image1_src := gcv.IMRead("open.jpg", gcv.IMReadUnchanged)
	defer image1_src.Close()
	image1 := image1_src.Region(roi)
	defer image1.Close()

	image2_src := gcv.IMRead("close.jpg", gcv.IMReadUnchanged)
	defer image2_src.Close()
	image2 := image2_src.Region(roi)
	defer image2.Close()

	ssim := gcv.ComputeSsim(&image1, &image2)
	fmt.Printf("ssim %v\n", ssim)
	select {}
}
