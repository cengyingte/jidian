//go:build !rk3588s && !t4amd64 && !a100amd64

package gmubiaojiance

/*
#cgo !windows pkg-config: cuda-11.4 opencv4
//#cgo !windows pkg-config: cuda-12.4 opencv4
#cgo windows pkg-config: opencv4 libavformat libswscale libavfilter libavdevice libavcodec libswresample libavutil
#cgo windows  CPPFLAGS:   -I /opt/sophon/libsophon-0.4.9/include
#cgo !windows CPPFLAGS: -I../include/
#cgo !windows LDFLAGS: -L../lib/ -lpro
#cgo CXXFLAGS:   --std=c++14
#include <stdio.h>
#include <stdlib.h>
#include "gmubiaojiance.h"
*/
import "C"

import (
	"fmt"
	"os"
	"snpack/gdo/gall"
	"snpack/gdo/gimage"
	"snpack/gdo/gstate"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"
)

type control struct {
	l           *C.gmubiaojiance_s
	index       int    //在主系数里面的位置
	use         int    //被多少个引用
	use_tracker int    //是否追踪
	det         string //模型的路径,以这个来区分是哪个模型
	m           sync.Mutex
	gpuId       int //记录是在哪个gpu上面初始化
}

// var err_re = errors.New("not found")

type Handler struct {
	// l        *C.gmubiaojiance_s
	c        *control
	id       string
	src      chan gimage.Gimage
	dst      chan gimage.Gimage
	interval int
	cameraId int
	skip     bool //跳过
	only_big int  //只识别大图
}

func NewHandler(id, det string, cameraId int, interval int, src chan gimage.Gimage, dst chan gimage.Gimage, use_tracker int, only_big int) *Handler {
	handler := Handler{
		id:       id,
		interval: interval,
		cameraId: cameraId,
		only_big: only_big,
	}
	//初始化
	// c_det := C.CString(det)
	// defer C.free(unsafe.Pointer(c_det))
	// handler.l = C.c_gmubiaojiance_New(c_det, C.int(use_tracker))
	handler.c = find_control(det, use_tracker)
	handler.src = src
	if dst != nil {
		handler.dst = dst
	} else {
		handler.dst = make(chan gimage.Gimage, gimage.Gimage_Cache)
	}

	go handler.task()
	return &handler
}

func (h *Handler) Close() {
	// if h.l != nil {
	// 	C.c_gmubiaojiance_Close(h.l)
	// 	h.l = nil
	// }
	if h.c != nil {
		h.c.close()
		h.c = nil
	} else {
		// fmt.Printf("h.c is nil\n")
	}
}

func (h *Handler) GetChan() chan gimage.Gimage {
	return h.dst
}

func (h *Handler) GetBig() int {
	return h.only_big
}

func (h *Handler) StartSkip() {
	h.skip = true
}

func (h *Handler) StopSkip() {
	h.skip = false
}

func (h *Handler) send(img gimage.Gimage) {
	if h.dst != nil {
		h.dst <- img
	} else {
		img.Close()
	}
}
func (h *Handler) task() {
	data := make([]byte, 1024*16)
	datalen := 0
	add := 0
	for {
		if h.src == nil {
			break
		}
		img, ok := <-h.src
		if ok {
			if h.skip {
				h.send(img)
				continue
			}
			if h.only_big == 0 && img.IsBig() {
				//未开启了仅大图识别,但是是大图,直接跳过
				h.send(img)
				continue
			}
			if h.only_big == 1 && !img.IsBig() {
				//开启了仅大图识别,但是不是大图,直接跳过
				h.send(img)
				continue
			}
			//单独做一些操作,比如跳帧之类的操作
			if (h.only_big == 1 || h.interval == 0 || (h.interval != 0 && add%h.interval == 0)) && h.c != nil {
				// ret := C.c_gmubiaojiance_Detect(h.l, img.GetPtr().(unsafe.Pointer), (C.int)(img.GetDevice()), (C.int)(img.GetDevice()), (C.int)(img.GetWidth()), (C.int)(img.GetHeight()), (*C.char)(unsafe.Pointer(&data[0])), (*C.int)(unsafe.Pointer(&datalen)), (C.int)(len(data)))
				h.c.m.Lock()
				// ret := C.c_gmubiaojiance_Detect(h.c.l, img.GetPtr().(unsafe.Pointer), (C.int)(img.GetDevice()), (C.int)(img.GetDevice()), (C.int)(img.GetWidth()), (C.int)(img.GetHeight()), (*C.char)(unsafe.Pointer(&data[0])), (*C.int)(unsafe.Pointer(&datalen)), (C.int)(len(data)))
				// ret := C.c_gmubiaojiance_Detect(h.c.l, img.GetPtr().(unsafe.Pointer), (C.int)(h.cameraId), (C.int)(img.GetDevice()), (C.int)(img.GetWidth()), (C.int)(img.GetHeight()), (*C.char)(unsafe.Pointer(&data[0])), (*C.int)(unsafe.Pointer(&datalen)), (C.int)(len(data)))
				ret := -1
				ptr := img.GetPtr()
				if ptr != nil {
					ret = int(C.c_gmubiaojiance_Detect(h.c.l, img.GetPtr().(unsafe.Pointer), (C.int)(h.cameraId), (C.int)(img.GetDevice()), (C.int)(img.GetWidth()), (C.int)(img.GetHeight()), (*C.char)(unsafe.Pointer(&data[0])), (*C.int)(unsafe.Pointer(&datalen)), (C.int)(len(data)), (C.int)(h.only_big)))
				}
				h.c.m.Unlock()
				if ret == 0 {
					img_value := img.GetValue()
					img_value[h.id] = gstate.Image_Objetc{
						T: time.Now(),
						// Object: data[:datalen],
						Object: string(data[:datalen]),
					}
					img.SetValue(img_value)
				}
				h.send(img)
			} else {
				h.send(img)
			}
			add++
			if h.only_big == 1 {
				add--
			}
		} else {
			break
		}
	}
	//通知后面的线程关闭
	if h.dst != nil {
		close(h.dst)
	}
	h.Close()
}

// func (h *Handler) Detection(img gimage.Gimage) []byte {
// 	data := make([]byte, 1024*16)
// 	datalen := 0
// 	if img == nil {
// 		return data[:0]
// 	}
// 	if h.l == nil {
// 		return data[:0]
// 	}
// 	C.c_gcangku_Detect(h.l, img.GetPtr().(unsafe.Pointer), (C.int)(img.GetDevice()), -1, (C.int)(img.GetWidth()), (C.int)(img.GetHeight()), (*C.char)(unsafe.Pointer(&data[0])), (*C.int)(unsafe.Pointer(&datalen)), (C.int)(len(data)))
// 	//C.c_gcangku_Detect(h.l, img.GetPtr().(unsafe.Pointer), (C.int)(img.GetDevice()), (C.int)(img.GetDevice()), (C.int)(img.GetWidth()), (C.int)(img.GetHeight()), (*C.char)(unsafe.Pointer(&data[0])), (*C.int)(unsafe.Pointer(&datalen)), (C.int)(len(data)))
// 	if datalen != 0 {
// 		return data[:datalen]
// 	}
// 	return data[:0]
// }

// 启动的时候查找合适的算法
func find_control(det string, use_tracker int) *control {

	if _, err := os.Stat(det); os.IsNotExist(err) {
		return nil
	}
	var find_control *control
	index := -1
	index_use := 9999999 //确保找到一次能覆盖
	count := 0
	controls.m.Lock()
	if controls.c == nil {
		controls.c = make(map[int]*control)
	}
	for k, v := range controls.c {
		if v.det == det && v.use_tracker == use_tracker {
			count++
			if index_use > v.use {
				index = k
				index_use = v.use
			}
		}
	}
	// controls.m.Unlock()
	// if count < max_control {
	if count < (max_control * max_gpu) {
		//先把索引累加
		controls.index++
		//当没有找到对应的算法,加载算法,或者还在新建的允许范围,新建一个算法
		// fmt.Printf("创建新[%d]的算法:%s,use_tracker:%d\n", controls.index, det, use_tracker)
		// c_det := C.CString(det)
		// defer C.free(unsafe.Pointer(c_det))

		//归属于哪个gpu
		gpuId := (controls.index - 1) % max_gpu

		var detectionInfo gall.DetectionInfo
		detectionInfo.TrackFrateRate = "0"
		detectionInfo.TaskId = "0"
		detectionInfo.ModelRepositoryOrPath = det
		// if use_tracker == 1 {
		detectionInfo.UseTracker = strconv.Itoa(use_tracker)
		// }
		if strings.Contains(strings.ToUpper(det), ".INT8.") {
			detectionInfo.IsInt8 = true
		}
		if strings.Contains(strings.ToUpper(det), "CLPR") {
			detectionInfo.TaskId = "1"
		} else if strings.Contains(strings.ToUpper(det), "METRO_ATTR") {
			detectionInfo.TaskId = "52"
			detectionInfo.UseFaceFeature = true
		} else if strings.Contains(strings.ToUpper(det), "METRO_ONLY_ATTR") {
			detectionInfo.TaskId = "52"
			detectionInfo.UseFaceFeature = false
		} else if strings.Contains(strings.ToUpper(det), "ATTR") {
			detectionInfo.TaskId = "3"
			if use_tracker == 1 {
				//如果开启追踪,大概率地保的人员结构化,设置1秒3帧
				detectionInfo.TrackFrateRate = "3"
			}
		}
		detectionInfo.DeviceId = strconv.Itoa(gpuId)
		fmt.Printf("!!!!!!!!!!!!!!!!  : %s\n", string(gall.EncodePack(detectionInfo)))

		c_det := C.CString(string(gall.EncodePack(detectionInfo)))
		defer C.free(unsafe.Pointer(c_det))

		//新建结构体
		var new_control control
		// new_control.l = C.c_gmubiaojiance_New(c_det, C.int(use_tracker))
		new_control.l = C.c_gmubiaojiance_New(c_det, 0)
		new_control.det = det
		new_control.use_tracker = use_tracker
		new_control.use++
		new_control.index = controls.index
		new_control.gpuId = gpuId

		controls.c[new_control.index] = &new_control

		find_control = &new_control
	} else {
		// fmt.Printf("找到旧[%d]的算法:%s,use_tracker:%d\n", index, det, use_tracker)
		//找到旧的算法数据
		old_control := controls.c[index]
		old_control.use++
		controls.c[index] = old_control

		find_control = old_control
	}
	controls.m.Unlock()

	return find_control
}

func (c *control) close() {
	controls.m.Lock()
	index := c.index
	old_control := controls.c[index]
	old_control.use--

	// fmt.Printf("[%d]减少:%s,use_tracker:%d\n", index, old_control.det, old_control.use)

	if old_control.use == 0 {
		//确认消除句柄
		if c.l != nil {
			C.c_gmubiaojiance_Close(c.l)
			c.l = nil
		}
		delete(controls.c, index)
	} else {
		//赋值进去系统
		controls.c[index] = old_control
	}
	controls.m.Unlock()
}

// 单独识别的接口
func OneHandler(id, det string, cameraId int, use_tracker int, only_big int) *Handler {
	handler := Handler{
		id: id,
		//interval: interval,
		cameraId: cameraId,
		only_big: only_big,
	}
	//初始化
	// c_det := C.CString(det)
	// defer C.free(unsafe.Pointer(c_det))
	// handler.l = C.c_gmubiaojiance_New(c_det, C.int(use_tracker))
	handler.c = find_control(det, use_tracker)

	return &handler
}

func (h *Handler) Detection(img gimage.Gimage) string {
	data := make([]byte, 1024*16)
	datalen := 0

	h.c.m.Lock()
	ret := -1
	ptr := img.GetPtr()
	if ptr != nil {
		ret = int(C.c_gmubiaojiance_Detect(h.c.l, img.GetPtr().(unsafe.Pointer), (C.int)(h.cameraId), (C.int)(img.GetDevice()), (C.int)(img.GetWidth()), (C.int)(img.GetHeight()), (*C.char)(unsafe.Pointer(&data[0])), (*C.int)(unsafe.Pointer(&datalen)), (C.int)(len(data)), (C.int)(h.only_big)))
	}
	h.c.m.Unlock()

	if ret == 0 {
		return string(data[:datalen])
	}
	return ""
}

func (h *Handler) DetectionWithBig(img gimage.Gimage, big bool) string {
	data := make([]byte, 1024*16)
	datalen := 0

	h.c.m.Lock()
	ret := -1
	ptr := img.GetPtr()
	if ptr != nil {
		only_big := 0
		if big {
			only_big = 1
		}
		ret = int(C.c_gmubiaojiance_Detect(h.c.l, img.GetPtr().(unsafe.Pointer), (C.int)(h.cameraId), (C.int)(img.GetDevice()), (C.int)(img.GetWidth()), (C.int)(img.GetHeight()), (*C.char)(unsafe.Pointer(&data[0])), (*C.int)(unsafe.Pointer(&datalen)), (C.int)(len(data)), (C.int)(only_big)))
	}
	h.c.m.Unlock()

	if ret == 0 {
		return string(data[:datalen])
	}
	return ""
}
