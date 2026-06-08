package zlmedia

/*
#include "mk_mediakit.h"
*/
import "C"

import "unsafe"

func (h *Handler) StartPushPs(url string, port int, ssrc string, isUdp bool) int {
	if h.l == nil {
		return ERROR
	}
	url_c := C.CString(url)
	defer C.free(unsafe.Pointer(url_c))
	ssrc_c := C.CString(ssrc)
	defer C.free(unsafe.Pointer(ssrc_c))
	isUdp_c := C.int(0)
	if isUdp {
		isUdp_c = 1
	}
	C.mk_media_start_send_rtp(h.l, url_c, C.ushort(port), ssrc_c, isUdp_c, nil, nil)
	return SUCCESS
}

func (h *Handler) Stop(ssrc string) int {
	if h.l == nil {
		return ERROR
	}
	if ssrc != "" {
		ssrc_c := C.CString(ssrc)
		defer C.free(unsafe.Pointer(ssrc_c))
		C.mk_media_stop_send_rtp(h.l, ssrc_c)
	} else {
		C.mk_media_stop_send_rtp(h.l, nil)
	}

	return SUCCESS
}
