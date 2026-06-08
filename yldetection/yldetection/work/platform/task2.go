package platform

import (
	"container/list"
	"time"
	"yldetection/models"
	"yldetection/user/globe"

	"gitee.com/wulalade/hwpack/loglog"
)

func init() {
	var platInfo models.PlatInfo
	platInfo.Read()
	// handler2.Url = "https://aiserver.xmrbi.com/xmrbi-jee-vue/open/api/terminal-event"
	// handler2.Url = "http://172.16.180.64:8084/xmrbi-jee-vue/open/api/terminal-event"
	// handler2.Imei = "cangku123"
	handler2.Url = platInfo.ConnectUrl

	if handler2.Url != "" {
		handler2.Imei = globe.GetImei()
		handler2.cache_list = list.New()
		handler2.post_chan = make(chan PushPara, max_post)
		go run2()
		loglog.Handler.Info("handler.Url2 %d run", handler2.Url)
	}
}

func run2() {
	sendDuration := time.Millisecond * 30
	sendDelay := time.NewTimer(sendDuration)
	defer sendDelay.Stop()
	for {
		select {
		case value, ok := <-handler2.post_chan:
			if ok {
				handler2.cache_list.PushBack(value)
			}
		case <-sendDelay.C:
			e := handler2.cache_list.Front()
			if e != nil {
				if data, ok := e.Value.(PushPara); ok {
					//调用发送接口
					// ok = do2(data.UserId)
					// if ok {
					// 	handler2.cache_list.Remove(e)
					// }
					do2(data.UserId)
					handler2.cache_list.Remove(e)

				} else {
					handler2.cache_list.Remove(e)
				}
			}
			//判断数据是否超长,如果过长删除数据
			now_len := handler2.cache_list.Len()
			if now_len > (max_post * 10) {
				for i := 0; i < (now_len - (max_post * 10)); i++ {
					e := handler2.cache_list.Front()
					if e != nil {
						handler2.cache_list.Remove(e)
					}
				}
			}
			sendDelay.Reset(sendDuration)
		}
	}
}
