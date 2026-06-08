package main

import (
	"encoding/json"
	"fmt"
	"os"
	"snpack/gai"
	"snpack/gcv"
	"snpack/profile"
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
	//rtmp://192.168.1.104/live
	rtmpString := fmt.Sprintf("rtmp://%s/live/%s", serverip, imei)

	return rtmpString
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
	// g.SetParas(p)
	// g.SetSunfa("biaoshipai")
	// g0.SetSunfa("yongdu")
	g.PushSet(false, rtmppipe("192.168.1.233:1935", "livestream"), "", 0, 0, 0)
	g.SetOutChan(ch, false)
	g.Start()
	// time.Sleep(20 * time.Second)
}

func main() {
	fmt.Println("opencv work:")
	if len(os.Args) < 2 {
		fmt.Println("please input file name like : /dev/video0")
		return
	}
	filePath := os.Args[1]

	ch := make(chan gai.GResult, 10)
	count := 0
	go func() {
		for {
			v := <-ch
			// fmt.Println("test!!!")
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

			if count%10 == 0 {
				gcv.IMWrite(fmt.Sprintf("./jpg/%d.jpg", count), v.Img)
				fmt.Println(fmt.Sprintf("./jpg/%d.jpg save", count))
			}
			count++
			// fmt.Println("test!!!")
			v.Img.Close()
		}
	}()
	work(filePath, ch)
	fmt.Println("opencv successful")
}
