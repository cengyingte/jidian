package videoedgsdk

import (
	"snpack/gdo/gimage"
	"snpack/gdo/gstate"
	"strconv"
	"strings"
	"sync"
	"time"
)

type VideoDevice struct {
	p          string
	close_flag bool
	other      map[gstate.Video_Type]interface{}
	mux        sync.RWMutex
	rec_num    int //当前接收的帧统计
	// index      int //防止里面的线程不知道自己退出了
	c chan gimage.Gimage

	cameraType    int
	streamQuality int
	cameraSource  int
}

var onec sync.Once

var handler VideoDevice

// 新建
func NewVideo(p string, ch chan gimage.Gimage) *VideoDevice {
	if handler.p == "" {
		handler.p = p

		//默认 1,4,1
		handler.cameraType = 1
		handler.streamQuality = 4
		handler.cameraSource = 1
	}
	//解析p 用,作为区分
	arrys := strings.Split(p, ",")
	if len(arrys) > 0 {
		one, _ := strconv.Atoi(arrys[0])
		if one < 0 || one > 1 {
			// CAMERA_TYPE: 0-FPV. 1-Payload
			one = 1
		}
		handler.cameraType = one
	}
	if len(arrys) > 1 {
		two, _ := strconv.Atoi(arrys[1])
		if two < 1 || two > 5 {
			// QUALITY: 1-540p. 2-720p. 3-720pHigh. 4-1080p. 5-1080pHigh
			two = 4
		}
		handler.streamQuality = two
	}
	if len(arrys) > 2 {
		third, _ := strconv.Atoi(arrys[2])
		if third < 1 || third > 3 {
			// SOURCE: 1-wide 2-zoom 3-IR
			third = 1
		}
		handler.cameraSource = third
	}

	if handler.other == nil {
		handler.other = make(map[gstate.Video_Type]interface{})
	}

	if ch != nil {
		handler.c = ch
	} else {
		handler.c = make(chan gimage.Gimage, gimage.Gimage_Cache)
	}
	//默认自动重连
	handler.other[gstate.Video_AUTORECONNECT] = true

	//异步
	go onec.Do(Init)

	return &handler
}

func (video *VideoDevice) Start() {
	video.close_flag = false
	video.rec_num = 0

	for {
		if video.close_flag {
			break
		}
		time.Sleep(time.Second)
	}
}

// 释放
func (video *VideoDevice) Close() error {
	video.close_flag = true
	return nil
}

// 获取参数
func (video *VideoDevice) GetPara() string {
	return video.p
}

// 设置参数
func (video *VideoDevice) SetOther(hander gstate.Video_Type, p interface{}) {
	video.mux.Lock()
	defer video.mux.Unlock()
	video.other[hander] = p
}

// 获取参数
func (video *VideoDevice) GetOthers() map[gstate.Video_Type]interface{} {
	video.mux.RLock()
	defer video.mux.RUnlock()

	other := video.other
	return other
}

func (video *VideoDevice) GetOther(hander gstate.Video_Type) (interface{}, bool) {
	video.mux.RLock()
	defer video.mux.RUnlock()

	other, ok := video.other[hander]
	return other, ok
}

func (video *VideoDevice) GetAuto() bool {
	video.mux.RLock()
	defer video.mux.RUnlock()

	if status, ok := video.GetOther(gstate.Video_AUTORECONNECT); ok {
		if status == nil {
			return false
		}
		if status_value, ok2 := status.(bool); ok2 {
			return status_value
		}
		return false
	}
	return false
}

func (video *VideoDevice) GetChan() chan gimage.Gimage {
	return video.c
}
