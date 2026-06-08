package main

import (
	"fmt"
	"snpack/gai"
	"snpack/gcv"
	"time"
)

func test(alarm int, img gcv.Mat, data []byte) {
	fmt.Println("test : ", alarm)
	fmt.Println("data : ", string(data))
	img.Close()
}

func main() {
	// fmt.Println("opencv work:")
	// mat := gcv.IMRead("./lib/test.jpg", gcv.IMReadUnchanged)
	// dst := gcv.NewMat()
	// gcv.Flip(mat, &dst, -1)
	// gcv.IMWrite("./lib/out.jpg", dst)
	// fmt.Println("opencv successful")

	// tests := []struct {
	// 	name      string      // name of the testcase
	// 	thickness int         // thickness of the polygon
	// 	point     image.Point // point to be checked
	// 	result    float64     // expected result; either distance or -1, 0, 1 based on measure parameter
	// 	measure   bool        // enable distance measurement, if true
	// }{
	// 	{
	// 		name:      "Inside the polygon - measure=false",
	// 		thickness: 1,
	// 		point:     image.Point{20, 30},
	// 		result:    1.0,
	// 		measure:   false,
	// 	}, {
	// 		name:      "Outside the polygon - measure=false",
	// 		thickness: 1,
	// 		point:     image.Point{5, 15},
	// 		result:    -1.0,
	// 		measure:   false,
	// 	}, {
	// 		name:      "On the polygon - measure=false",
	// 		thickness: 1,
	// 		point:     image.Point{10, 10},
	// 		result:    0.0,
	// 		measure:   false,
	// 	}, {
	// 		name:      "Inside the polygon - measure=true",
	// 		thickness: 1,
	// 		point:     image.Point{20, 30},
	// 		result:    10.0,
	// 		measure:   true,
	// 	}, {
	// 		name:      "Outside the polygon - measure=true",
	// 		thickness: 1,
	// 		point:     image.Point{5, 15},
	// 		result:    -5.0,
	// 		measure:   true,
	// 	}, {
	// 		name:      "On the polygon - measure=true",
	// 		thickness: 1,
	// 		point:     image.Point{10, 10},
	// 		result:    0.0,
	// 		measure:   true,
	// 	},
	// 	{
	// 		name:      "On the polygon - measure=true",
	// 		thickness: 1,
	// 		point:     image.Point{0, 0},
	// 		result:    0.0,
	// 		measure:   false,
	// 	},
	// }

	// pts := []image.Point{
	// 	image.Pt(10, 10),
	// 	image.Pt(10, 80),
	// 	image.Pt(80, 80),
	// 	image.Pt(80, 10),
	// }

	// ctr := gcv.NewPointVectorFromPoints(pts)
	// defer ctr.Close()

	// for _, tc := range tests {
	// 	if r := gcv.PointPolygonTest(ctr, tc.point, tc.measure); r != tc.result {
	// 		fmt.Printf("Wrong result, got = %v, want >= %v\n", r, tc.result)
	// 	}
	// }
	// h := cangku.NewHandler()
	// h.SetCall(test)
	// h.InitPath("./lib/cangku/yolov5s_pose.FP32.trtmodel", "", "")
	// videos := []string{"/home/xmrbi/repos/hard-decode-trt-pose/workspace/exp/34.mp4", "/home/xmrbi/repos/hard-decode-trt-pose/workspace/exp/35.mp4", "/home/xmrbi/repos/hard-decode-trt-pose/workspace/exp/36.mp4", "/home/xmrbi/repos/hard-decode-trt-pose/workspace/exp/37.mp4", "rtsp://admin:Xmrbi@3967968@192.168.41.57:554/Streaming/Channels/101?transportmode=unicast&profile=Profile_1"}
	// h.SetVideo(videos)
	c := make(chan gai.GResult, 10)
	//g, err := gai.NewGai("rtsp://admin:xmrbi123@192.168.175.232:554/Streaming/Channels/101")
	// g, err := gai.NewGai("rtspsrc location=rtsp://192.168.3.51/live/test latency=200 ! queue ! rtph265depay ! h265parse ! omxh265dec ! nvvidconv ! video/x-raw, format=(string)BGRx ! videoconvert ! appsink")
	// g, err := gai.NewGai("rtspsrc location=rtsp://192.168.3.51/live/test latency=200 ! queue ! rtph264depay ! h264parse ! omxh264dec ! nvvidconv ! video/x-raw, format=(string)BGRx ! videoconvert ! appsink")
	// g, err := gai.NewGai("rtspsrc location=rtsp://192.168.3.51/live/test latency=200 ! queue ! rtph264depay ! h264parse ! omxh264dec ! nvvidconv ! video/x-raw, format=(string)BGRx ! videoconvert ! video/x-raw, format=(string)BGR ! appsink")
	fmt.Println("NewGai : ")
	//g, err := gai.NewGai("rtspsrc location=rtsp://admin:xmrbi123@192.168.175.232:554/Streaming/Channels/101 latency=20 ! queue ! rtph264depay ! h264parse ! omxh264dec ! nvvidconv ! video/x-raw, format=(string)BGRx ! videoconvert ! video/x-raw, format=(string)BGR ! appsink")
	g, err := gai.NewGai("rtspsrc location=rtsp://admin:xmrbi123@192.168.175.232:554/Streaming/Channels/101 latency=20 ! rtph264depay ! queue ! h264parse ! nvv4l2decoder ! nvvidconv ! video/x-raw, format=(string)BGRx ! videoconvert ! video/x-raw, format=(string)BGR ! appsink")
	if err != nil {
		fmt.Println("err : ", err)
		return
	}
	fmt.Println("NewGai end")
	g.SetOutChan(c, false)
	go g.Start()

	var fps int
	var t time.Time

	fmt.Println("loop : ")
	for {
		v := <-c
		if fps == 0 {
			t = time.Now()
		}
		fps++
		second := int(time.Since(t).Seconds())
		if second != 0 {
			fmt.Printf("camera : fps %d ,expend\n", fps/second)
		}
		v.Img.Close()
	}
	//select {}
}
