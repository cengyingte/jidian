package gdata

import "snpack/gdo/gimage"

type Handler struct {
	id       string
	src      chan gimage.Gimage
	dst      chan gimage.Gimage
	para     any
	call     GdataCallBack
	only_big int //只处理大图
	interval int //处理间隔
}

func NewHandler(id string, src chan gimage.Gimage, dst chan gimage.Gimage, autocreat bool, para any, call GdataCallBack) *Handler {
	handler := Handler{
		id: id,
	}
	handler.src = src
	if dst != nil {
		handler.dst = dst
	} else {
		if autocreat {
			handler.dst = make(chan gimage.Gimage, gimage.Gimage_Cache)
		}
	}
	handler.para = para
	handler.call = call
	handler.only_big = -1
	go handler.task()

	return &handler
}

func (h *Handler) GetChan() chan gimage.Gimage {
	return h.dst
}

func (h *Handler) GetPara() any {
	return h.para
}

func (h *Handler) SetBig(big int) {
	h.only_big = big
}

func (h *Handler) SetInterval(interval int) {
	h.interval = interval
}

func (h *Handler) send(img gimage.Gimage) {
	if h.dst != nil {
		h.dst <- img
	} else {
		img.Close()
	}
}

//进入区域，离开区域上报，持续上报定位(每种算法可单独绘制区域，每个算法底下的不同种类也有单独对应区域)
//滞后上报
func (h *Handler) task() {
	// data := make([]byte, 1024*16)
	// datalen := 0
	// fps := 0
	add := 0
	for {
		if h.src == nil {
			break
		}
		img, ok := <-h.src
		if ok {
			if h.only_big == 0 {
				//只处理小图
				if img.IsBig() {
					//出现大图直接发送到后面流程
					h.send(img)
					continue
				} else {
					add++
				}
			} else if h.only_big == 1 {
				//只处理大图
				if img.IsBig() {
					add++
				} else {
					//出现小图直接发往后面流程
					h.send(img)
					continue
				}
			} else {
				//维持原先处理流程

			}
			if h.interval != 0 {
				if add%h.interval == 0 {
					//计算内容,画框之类的操作
					if h.call != nil {
						lost := h.call(h.id, img, h.para)
						if lost {
							img.Close()
							continue
						}
					}
				}
				//发送
				h.send(img)
			} else {
				//计算内容,画框之类的操作
				if h.call != nil {
					lost := h.call(h.id, img, h.para)
					if lost {
						img.Close()
						continue
					}
				}
				//发送
				h.send(img)
			}
		} else {
			break
		}
	}
}
