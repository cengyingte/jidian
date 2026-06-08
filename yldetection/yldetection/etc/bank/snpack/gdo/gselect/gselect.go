package gselect

import (
	"encoding/json"
	"snpack/gdo/gdata"
	"snpack/gdo/gimage"

	"gitee.com/wulalade/hwpack/loglog"
)

type Handler struct {
	handler  *gdata.Handler
	interval int
}

func NewHandler(id string, src chan gimage.Gimage, dst chan gimage.Gimage, autocreat bool, para any, interval int, code string) *Handler {

	// var gSelectPara GSelectPara_t
	// if p_s, ok := para.(string); ok {
	// 	err := json.Unmarshal([]byte(p_s), &gSelectPara)
	// 	if err != nil {
	// 		loglog.Handler.Info("gselect des %s: %v", p_s, err)
	// 	}
	// }

	var gSelectPara GSelectLists_t
	if p_s, ok := para.(string); ok {
		err := json.Unmarshal([]byte(p_s), &gSelectPara)
		if err != nil {
			loglog.Handler.Info("gselect des %s: %v", p_s, err)
		} else {
			// for i := 0; i < len(gSelectPara); i++ {
			// 	newvalue, _ := url.QueryUnescape(gSelectPara[i].Value)
			// 	loglog.Handler.Info("gSelectPara[i].Value %s,to %s", gSelectPara[i].Value, newvalue)
			// }
		}
	}

	add := 0
	gdata_handler := gdata.NewHandler(id, src, dst, autocreat, para, func(id string, image gimage.Gimage, para any) bool {
		if image.IsBig() {
			return false
		}
		add++
		if interval == 0 || (interval != 0 && add%interval == 0) {
			if len(gSelectPara) == 1 {
				// value := image.GetValue()
				// fmt.Printf("BASETYPE_DATA : %s\n", string(gall.EncodePackIndent(value)))
				return do_select(&gSelectPara[0], image)
			}
		}
		return false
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
