package main

import (
	"fmt"
	"snpack/gai"
	"snpack/profile"
	"snpack/sun/yongdu"
	"strings"
)

func rtmppipe(serverip string, imei string) string {
	if serverip == "" {
		serverip = "192.168.1.233:1935"
	}
	if imei == "" {
		imei = "test"
	}
	capParams := []string{
		"appsrc",
		"! videoconvert ",
		// "! videoscale",
		// "! video/x-raw,width=640,height=480",
		// "! video/x-raw,format=BGRx",
		"! nvvidconv",
		"! nvv4l2h264enc bitrate=2000000",
		// "! video/x-h264,stream-format=(string)byte-stream,alignment=(string)au",
		"! h264parse",
		// "! queue",
		"! flvmux",
		fmt.Sprintf("! rtmpsink sync=false location=rtmp://%s/live/%s", serverip, imei),
	}
	return strings.Join(capParams, " ")
}

func main() {
	// go func() {
	// 	g, err := gai.NewGai("1")
	// 	if err != nil {
	// 		fmt.Println("open err")
	// 		return
	// 	}
	// 	g.PushSet(true, rtmppipe("", "test1"), "", 0, 0, 0)
	// 	g.Start()
	// }()
	ch := make(chan gai.GResult, 10)
	// gai.AddFuncHandler("test", test)
	// g, err := gai.NewGai("1")

	yongdu.Init("/home/xmrbi/project/snpack/lib/yongdu/")
	gai.AddFuncHandler("yongdu", yongdu.Handle_Callback)
	// biaoshipai.Init("/home/xmrbi/project/snpack/lib/biaoshipai/")
	// gai.AddFuncHandler("biaoshipai", biaoshipai.Handle_Callback)

	//g, err := gai.NewGai("./output.mp4")
	g, err := gai.NewGai("rtsp://admin:Xmrbi@3967968@192.168.41.57:554/Streaming/Channels/101?transportmode=unicast&profile=Profile_1")
	if err != nil {
		fmt.Println("open err")
		return
	}
	// var p profile.Biaoshipai
	var p profile.Yongdu
	p.Draw = 1
	p.Id = 1
	g.SetParas(p)
	g.SetFps(3)
	// g.SetSunfa("biaoshipai")
	g.SetSunfa("yongdu")
	g.PushSet(true, rtmppipe("", ""), "", 0, 0, 0)
	g.SetOutChan(ch, false)
	go g.Start()
	// go func() {
	// 	for {
	// 		time.Sleep(time.Second * 10)
	// 		p.Draw = 1
	// 		g.SetParas(p)
	// 		time.Sleep(time.Second * 10)
	// 		p.Draw = 0
	// 		g.SetParas(p)
	// 	}
	// }()

	g0, err := gai.NewGai("rtsp://admin:Xmrbi@3967968@192.168.41.58:554/Streaming/Channels/101?transportmode=unicast&profile=Profile_1")
	// g0, err := gai.NewGai("1")
	// g, err := gai.NewGai("rtsp://admin:Xmrbi@3967968@192.168.41.57:554/Streaming/Channels/101?transportmode=unicast&profile=Profile_1")
	if err != nil {
		fmt.Println("open err")
		return
	}

	var p0 profile.Yongdu
	p0.Draw = 1
	p0.Id = 0
	g0.SetParas(p0)
	g0.SetFps(3)
	g0.SetSunfa("yongdu")
	g0.PushSet(true, rtmppipe("", "test1"), "", 0, 0, 0)
	g0.SetOutChan(ch, false)
	go g0.Start()

	// go func() {
	// 	time.Sleep(time.Second * 20)
	// 	fmt.Println("true")
	// 	g0.SetParas(p0)
	// }()
	fmt.Println("wait")
	for {
		v, ok := <-ch
		if ok {
			fmt.Println("v", v.Name)
			fmt.Println("v data", string(v.Data))

			v.Img.Close()

		}
	}

}
