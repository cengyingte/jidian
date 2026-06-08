package platform

import (
	"container/list"
	"time"
	"yldetection/models"

	"gitee.com/wulalade/hwpack/loglog"
)

const max_post = 100

func init() {
	var platInfo models.PlatInfo
	platInfo.Read()
	// handler.Url = "https://aiserver.xmrbi.com/xmrbi-jee-vue/open/api/terminal-event"
	// handler.Url = "http://172.16.180.64:8084/xmrbi-jee-vue/open/api/terminal-event"
	// handler.Imei = "cangku123"
	handler.Url = platInfo.Url

	if handler.Url != "" {

		handler.Imei = platInfo.Imei
		handler.cache_list = list.New()
		handler.post_chan = make(chan PushPara, max_post)
		go run()
		loglog.Handler.Info("handler.Url %d run", handler.Url)
	}
}

func run() {
	sendDuration := time.Second * 1
	sendDelay := time.NewTimer(sendDuration)
	defer sendDelay.Stop()
	var ideaCount int
	for {
		select {
		case value, ok := <-handler.post_chan:
			if ok {
				handler.cache_list.PushBack(value)
			}
		case <-sendDelay.C:
			e := handler.cache_list.Front()
			if e != nil {
				if data, ok := e.Value.(PushPara); ok {
					//调用发送接口
					ok = do(data.UserId)
					if ok {
						handler.cache_list.Remove(e)
					}
				} else {
					handler.cache_list.Remove(e)
				}
				ideaCount = 0
			} else {
				//这里去查询历史记录是否上传
				if ideaCount > 10 {
					doV2()
				} else {
					ideaCount++
				}
			}
			//判断数据是否超长,如果过长删除数据
			now_len := handler.cache_list.Len()
			if now_len > (max_post * 10) {
				for i := 0; i < (now_len - (max_post * 10)); i++ {
					e := handler.cache_list.Front()
					if e != nil {
						handler.cache_list.Remove(e)
					}
				}
			}
			sendDelay.Reset(sendDuration)
		}
	}
}
