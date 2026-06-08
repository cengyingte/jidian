package doai

import (
	"encoding/json"
	"sync"
	"time"
	"yldetection/internal/noqM"
	"yldetection/models"
	"yldetection/user/protocol"

	ccc "context"

	"gitee.com/wulalade/hwpack/loglog"
	"github.com/astaxie/beego/context"
	uuid "github.com/satori/go.uuid"
)

type BodyStruct struct {
	Base64    string                 `json:"base64"` //图片信息
	Big       bool                   `json:"big"`
	AiControl protocol.NodeAiControl `json:"ai_control"`
}

var methonFunc = make(map[string]string)
var mux sync.Mutex

func Callback(c *context.Context) map[string]interface{} {
	var res = make(map[string]interface{})

	methon := c.Request.URL.String()
	loglog.Handler.Info("methon : %s", methon)

	mux.Lock()
	value, ok := methonFunc[methon]
	mux.Unlock()

	if ok {
		var u BodyStruct
		err := json.Unmarshal(c.Input.RequestBody, &u)
		if err == nil {
			// loglog.Handler.Info("base64 : %s", u.Base64)
			//发送到处理的线程
			//生成处理序列号
			wantid := uuid.Must(uuid.NewV4()).String()
			ok := noqM.PubMsgStrTimeout(
				value,
				protocol.AiReq{
					UUID: wantid,
					// Image: c.Input.Query("base64"),
					Image:     u.Base64,
					Big:       u.Big,
					AiControl: u.AiControl,
				},
				time.Second*2,
			)
			if ok {
				subch := noqM.GetChanStr(wantid)
				defer noqM.DelChanStr(wantid, subch)
				timeoutctx, cancel := ccc.WithTimeout(ccc.TODO(), time.Second*5)
				defer cancel()
				select {
				case <-timeoutctx.Done():
					res["msg"] = "wait2 is timeout"
				case subdata, ok3 := <-subch:
					if ok3 {
						subdata.Result <- nil
						if resdata, ok4 := subdata.Obj.(string); ok4 {
							res["msg"] = resdata
						} else {
							res["msg"] = "wait4 is timeout"
						}
					} else {
						res["msg"] = "wait3 is timeout"
					}
				}
			} else {
				res["msg"] = "wait1 is timeout"
			}
		} else {
			res["msg"] = "please check request paras"
			// loglog.Handler.Info("rec :%s", string(c.Input.RequestBody))
		}
	} else {
		res["msg"] = "not found ai type"
	}
	res["code"] = models.SUCCSE

	return res
}

func Add(key, value string) {
	mux.Lock()
	defer mux.Unlock()
	methonFunc[key] = value
}
