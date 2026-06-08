package main

import (
	"encoding/json"
	"fmt"
	"os"
	"snpack/gai"
	"snpack/profile"
	"snpack/sun/biaoshipai"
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
		"! nvv4l2h264enc bitrate=12500000",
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

func work(name string, ch chan gai.GResult) {
	fmt.Println("name ai:", name)

	g, err := gai.NewGai(name)
	if err != nil {
		fmt.Println("open err")
		return
	}
	var p profile.Biaoshipai
	p.Draw = 1
	p.Id = 0
	g.SetParas(p)
	g.SetSunfa("biaoshipai")
	// g0.SetSunfa("yongdu")
	g.PushSet(true, rtmppipe("", "test"), "", 0, 0, 0)
	g.SetOutChan(ch, false)
	g.Start()
	time.Sleep(20 * time.Second)
}

func main() {
	fmt.Println("biaoshipai work:")
	if len(os.Args) < 2 {
		fmt.Println("please input file name like : /home/xmrbi/testfile")
		return
	}
	filePath := os.Args[1]
	osPath := "/home/xmrbi/project/KC/snpack/lib/biaoshipai/"
	if len(os.Args) >= 3 {
		osPath = os.Args[2]
	}
	ch := make(chan gai.GResult, 10)

	go func() {
		for {
			v := <-ch
			datalen := len(v.Data)
			if datalen > 0 {
				var u TargetRec
				json.Unmarshal(v.Data[:datalen-1], &u)
				u.Time = time.Now().Format("2006-01-02 15:04:05")
				// fmt.Printf("value.Data : %+v\n", string(value.Data))
				if u.Num != 0 {
					fmt.Printf("u : %+v\n", u)
				}
			}
			v.Img.Close()
		}
	}()
	files, err := os.ReadDir(filePath)
	if err == nil {
		biaoshipai.Init(osPath)
		gai.AddFuncHandler("biaoshipai", biaoshipai.Handle_Callback)
		for _, file := range files {
			if !file.IsDir() {
				work(filePath+file.Name(), ch)
			}
		}
	}
	fmt.Println("biaoshipai successful")
}
