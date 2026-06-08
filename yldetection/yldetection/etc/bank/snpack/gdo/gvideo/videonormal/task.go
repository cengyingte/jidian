package videonormal

import (
	"fmt"
	"snpack/gcv"
	"snpack/gdo/gimage"
	"snpack/gdo/gimage/imagenormal"
)

func (video *VideoDevice) task() error {
	// var v *gcv.VideoCapture
	// var err error
	index := video.index
	v, err := gcv.OpenVideoCapture(video.p)
	// v, err := gcv.OpenVideoCaptureWithAPI(video.p, gcv.VideoCaptureGstreamer)
	if err != nil {
		return err
	}
	defer v.Close()
	if !v.IsOpened() {
		return fmt.Errorf("is not open")
	}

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
			if empty_count > 3 {
				break loop
			}
			continue
		}
		if img.Empty() {
			img.Close()
			empty_count++
			if empty_count > 3 {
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
		video.index++
		//重连逻辑
		go video.task()
	}

	return nil
}
