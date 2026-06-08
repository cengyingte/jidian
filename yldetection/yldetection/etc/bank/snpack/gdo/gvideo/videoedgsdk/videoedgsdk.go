package videoedgsdk

/*
#cgo !windows pkg-config: opencv4
#cgo windows pkg-config: opencv4 libavformat libswscale libavfilter libavdevice libavcodec libswresample libavutil
#cgo windows  CPPFLAGS:   -I /opt/sophon/libsophon-0.4.9/include
#cgo !windows CPPFLAGS: -I./include/
#cgo !windows LDFLAGS: -L./lib/ -ldj_video
#cgo CXXFLAGS:   --std=c++14
#include <stdio.h>
#include <stdlib.h>
#include "dj_video_call.h"
#include "dj_video.h"
void callbackVideoedgsdkInfo_cgo(int callbackType, void *img, char *data, int datalen);
*/
import "C"

import (
	"encoding/xml"
	"snpack/gcv"
	"snpack/gdo/gall"
	"snpack/gdo/gimage"
	"snpack/gdo/gimage/imagenormal"
	"snpack/gdo/gstate"
	"time"
	"unsafe"

	"gitee.com/wulalade/hwpack/loglog"
)

var lasttime time.Time

//export callbackVideoedgsdkInfo
func callbackVideoedgsdkInfo(
	callbackType C.int,
	img *C.void,
	data *C.char,
	datalen C.int,
) {
	if callbackType == 0 {
		if img != nil && !handler.close_flag && handler.c != nil && len(handler.c) < gimage.Gimage_Cache {
			handler.rec_num++
			img_go := gcv.MatPtrClone(unsafe.Pointer(img))

			//过滤非法图片
			if img_go.Empty() {
				img_go.Close()
				return
			}
			if img_go.Cols() < 250 || img_go.Rows() < 250 {
				img_go.Close()
				return
			}

			var send gimage.Gimage
			send = imagenormal.NewImageFromGcv(&img_go, -1)
			// nowtime := send.GetTime()
			handler.c <- send
			// if lasttime.Add(time.Minute).Before(nowtime) {
			// 	jpgecall()
			// } else {
			// 	lasttime = nowtime
			// }
		}
	} else if callbackType == 1 {
		//图片
		fileMessage_go := C.GoBytes(unsafe.Pointer(data), datalen)
		go func() {
			var u gstate.DJ_MediaCallBackType
			err := gall.DecodeCmd(fileMessage_go, &u)
			loglog.Handler.Info("fileMessage_go : %+v", u)
			if err == nil {
				if u.FilePath != "" {
					c_filepath := C.CString(u.FilePath)
					defer C.free(unsafe.Pointer(c_filepath))
					var data []byte = make([]byte, u.FileSize)
					datalen := u.FileSize
					getres := C.c_set_dj_file_get(0, c_filepath, (*C.char)(unsafe.Pointer(&data[0])), (*C.int)(unsafe.Pointer(&datalen)))
					if getres != 0 {
						loglog.Handler.Info("fileMessage_go c_set_dj_file_get : %d", getres)
						return
					}
					// gcv.NewMatFromBytes(u.ImageHeight, u.ImageWidth,gcv.MatTypeCV8U)
					img_go, err := gcv.IMDecode(data, gcv.IMReadUnchanged)
					if err != nil {
						return
					}
					if img_go.Empty() {
						img_go.Close()
						loglog.Handler.Info("fileMessage_go img_go.Empty()")
						return
					}
					// //test
					// gcv.IMWrite(u.FileName, img_go)
					// //test

					readbyte := gstate.GetBetweenStr(string(data), `<x:xmpmeta xmlns:x="adobe:ns:meta/">`, `</x:xmpmeta>`)
					var rec_xml string
					// 解析XML数据
					var rdf gstate.DJ_RDF
					err = xml.Unmarshal([]byte(readbyte), &rdf)
					if err == nil {
						rec_xml = string(gall.EncodePack(rdf.Description))
					}
					var send gimage.Gimage
					// send = imagenormal.NewImageFromGcvWithdataBig(&img_go, -1, "dj", string(fileMessage_go), true, u.CreateTime, data)
					send = imagenormal.NewImageFromGcvWithdataBig(&img_go, -1, "dj", rec_xml, true, u.CreateTime, data)
					handler.c <- send

				}
			}
		}()
	} else if callbackType == 2 {
		//视频
		fileMessagemp4_go := C.GoBytes(unsafe.Pointer(data), datalen)
		loglog.Handler.Info("fileMessagemp4_go : %s", string(fileMessagemp4_go))
	}

}

func jpgecall() {
	C.c_set_dj_file_callback(0, (C.DJVIDEOEdgSDKCallBackDataInfo)(unsafe.Pointer(C.callbackVideoedgsdkInfo_cgo)), 0)
	lasttime = time.Now()
}

func Init() {
	// C.c_init_dj_video(1, 3, 1, (C.DJVIDEOEdgSDKCallBackDataInfo)(unsafe.Pointer(C.callbackVideoedgsdkInfo_cgo)))
	lasttime = time.Now()
	ok := -1
	for {
		if ok == 0 {
			break
		}
		time.Sleep(time.Second * 5)
		ret := C.c_init_dj_video(0, C.int(handler.cameraType), C.int(handler.streamQuality), C.int(handler.cameraSource), (C.DJVIDEOEdgSDKCallBackDataInfo)(unsafe.Pointer(C.callbackVideoedgsdkInfo_cgo)))
		jpgecall()
		ok = int(ret)
	}
}
