package videoorin

/*
#cgo !windows pkg-config: opencv4
#cgo windows pkg-config: opencv4 libavformat libswscale libavfilter libavdevice libavcodec libswresample libavutil
#cgo windows  CPPFLAGS:   -I /opt/sophon/libsophon-0.4.9/include
#cgo !windows CPPFLAGS: -I./include/
#cgo !windows LDFLAGS: -L./lib/ -luser_orin_video
#cgo CXXFLAGS:   --std=c++14
#include <stdio.h>
#include <stdlib.h>
#include "user_orin_video.h"
*/
import "C"

import (
	"container/list"
	"fmt"
	"image"
	"image/color"
	"os"
	"snpack/gdo/gimage"
	"snpack/gdo/gstate"
	"sync"
	"time"
	"unsafe"
)

func NewImage(m unsafe.Pointer, w, h int, device int) *ImageDevice {
	img := ImageDevice{
		w:     w,
		h:     h,
		d:     device,
		value: make(gstate.Image_Value),
	}
	C.c_f1(&img.p, C.int(img.w*img.h*3), C.int(img.d))
	if m != nil {
		C.c_f3(m, img.p, C.int(img.w*img.h*3))
	}
	return &img
}

// 拷贝到GPU进行缓存
func (m *ImageDevice) copy(src unsafe.Pointer) {
	if src != nil {
		C.c_f3(src, m.p, C.int(m.w*m.h*3))
	}
}

// 图片的处理
type ImageDevice struct {
	p       unsafe.Pointer
	d, w, h int
	value   gstate.Image_Value
	// v       Image_Type
	saveFile string
	t        time.Time
	bigFlag  bool //大图
}

// 释放
func (img *ImageDevice) Close() error {
	// if img.p != nil {
	// 	C.c_releaseDeviceMemory(img.p)
	// }
	Find(img.GetDevice(), img.GetWidth(), img.GetHeight()).Put(img)
	return nil
}

func (img *ImageDevice) GetIndex() string {
	return fmt.Sprintf("%dx%dx%d", img.d, img.w, img.h)
}

func (img *ImageDevice) GetDevice() int {
	return img.d
}

func (img *ImageDevice) GetWidth() int {
	return img.w
}

func (img *ImageDevice) GetHeight() int {
	return img.h
}

func (img *ImageDevice) GetType() gstate.Image_Type {
	return gstate.IMAGE_ORIN
}

func (img *ImageDevice) GetValue() gstate.Image_Value {
	return img.value
}

func (img *ImageDevice) SetValue(value gstate.Image_Value) {
	img.value = value
}

func (img *ImageDevice) GetPtr() any {
	return img.p
	// return nil
}

func (img *ImageDevice) GetP() any {
	return img.p
	// return nil
}

func (img *ImageDevice) Clone() any {
	// img2 := ImageDevice{
	// 	w: img.w,
	// 	h: img.h,
	// 	d: img.d,
	// }
	// if img.p != nil {
	// 	C.c_f1(&img2.p, C.int(img.w*img.h*3), C.int(img.d))
	// 	C.c_f3(img.p, img2.p, C.int(img.w*img.h*3))
	// }
	imageTemp, _ := Find(int(img.d), int(img.w), int(img.h)).Get()
	img2 := imageTemp.(*ImageDevice)
	img2.t = img.t
	img2.copy((unsafe.Pointer)(img.p))

	return &img2
}

func (img *ImageDevice) Rectangle(r image.Rectangle, c color.RGBA, thickness int) {
	// gcv.Rectangle(img.p, r, c, thickness)
	if img.p != nil {
		C.c_cudaDrawRect(img.p, C.int(img.w), C.int(img.h), C.int(r.Min.X), C.int(r.Min.Y), C.int(r.Max.X), C.int(r.Max.Y),
			C.char(c.R), C.char(c.G), C.char(c.B), C.char(c.A))
	}
}

func (img *ImageDevice) PutText(text string, org image.Point, fontFace int, fontScale float64, c color.RGBA, thickness int, fontHeight int) {
	// gcv.PutText(img.p, text,
	// 	org,
	// 	gcv.HersheyFont(fontFace), fontScale, c, thickness)
}
func (img *ImageDevice) GetTime() time.Time {
	return img.t
}

func (img *ImageDevice) SaveImage(saveFile string) {
}

func (img *ImageDevice) GetJpge() ([]byte, error) {
	return []byte{}, nil
}
func (img *ImageDevice) ReloadPtr(p any) error {
	return nil
}

func (img *ImageDevice) IsBig(p any) bool {
	return img.bigFlag
}

// 视频流读取
type VideoSource struct {
	v         C.UserOrinVideoSource
	NumFrames int
	W         int
	H         int
}

func OpenVideo(v string) (vc *VideoSource, err error) {
	cURI := C.CString(os.Args[0] + " " + v)
	defer C.free(unsafe.Pointer(cURI))
	vc = &VideoSource{v: C.c_UserOrinVideoSource_New(cURI, 0)}
	return
}

func (vc *VideoSource) Close() {
	C.c_UserOrinVideoSource_Close(vc.v)
}

func (vc *VideoSource) Capture(m *VideoPoint) int {
	ret := int(C.c_UserOrinVideoSource_Capture(vc.v, &m.m))
	// -都是错误  0 是超时了 大于1都是正常
	if ret > 0 {
		if vc.W == 0 || vc.H == 0 {
			vc.W = int(C.c_UserOrinVideoSource_GetWidth(vc.v))
			vc.H = int(C.c_UserOrinVideoSource_GetHeight(vc.v))
		}
		vc.NumFrames++
	}
	return ret
}

func (video *VideoDevice) Start() {

	last_rec_num := 0
	for {
		//关闭了直接退出
		if video.close_flag {
			break
		}
		if last_rec_num == video.rec_num {
			//查询是否允许重连
			if video.GetAuto() || video.index == 0 {
				video.index++
				go video.task()
			} else {
				//不允许重连直接退出了
				break
			}
		}
		last_rec_num = video.rec_num
		time.Sleep(time.Second * 30)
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

type VideoPoint struct {
	m unsafe.Pointer
}

func (video *VideoDevice) task() error {
	// var v *gcv.VideoCapture
	// var err error
	index := video.index
	v, err := OpenVideo(video.p)
	if err != nil {
		return err
	}
	if v == nil {
		return fmt.Errorf("is not open")
	}
	defer v.Close()

	var empty_count int //空闲帧
	var m VideoPoint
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
		ret := v.Capture(&m)
		if ret < 0 {
			break loop
		}
		if m.m == nil {
			empty_count++
			if empty_count > 10 {
				break loop
			}
			continue
		}
		if ret == 0 {
			fmt.Printf("!!!!!!!!!!!!!!!!!!!!!!read err %d\n", empty_count)
			empty_count++
			if empty_count > 10 {
				break loop
			}
			continue
		}
		empty_count = 0
		//转换成后续需要的发送出去
		if !video.close_flag && index == video.index && video.c != nil && len(video.c) < gimage.Gimage_Cache {
			var send gimage.Gimage
			// send = NewImage(m.m, v.W, v.H, -1)
			imageTemp, _ := Find(0, int(v.W), int(v.H)).Get()
			img := imageTemp.(*ImageDevice)
			img.copy((unsafe.Pointer)(m.m))
			img.t = time.Now()
			send = img
			video.c <- send
		}
	}
	if index == video.index && video.GetAuto() {
		video.rec_num++
		//重连逻辑
		go video.task()
	}
	fmt.Printf("!!!!!!!!!!!!!!!auto do")

	return nil
}

type VideoOutput struct {
	v C.UserOrinVideoOutput
	// NumFrames int
	// W         int
	// H         int
}

func OpenWrite(v string) (vc *VideoOutput, err error) {
	cURI := C.CString(os.Args[0] + " " + v)
	defer C.free(unsafe.Pointer(cURI))
	vc = &VideoOutput{v: C.c_UserOrinVideoOutput_New(cURI, 0)}
	return
}

func (vc *VideoOutput) Close() {
	C.c_UserOrinVideoOutput_Close(vc.v)
}
func (vc *VideoOutput) Render(m gimage.Gimage) int {
	return int(C.c_UserOrinVideoOutput_Render(vc.v, m.GetPtr().(unsafe.Pointer), C.int(m.GetWidth()), C.int(m.GetHeight())))
}

func (vc *VideoOutput) IsStreaming() int {
	return int(C.c_UserOrinVideoOutput_IsStreaming(vc.v))
}

func (h *WirteHandler) task() {
	cache := list.New()
	var mux sync.Mutex
	go func() {
		var v *VideoOutput
		// var err error
		var last_creat time.Time = time.Now().Add(-time.Hour)
		var msg gimage.Gimage
		var last_msg gimage.Gimage
		var closeFlag bool
		interval := 1000/h.fps - 1
		var width, height int
		var NowFrames int
		for {
			msg = nil
			closeFlag = false
			mux.Lock()
			e := cache.Front()
			if e != nil {
				value := cache.Remove(e)
				if temp, ok := value.(gimage.Gimage); ok {
					msg = temp
				} else if temp, ok := value.(bool); ok {
					closeFlag = temp
				}
			}
			//清空数据,防止溢出
			if cache.Len() > 30 {
				value := cache.Remove(cache.Front())
				if temp, ok := value.(gimage.Gimage); ok {
					temp.Close()
				} else if temp, ok := value.(bool); ok {
					closeFlag = temp
				}
			}
			mux.Unlock()
			if closeFlag {
				v.Close()
				if last_msg != nil {
					last_msg.Close()
					last_msg = nil
				}
				if msg != nil {
					msg.Close()
					msg = nil
				}
				break
			}
			// if msg == nil {
			// 	continue
			// }

			if (v == nil) && last_creat.Add(time.Second*10).Before(time.Now()) && msg != nil {
				width = msg.GetWidth()
				height = msg.GetHeight()
				// v, err = gcv.VideoWriterFile(h.det, h.codec, h.fps, width, height, true)
				// if err != nil {
				// 	v = nil
				// 	fmt.Printf("open err %v\n", err)
				// }
				v, _ = OpenWrite(h.det)
				if v.v == nil {
					fmt.Printf("open err\n")
				}
				fmt.Printf("width %d, height:%d\n", width, height)
				last_creat = time.Now()
			}
			if v != nil && !h.suspend {
				// if v != nil {
				if (msg != nil && msg.GetType() == gstate.IMAGE_ORIN) || (last_msg != nil && last_msg.GetType() == gstate.IMAGE_ORIN) {
					if msg != nil {
						NowFrames++
						if width != msg.GetWidth() || height != msg.GetHeight() {
							v.Close()
							v = nil
						} else {
							if NowFrames > 15 {
								if v.Render(msg) <= 0 {
									v.Close()
									v = nil
									NowFrames = 0
									fmt.Printf("!!!!!!!!!!!!!!!!! msg exit streaming")
								}
							}
						}
						// gcv.IMWrite(fmt.Sprintf("%d.jpg", h.rec_num), *p)
					}
				}
				if NowFrames > 15 && v.IsStreaming() <= 0 {
					v.Close()
					v = nil
					NowFrames = 0
					fmt.Printf("!!!!!!!!!!!!!!!!! exit streaming")
				}
			}
			if msg != nil {
				if last_msg != nil {
					last_msg.Close()
					last_msg = nil
				}
				last_msg = msg
			}

			time.Sleep(time.Millisecond * time.Duration(interval))
		}
	}()

	for {
		if h.src == nil {
			break
		}
		img, ok := <-h.src
		if ok {
			h.rec_num++
			if !h.suspend {
				//没有被挂起
				mux.Lock()
				if h.dst == nil {
					cache.PushBack(img)
				} else {
					cache.PushBack(img.Clone())
				}
				mux.Unlock()
			}
			// h.send(img)
			if h.dst != nil {
				h.dst <- img
			}
		} else {
			//通知关闭
			mux.Lock()
			cache.PushBack(bool(true))
			mux.Unlock()
			break
		}
	}
}
