package zlmedia

/*
#include "mk_mediakit.h"
*/
import "C"

import (
	"fmt"
	"snpack/gcv"
	"snpack/gdo/gimage"
	"snpack/gdo/gimage/imagenormal"
	"time"
	"unsafe"
)

//export on_mk_media_publish_func
func on_mk_media_publish_func(
	url_info C.mk_media_info,
	invoker C.mk_publish_auth_invoker,
	sender C.mk_sock_info) {
	ip := make([]byte, 64)
	C.mk_sock_info_local_ip(sender, (*C.char)(unsafe.Pointer(&ip[0])))
	// fmt.Println("on_mk_media_publish_func : ", string(ip))
	//允许录制hls和mp4
	// C.mk_publish_auth_invoker_do(invoker, nil, 1, 1)
	if string(ip) != "127.0.0.1" {
		err_msg := C.CString("not allow publish")
		defer C.free(unsafe.Pointer(err_msg))
		C.mk_publish_auth_invoker_do(invoker, err_msg, 0, 0)
		// C.mk_publish_auth_invoker_do(invoker, nil, 0, 0)
	} else {
		//允许录制hls和mp4
		// C.mk_publish_auth_invoker_do(invoker, nil, 1, 1)
		C.mk_publish_auth_invoker_do(invoker, nil, 0, 0)
	}
	// C.mk_publish_auth_invoker_do(invoker, nil, 0, 0)
}

//export on_mk_record_mp4_func
func on_mk_record_mp4_func(mp4 C.mk_mp4_info) {
	// fmt.Printf("on_mk_record_mp4_func\n")
	start_time := time.Unix(int64(C.mk_mp4_info_get_start_time(mp4)), 0)
	mp4_len := float32(C.mk_mp4_info_get_time_len(mp4))
	// file_path := C.GoString((*C.char)(C.mk_mp4_info_get_app(mp4)))
	file_path := C.GoString((*C.char)(C.mk_mp4_info_get_file_path(mp4)))
	fmt.Printf("on_mk_record_mp4_func file_path: start:%v,l:%f, %s\n", start_time, mp4_len, file_path)
	// time.Now().Local().Unix()
}

//export callback_shutdown_play_func_go
func callback_shutdown_play_func_go(index C.int) {
	p := get_play(int(index))
	if p != nil {
		p.send_waitclose()
	}
}

//export callback_frame_play_func_go
func callback_frame_play_func_go(index C.int, frame C.mk_frame_pix, w C.int, h C.int) {
	// fmt.Printf("index %d\r\n", index)
	p := get_play(int(index))
	if p != nil {
		// fmt.Printf("callback_frame_play_func_go %s\n", time.Now().Format(time.StampMilli))
		mat := gcv.NewMatWithSize(int(h), int(w), gcv.MatTypeCV8UC3)
		C.mk_swscale_input_frame(p.playContext.swscale, frame, (*C.uint8_t)(mat.Ptr_V2()))
		if p.dst != nil && len(p.dst) < gimage.Gimage_Cache {
			//gcv.IMWrite("./1.jpg", mat)

			p.dst <- imagenormal.NewImageFromGcv(&mat, -1)
		} else {
			mat.Close()
		}
	}
}
