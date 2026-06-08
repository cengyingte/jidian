package videousb

import (
	"fmt"
	"os"
	"snpack/gcv"
	"snpack/gdo/gimage"
	"snpack/gdo/gimage/imagenormal"
	"snpack/gdo/gstate"
	"time"

	"gitee.com/wulalade/hwpack/loglog"
)

func (video *VideoDevice) get_width() int {
	video.mux.RLock()
	defer video.mux.RUnlock()

	if status, ok := video.GetOther(gstate.Video_SOURCEWIDTH); ok {
		if status == nil {
			return 0
		}
		if status_value, ok2 := status.(int); ok2 {
			return status_value
		}
		return 0
	}
	return 0
}

func (video *VideoDevice) get_height() int {
	video.mux.RLock()
	defer video.mux.RUnlock()

	if status, ok := video.GetOther(gstate.Video_SOURCEHEIGHT); ok {
		if status == nil {
			return 0
		}
		if status_value, ok2 := status.(int); ok2 {
			return status_value
		}
		return 0
	}
	return 0
}

func (video *VideoDevice) get_fps() int {
	video.mux.RLock()
	defer video.mux.RUnlock()

	if status, ok := video.GetOther(gstate.Video_SOURCEFPS); ok {
		if status == nil {
			return 0
		}
		if status_value, ok2 := status.(int); ok2 {
			return status_value
		}
		return 0
	}
	return 0
}

func (video *VideoDevice) Start() {
	go video.task()

	last_rec_num := 0
	for {
		time.Sleep(time.Second * 60)
		//关闭了直接退出
		if video.close_flag {
			break
		}
		if last_rec_num == video.rec_num {
			//查询是否允许重连
			if video.GetAuto() {
				loglog.Handler.Info("超时无数据 %s,重连", video.ps[video.index%video.maxusb])
				video.auto(video.index)
			} else {
				//不允许重连直接退出了
				break
			}
		}
		last_rec_num = video.rec_num
	}

	//释放掉所以的内容,防止内存一直增长
	for {
		if len(video.c) == 0 {
			close(video.c)
			break
		} else {
			v, ok := <-video.c
			if ok {
				v.Close()
			}
		}
	}

}

func (video *VideoDevice) auto(index int) {
	if index == video.index && video.GetAuto() {
		video.index++
		//重连逻辑
		go video.task()
	}
}

func (video *VideoDevice) task() error {
	// var v *gcv.VideoCapture
	// var err error
	index := video.index
	if _, err := os.Stat(video.ps[index%video.maxusb]); os.IsNotExist(err) {
		loglog.Handler.Info("open IsNotExist %s,%v", video.ps[index%video.maxusb], err)
		time.Sleep(time.Second * 1)
		if index <= video.index {
			video.auto(index)
		}
		return fmt.Errorf("is not exit")
	}
	// v, err := gcv.OpenVideoCaptureWithAPI(video.p, gcv.VideoCaptureV4L)
	v, err := gcv.OpenVideoCaptureWithAPI(video.ps[index%video.maxusb], gcv.VideoCaptureV4L)
	// v, err := gcv.OpenVideoCaptureWithAPI(video.p, gcv.VideoCaptureGstreamer)
	if err != nil {
		loglog.Handler.Info("open err %s,%v", video.ps[index%video.maxusb], err)
		time.Sleep(time.Second * 1)
		if index <= video.index {
			video.auto(index)
		}
		return err
	}
	defer v.Close()
	if !v.IsOpened() {
		loglog.Handler.Info("open IsNotOpen %s,%v", video.ps[index%video.maxusb], err)
		time.Sleep(time.Second * 1)
		if index <= video.index {
			video.auto(index)
		}
		return fmt.Errorf("is not open")
	}

	mjpg := v.ToCodec("MJPG")
	if v.Get(gcv.VideoCaptureFOURCC) != mjpg {
		v.Set(gcv.VideoCaptureFOURCC, mjpg)
	}
	if get_fps := video.get_fps(); get_fps != 0 {
		if int(v.Get(gcv.VideoCaptureFPS)) != get_fps {
			v.Set(gcv.VideoCaptureFPS, float64(get_fps))
		}
	}
	if get_width := video.get_width(); get_width != 0 {
		v.Set(gcv.VideoCaptureFrameWidth, float64(get_width))
	}
	if get_height := video.get_height(); get_height != 0 {
		v.Set(gcv.VideoCaptureFrameHeight, float64(get_height))
	}
	loglog.Handler.Info("open run %s", video.ps[index%video.maxusb])
	var empty_count int //空闲帧
loop:
	for {
		//收到退出命令即退出
		if video.close_flag {
			break loop
		}
		if index != video.index {
			break
		}
		video.rec_num++
		img := gcv.NewMat()
		if ok := v.Read(&img); !ok {
			img.Close()
			empty_count++
			if empty_count > 10 {
				break loop
			}
			continue
		}
		if img.Empty() {
			img.Close()
			empty_count++
			if empty_count > 20 {
				break loop
			}
			continue
		}
		empty_count = 0

		//转换成后续需要的发送出去
		if !video.close_flag && index == video.index && video.c != nil && len(video.c) < gimage.Gimage_Cache {
			var send gimage.Gimage
			send = imagenormal.NewImageFromGcv(&img, -1)
			video.c <- send
			// video.c <- imagenormal.NewImageFromGcv(&img, 0)
		} else {
			img.Close()
		}
	}
	if index == video.index && video.GetAuto() {
		loglog.Handler.Info("timeout %s,%v", video.ps[index%video.maxusb], err)
		time.Sleep(time.Second * 1)
		if index <= video.index {
			video.auto(index)
		}
	}

	return nil
}
