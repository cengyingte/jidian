package zlmedia

/*
#include "mk_mediakit.h"
*/
import "C"
import (
	"runtime"
	"sync/atomic"
	"unsafe"
)

const (
	SUCCESS               = 0
	ERROR                 = -1
	PLEASEINIT            = -2
	LOADERROR             = -3
	FINDERROR             = -4
	SETCALLBACKERROR      = -5
	CONNECTERROR          = -6
	DISCONNECTERROR       = -7
	TRIGGERERROR          = -8
	GETSTATUSERROR        = -9
	SerialError           = -10
	CONNECTSTATELOST      = -11
	NotFoundSerialFuntion = -12
)

type Handler struct {
	app, stream                         string
	width, height, fps, bit_rate, codec int
	dts, pts                            uint64
	saveflag, duration                  int
	codec_zlm                           int
	l                                   C.mk_media //操作句柄
}

func (h *Handler) SetPara(app, stream string) int {
	h.app = app
	h.stream = stream
	return SUCCESS
}
func (h *Handler) SetPara2(width, height, fps, bit_rate, codec int) int {
	h.width = width
	h.height = height
	h.fps = fps
	h.bit_rate = bit_rate
	h.codec = codec
	return SUCCESS
}
func (h *Handler) SetPara3(saveflag, duration int) int {
	h.saveflag = saveflag
	h.duration = duration
	return SUCCESS
}

func (h *Handler) Connect() int {
	if h.l == nil {
		if h.codec == 5 {
			h.codec_zlm = 0
		} else if h.codec == 6 {
			h.codec_zlm = 1
		}
		app_c := C.CString(h.app)
		defer C.free(unsafe.Pointer(app_c))
		stream_c := C.CString(h.stream)
		defer C.free(unsafe.Pointer(stream_c))
		vhost_c := C.CString("__defaultVhost__")
		defer C.free(unsafe.Pointer(vhost_c))
		h.l = C.mk_media_create(vhost_c, app_c, stream_c, C.float(h.duration), 0, C.int(h.saveflag))
		C.mk_media_init_video((C.mk_media)(h.l), C.int(h.codec_zlm), C.int(h.width), C.int(h.height), C.float(h.fps), C.int(h.bit_rate))
		C.mk_media_init_complete((C.mk_media)(h.l))
	}

	return SUCCESS
}

func (h *Handler) Pushdata(data unsafe.Pointer, dataLen int, dts, pts uint64) int {
	if h.l == nil {
		return PLEASEINIT
	}

	var tempdts, temppts uint64
	if dts == 0 && pts == 0 {
		h.dts = h.dts + uint64(1000/h.fps)
		h.pts = h.pts + uint64(1000/h.fps)
		tempdts = h.dts
		temppts = h.pts
	} else {
		tempdts = dts
		temppts = pts
	}
	// frame := C.mk_frame_create(C.int(h.codec_zlm), C.ulonglong(tempdts), C.ulonglong(temppts), (*C.char)(data), C.uint(dataLen), nil, nil)
	frame := C.mk_frame_create(C.int(h.codec_zlm), C.uint64_t(tempdts), C.uint64_t(temppts), (*C.char)(data), C.size_t(dataLen), nil, nil)
	C.mk_media_input_frame((C.mk_media)(h.l), frame)
	C.mk_frame_unref(frame)
	return SUCCESS
}

// NewHandler 新建对象
func NewHandler() *Handler {
	if atomic.LoadInt32(&flag) != 1 {
		return nil
	}
	handler := &Handler{}
	runtime.SetFinalizer(handler, func(handler *Handler) {
		if handler.l != nil {
			C.mk_media_release((C.mk_media)(handler.l))
			handler.l = nil
		}
	})
	return handler
}
