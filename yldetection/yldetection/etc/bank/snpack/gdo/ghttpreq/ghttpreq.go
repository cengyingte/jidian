package ghttpreq

import (
	"encoding/json"
	"snpack/gdo/gall"
	"snpack/gdo/gdata"
	"snpack/gdo/gimage"
	"snpack/gdo/gstate"
	"time"

	"gitee.com/wulalade/hwpack/loglog"
)

type Handler struct {
	handler  *gdata.Handler
	interval int
}

func NewHandler(id string, src chan gimage.Gimage, dst chan gimage.Gimage, autocreat bool, para any, interval int, code string) *Handler {

	var GHttpReqPara GHttpReqPara_t
	if p_s, ok := para.(string); ok {
		err := json.Unmarshal([]byte(p_s), &GHttpReqPara)
		if err != nil {
			loglog.Handler.Info("gHttpReqHandler des : %v", err)
		}
		loglog.Handler.Info("gHttpReqHandler des : %+v", GHttpReqPara)
	}
	add := 0
	gdata_handler := gdata.NewHandler(id, src, dst, autocreat, para, func(id string, image gimage.Gimage, para any) bool {
		if image.IsBig() {
			return false
		}
		add++
		if interval == 0 || (interval != 0 && add%interval == 0) {
			//这里才执行
			// //获取多个节点的参数
			// value := image.GetValue()
			// loglog.Handler.Info("BASETYPE_DATA : %s\n", string(gall.EncodePackIndent(value)))
			res, err := upload(&GHttpReqPara, image)
			loglog.Handler.Info("upload %s,err:%v", string(res), err)
			if err == nil {
				if len(GHttpReqPara.Responses) != 0 {
					var paras = make(map[string]any)
					//去做解析
					for i := 0; i < len(GHttpReqPara.Responses); i++ {
						if GHttpReqPara.Responses[i].Value == "" {
							paras[code] = res
						} else {
							// loglog.Handler.Info("GHttpReqPara.Responses[i].Name:%v", GHttpReqPara.Responses[i].Name)
							// loglog.Handler.Info("GHttpReqPara.Responses[i].Value:%v", GHttpReqPara.Responses[i].Value)
							if GHttpReqPara.Responses[i].Name == "openai_content_text" {
								var u MessagesRespond
								err = gall.DecodeCmd(res, &u)
								if err == nil && len(u.Choices) > 0 {
									paras[GHttpReqPara.Responses[i].Name] = u.Choices[0].Message.Content
								}
							} else {
								set_value, err := gdata.FindValueByPath(res, GHttpReqPara.Responses[i].Value)
								if err == nil {
									paras[GHttpReqPara.Responses[i].Name] = set_value
								}
							}
						}
					}
					if len(paras) != 0 {
						img_value := image.GetValue()
						// img_value[code] = gstate.Image_Objetc{
						// 	T:      time.Now(),
						// 	Object: string(gall.EncodePack(paras)),
						// }
						img_value[id] = gstate.Image_Objetc{
							T:      time.Now(),
							Object: string(gall.EncodePack(paras)),
						}
						image.SetValue(img_value)

						value := image.GetValue()
						loglog.Handler.Info("BASETYPE_DATA : %s\n", string(gall.EncodePackIndent(value)))
					}
				}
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
