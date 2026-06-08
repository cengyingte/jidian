package videohkoneapi

import (
	"sync"

	"snpack/gdo/gimage"
	"snpack/gdo/gstate"
	"snpack/gdo/gutil"

	"gitee.com/wulalade/hwpack/loglog"
)

type VideoDevice struct {
	cameraId  string // 原始参数（cameraIndexCode等）
	url       string // 实际RTSP流地址
	closeFlag bool
	other     map[gstate.Video_Type]interface{}
	mux       sync.RWMutex
	recNum    int // 当前接收的帧统计
	index     int // 防止里面的线程不知道自己退出了
	c         chan gimage.Gimage

	// OpenAPI相关参数
	apiAddr    string
	appKey     string
	secret     string
	streamType int
	transMode  int
}

func NewVideo(url string, ch chan gimage.Gimage) *VideoDevice {
	appKey, secret, addr, cameraID, streamType, err := gutil.ParseHikAndSsrpjcURL(url)
	if err != nil {
		loglog.Handler.Info("NewVideo err:%v", err)
	}
	stype := 0
	switch streamType {
	case "1":
		stype = 1
	case "2":
		stype = 2
	}
	video := &VideoDevice{
		cameraId:   cameraID,
		apiAddr:    addr,
		appKey:     appKey,
		secret:     secret,
		streamType: stype, // 默认主码流
		transMode:  1,     // 默认TCP传输
		other:      make(map[gstate.Video_Type]interface{}),
	}

	if ch != nil {
		video.c = ch
	} else {
		video.c = make(chan gimage.Gimage, gimage.Gimage_Cache)
	}

	// 默认自动重连
	video.other[gstate.Video_AUTORECONNECT] = true
	return video
}

func (v *VideoDevice) Close() error {
	v.closeFlag = true
	return nil
}

func (v *VideoDevice) GetPara() string {
	return v.cameraId
}

func (v *VideoDevice) SetOther(hander gstate.Video_Type, p interface{}) {
	v.mux.Lock()
	defer v.mux.Unlock()
	v.other[hander] = p
}

func (v *VideoDevice) GetOther(hander gstate.Video_Type) (interface{}, bool) {
	v.mux.RLock()
	defer v.mux.RUnlock()
	other, ok := v.other[hander]
	return other, ok
}

// 获取参数
func (video *VideoDevice) GetOthers() map[gstate.Video_Type]interface{} {
	video.mux.RLock()
	defer video.mux.RUnlock()

	other := video.other
	return other
}

func (v *VideoDevice) GetAuto() bool {
	if status, ok := v.GetOther(gstate.Video_AUTORECONNECT); ok {
		if status == nil {
			return false
		}
		if statusValue, ok := status.(bool); ok {
			return statusValue
		}
	}
	return false
}

func (v *VideoDevice) GetChan() chan gimage.Gimage {
	return v.c
}
