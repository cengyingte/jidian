package gfilterate

import (
	"snpack/gdo/gdata"
	"snpack/gdo/gimage"
)

type Handler struct {
	handler  *gdata.Handler
	interval int
}

func NewHandler(id string, src chan gimage.Gimage, dst chan gimage.Gimage, autocreat bool, para any, interval int, code string) *Handler {
	// fmt.Printf("!!!!! interval %d\n", interval)
	add := 0
	gdata_handler := gdata.NewHandler(id, src, dst, autocreat, para, func(id string, image gimage.Gimage, para any) bool {
		if image.IsBig() {
			return false
		}
		add++
		// fmt.Printf("!!!!! interval %d,add %d\n", interval, add)

		// value := image.GetValue()
		// fmt.Printf("BASETYPE_DATA : %s\n", string(gall.EncodePackIndent(value)))
		if interval == 0 || (interval != 0 && add%interval == 0) {
			return false
		}
		return true
	})
	return &Handler{
		handler:  gdata_handler,
		interval: interval,
	}
}

func (h *Handler) GetChan() chan gimage.Gimage {
	return h.handler.GetChan()
}

func (h *Handler) GetPara() any {
	return h.handler.GetPara()
}
