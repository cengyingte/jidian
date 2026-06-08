package videousb

import (
	"snpack/gdo/gimage"
	"snpack/gdo/gstate"
	"strings"
	"sync"
)

type VideoDevice struct {
	p          string
	close_flag bool
	other      map[gstate.Video_Type]interface{}
	mux        sync.RWMutex
	rec_num    int //当前接收的帧统计
	index      int //防止里面的线程不知道自己退出了
	c          chan gimage.Gimage

	maxusb int
	ps     []string
}

// 新建
func NewVideo(p string, ch chan gimage.Gimage) *VideoDevice {
	video := VideoDevice{
		p: p,
		// close_flag: new(bool),
		other: make(map[gstate.Video_Type]interface{}),
		// mux:   new(sync.RWMutex),
		// rec_num:    new(int),
		// index:      new(int),
	}
	if strings.Contains(p, "||") {
		video.ps = strings.Split(p, "||")
		video.maxusb = len(video.ps)
	} else {
		video.ps = []string{p}
		video.maxusb = 1
	}
	// *video.close_flag = false
	// *video.rec_num = 0
	// *video.index = 0
	if ch != nil {
		video.c = ch
	} else {
		video.c = make(chan gimage.Gimage, gimage.Gimage_Cache)
	}
	//默认自动重连
	video.other[gstate.Video_AUTORECONNECT] = true
	return &video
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
