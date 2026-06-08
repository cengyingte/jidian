package main

import (
	"fmt"
	"snpack/gai"
	"snpack/profile"
	"snpack/sun/cangku"
	"strings"
	"time"
)

type TargetInfo struct {
	Id      int       `json:"id"`      //识别id
	ClassID int       `json:"classID"` //种类
	Box     []float32 `json:"box"`     //位置信息
	Score   float32   `json:"score"`   //置信度
}

type TargetRec struct {
	Num         int          `json:"num"`
	TargetInfos []TargetInfo `json:"targetInfo"`
	Time        string       `json:"time,omitempty"`
}

func rtmppipe(serverip string, imei string) string {
	if serverip == "" {
		serverip = "127.0.0.1:1935"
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
		"! nvv4l2h264enc bitrate=1500000",
		// "! nvv4l2h264enc bitrate=4000000",
		// "! nvv4l2h264enc",
		// "! video/x-h264,stream-format=(string)byte-stream,alignment=(string)au",
		"! h264parse",
		// "! queue",
		"! flvmux streamable=true",
		fmt.Sprintf("! rtmpsink sync=false location=rtmp://%s/live/%s", serverip, imei),
	}
	return strings.Join(capParams, " ")
}

func work(id int, name string, ch chan gai.GResult) {
	fmt.Println("name ai:", name)

	g, err := gai.NewGai(name)
	if err != nil {
		fmt.Println("open err")
		return
	}
	var p profile.Cangku
	p.Draw = 0
	p.Id = id
	// g.SetFps(2)
	g.SetParas(p)
	g.SetSunfa("cangku")
	// g0.SetSunfa("yongdu")
	// g.PushSet(true, rtmppipe("", "test"), "", 0, 0, 0)
	g.SetOutChan(ch, false)
	g.Start()
	time.Sleep(20 * time.Second)
}

func main() {

	fmt.Println("cangku work:")
	// if len(os.Args) < 2 {
	// 	fmt.Println("please input file name like : /home/xmrbi/testfile")
	// 	return
	// }
	// filePath := os.Args[1]
	// osPath := "/home/xmrbi/project/KC/snpack/lib/biaoshipai/"
	// if len(os.Args) >= 3 {
	// 	osPath = os.Args[2]
	// }
	ch := make(chan gai.GResult, 10)

	go func() {
		var fps int
		var t time.Time
		for {
			v := <-ch
			if fps == 0 {
				t = time.Now()
			}
			fps++
			second := int(time.Since(t).Seconds())
			if second != 0 {
				fmt.Printf("camera : fps %d ,expend\n", fps/second)
			}
			datalen := len(v.Data)
			if datalen > 0 {
				fmt.Printf("v.Data : %s\n", v.Data[:])
				// var u TargetRec
				// json.Unmarshal(v.Data[:datalen-1], &u)
				// u.Time = time.Now().Format("2006-01-02 15:04:05")
				// // fmt.Printf("value.Data : %+v\n", string(value.Data))
				// if u.Num != 0 {
				// 	fmt.Printf("u : %+v\n", u)
				// }
			}
			v.Img.Close()
		}
	}()
	// files, err := os.ReadDir(filePath)
	// if err == nil {
	// 	biaoshipai.Init(osPath)
	// 	gai.AddFuncHandler("biaoshipai", biaoshipai.Handle_Callback)
	// 	for _, file := range files {
	// 		if !file.IsDir() {
	// 			work(filePath+file.Name(), ch)
	// 		}
	// 	}
	// }
	cangku.Init("/data/yldetection/etc/bank/yolov8n-pose_fp16_1b.bmodel", "", "")
	gai.AddFuncHandler("cangku", cangku.Handle_Callback)
	//go work(0, "/dev/video0", ch)
	//go work(1, "rtspsrc location=rtsp://192.168.1.11:48554/live/stream latency=20 ! rtph264depay ! queue ! h264parse ! nvv4l2decoder ! nvvidconv ! video/x-raw, format=(string)BGRx ! videoconvert ! video/x-raw, format=(string)BGR ! appsink", ch)
	go work(1, "rtsp://admin:admin123@192.168.173.240:580/cam/realmonitor?channel=4&subtype=0", ch)
	go work(2, "rtsp://admin:admin123@192.168.173.240:580/cam/realmonitor?channel=6&subtype=0", ch)
	go work(3, "rtsp://admin:admin123@192.168.173.240:580/cam/realmonitor?channel=1&subtype=0", ch)
	go work(4, "rtsp://admin:admin123@192.168.173.240:580/cam/realmonitor?channel=5&subtype=0", ch)
	go work(5, "rtsp://admin:admin123@192.168.173.240:580/cam/realmonitor?channel=4&subtype=0", ch)
	go work(6, "rtsp://admin:admin123@192.168.173.240:580/cam/realmonitor?channel=6&subtype=0", ch)
	go work(7, "rtsp://admin:admin123@192.168.173.240:580/cam/realmonitor?channel=1&subtype=0", ch)
	go work(8, "rtsp://admin:admin123@192.168.173.240:580/cam/realmonitor?channel=5&subtype=0", ch)
	go work(9, "rtsp://admin:admin123@192.168.173.240:580/cam/realmonitor?channel=4&subtype=0", ch)
	go work(10, "rtsp://admin:admin123@192.168.173.240:580/cam/realmonitor?channel=6&subtype=0", ch)
	go work(11, "rtsp://admin:admin123@192.168.173.240:580/cam/realmonitor?channel=1&subtype=0", ch)
	go work(12, "rtsp://admin:admin123@192.168.173.240:580/cam/realmonitor?channel=5&subtype=0", ch)
	select {}
	fmt.Println("cangku successful")
}
