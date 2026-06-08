package globe

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func TestHeartbeatReq(t *testing.T) {
	Globle.Group = "1"
	Globle.ParkNo = "ffff"
	Globle.Imei = "112233445566"

	// ReloadGloble("1", "1122", "112233445566")
	opt := ReqMessagePack(time.Now(), 3, []byte{})
	fmt.Printf("\n%+v\n", opt.ToString())
}

func TestHeartbeatRsp(t *testing.T) {
	Globle.Group = "1"
	Globle.ParkNo = "ffff"
	Globle.Imei = "112233445566"

	var heartbeatRsp HeartbeatRsp
	heartbeatRsp.TimeStr = "2022-11-01 14:32:52"
	heartbeatRspbyte, _ := json.Marshal(heartbeatRsp)

	var msgPackRsp MsgRspData
	msgPackRsp.Code = 0
	msgPackRsp.Msg = "success"
	msgPackRsp.Text = string(heartbeatRspbyte)

	// ReloadGloble("1", "1122", "112233445566")

	opt := RspMessagePack("112211223344556616673602784713", time.Now(), 4, &msgPackRsp)

	fmt.Printf("\n%+v\n", opt.ToString())
}

/*
{"data":"{\"devices\":{\"control_4\":2,\"control_3\":2,\"control_2\":2,\"release\":1,\"id\":\"8698270683495840\",\"control_1\":1},\"cmdType\":203,\"release\":1,\"control\":1}","group":"0","imei":"xmrbi00000001","msgType":5,"parkNo":"00","serialId":"00xmrbi0000000116691063789565","sign":"146ea0c1623f59305849aeeb33baece2","timestamp":1669106378956}

*/

func TestDecodeMessagePack(t *testing.T) {
	s := "{\"data\":\"{\\\"msg\\\":\\\"success\\\",\\\"code\\\":0,\\\"text\\\":\\\"{\\\\\\\"timeStr\\\\\\\":\\\\\\\"2022-11-28 15:08:07\\\\\\\"}\\\"}\",\"imei\":\"xmrbi00000001\",\"msgType\":4,\"serialId\":\"00xmrbi0000000116696480902453\",\"sign\":\"45a0177b55731ff4486ff0a77dd1c055\",\"timestamp\":1669648090245}"
	messagePack, err := DecodeMessagePack([]byte(s))
	if err != nil {
		return
	}
	fmt.Printf("\n%+v\n", messagePack)
	messageData, err := DecodeMessageData([]byte(messagePack.Data))
	if err != nil {
		return
	}
	fmt.Printf("\n%+v\n", messageData)
	var u HeartbeatRsp
	err = json.Unmarshal([]byte(messageData.Text), &u)
	if err != nil {
		return
	}
	fmt.Printf("\n%+v\n", u)
}
