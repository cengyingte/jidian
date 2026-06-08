package videossrpjcapi

import (
	"fmt"
	"snpack/gcv"
	"snpack/gdo/gimage"
	"snpack/gdo/gimage/imagenormal"
	"time"

	"gitee.com/wulalade/hwpack/loglog"
)

func (v *VideoDevice) Start() {
	lastRecNum := 0
	for {
		if v.closeFlag {
			break
		}

		if lastRecNum == v.recNum {
			if v.GetAuto() || v.index == 0 {
				go v.task()
				v.index++
			} else {
				break
			}
		}
		lastRecNum = v.recNum
		time.Sleep(30 * time.Second)
	}

	// 清理channel
	for {
		if len(v.c) == 0 {
			close(v.c)
			break
		} else {
			img, ok := <-v.c
			if ok {
				img.Close()
			}
		}
	}
}

func (v *VideoDevice) task() error {
	index := v.index
	client := NewSSRPCJClient(v.apiAddr, v.appKey, v.secret)
	err := client.RefreshToken()
	if err != nil {
		loglog.Handler.Info("get token failed: %v", err)
		return fmt.Errorf("get token failed: %v", err)
	}
	// 1. 通过ssrpjcAPI获取RTSP地址
	rtspUrl, err := client.GetPreviewURL(v.cameraId, v.streamType, v.protocol)
	if err != nil {
		loglog.Handler.Info("get RTSP URL failed: %v", err)
		return fmt.Errorf("get RTSP URL failed: %v", err)
	}
	v.p = rtspUrl // 保存实际URL
	loglog.Handler.Info("get RTSP URL success: %v", rtspUrl)

	// 2. 打开视频流
	cap, err := gcv.OpenVideoCapture(rtspUrl)
	if err != nil {
		return err
	}
	defer cap.Close()

	if !cap.IsOpened() {
		return fmt.Errorf("stream not opened")
	}

	var emptyCount int
	for {
		if v.closeFlag || index != v.index {
			break
		}

		v.recNum++
		img := gcv.NewMat()
		if ok := cap.Read(&img); !ok || img.Empty() {
			img.Close()
			emptyCount++
			if emptyCount > 3 {
				break
			}
			continue
		}
		emptyCount = 0

		// 发送图像数据
		if !v.closeFlag && index == v.index && v.c != nil && len(v.c) < gimage.Gimage_Cache {
			v.c <- imagenormal.NewImageFromGcv(&img, -1)
		} else {
			img.Close()
		}
	}

	// 自动重连逻辑
	if index == v.index && v.GetAuto() {
		v.index++
		go v.task()
	}

	return nil
}
