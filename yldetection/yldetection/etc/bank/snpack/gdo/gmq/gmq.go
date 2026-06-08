package gmq

import (
	"snpack/gdo/gimage"

	"github.com/streadway/amqp"
)

type Handler struct {
	id         string
	is_out     bool   //发布用
	paras      string //
	close_flag bool   //关闭发起
	src        chan gimage.Gimage
	dst        chan gimage.Gimage
	suspend    bool //暂停
	rec_num    int  //当前接收的帧统计
	call       GmqCallBack
}
type GmqCallBack func(id string, image gimage.Gimage, para any, para2 any, queue string) bool

func NewHandler(id string, is_out bool, paras string, src chan gimage.Gimage, dst chan gimage.Gimage, autocreat bool, call GmqCallBack) *Handler {
	handler := Handler{
		id:      id,
		is_out:  is_out,
		suspend: false,
		paras:   paras,
		call:    call,
	}
	handler.src = src
	if dst != nil {
		handler.dst = dst
	} else {
		if autocreat {
			handler.dst = make(chan gimage.Gimage, gimage.Gimage_Cache)
		}
	}
	go handler.task()

	return &handler
}

func (h *Handler) GetChan() chan gimage.Gimage {
	return h.dst
}

// func (h *Handler) send(img gimage.Gimage) {
// 	if h.dst != nil {
// 		h.dst <- img
// 	} else {
// 		img.Close()
// 	}
// }

func (h *Handler) Close() {
	h.close_flag = true
}

func (h *Handler) Start() {
	h.suspend = false
}

func (h *Handler) Suspend() {
	h.suspend = true
}

func (h *Handler) task() {
	if h.is_out {
		//推送给其他人
		go h.task_output()
	} else {
		//
		go h.task_input()
	}
}

func ToImageChan(para any) chan gimage.Gimage {
	if para != nil {
		if ch, ok := para.(chan gimage.Gimage); ok {
			return ch
		}
	}
	return nil
}

func ToMqchan(para2 any) *amqp.Channel {
	if para2 != nil {
		if ch, ok := para2.(*amqp.Channel); ok {
			return ch
		}
	}
	return nil
}

func ToMqDelivery(para2 any) *amqp.Delivery {
	if para2 != nil {
		if delivery, ok := para2.(*amqp.Delivery); ok {
			return delivery
		}
	}
	return nil
}
