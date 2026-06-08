package app

import (
	"encoding/json"
	"time"
	"yljd/internal/noqM"
	"yljd/internal/protocol"
	"yljd/pkg/globe"
	"yljd/pkg/logtool"
)

func Run() {
	//testwork()

	// app_chan := noqM.GetChan(noqM.APP_TASK)
	// defer noqM.DelChan(noqM.APP_TASK, app_chan)
	plat_chan := noqM.GetChan(noqM.PLATFORM_RECEIVE)
	defer noqM.DelChan(noqM.PLATFORM_RECEIVE, plat_chan)
	// button_chan := noqM.GetChan(noqM.GPIO_PLATFORM)
	// defer noqM.DelChan(noqM.GPIO_PLATFORM, button_chan)
	usermock_chan := noqM.GetChan(noqM.USER_MOCK)
	defer noqM.DelChan(noqM.USER_MOCK, usermock_chan)

	idleDuration := time.Second * 30
	idleDelay := time.NewTimer(idleDuration)
	defer idleDelay.Stop()

	heartDuration := time.Second * 45
	heartDelay := time.NewTimer(heartDuration)
	defer heartDelay.Stop()

	for {
		select {
		case v, ok := <-plat_chan:
			if ok {
				v.Result <- nil
				if platdata, ok := v.Obj.([]byte); ok {
					platDecode(platdata)
				}
			}
		case v, ok := <-usermock_chan:
			if ok {
				v.Result <- nil
				if userdata, ok := v.Obj.(protocol.SetStateReq); ok {
					//do_CMD_SET_STATE(&userdata)
					jputout, _ := json.MarshalIndent(userdata, "", " ")
					logtool.Handler.Info("CMD_SET_STATE \n%s", string(jputout))
				}
			}
		case <-idleDelay.C:
			//go toplat(globe.ReqMessagePack(time.Now(), globe.MSG_ALARM, getcon("")).ToBytes())
			idleDelay.Reset(idleDuration)
		case <-heartDelay.C:
			go toplat(globe.ReqMessagePack(time.Now(), globe.MSG_TIME_REQ, []byte{}).ToBytes())
			heartDelay.Reset(heartDuration)
		}

	}

}
