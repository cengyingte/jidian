package noqM

import (
	"context"
	"time"

	"yldetection/internal/noq"
)

var NoQM *noq.Noqueue

const (
	PLATFORM_RECEIVE = iota //平台接收
	PLATFORM_SEND
	GPIO_PLATFORM
	APP_TASK
	DEV_TCP_SERVER
	USER_MOCK
	MANAGE_TASK
)

var noqmsg = map[int]string{
	PLATFORM_RECEIVE: "PLATFORM_RECEIVE",
	PLATFORM_SEND:    "PLATFORM_SEND",
	GPIO_PLATFORM:    "GPIO_PLATFORM",
	APP_TASK:         "APP_TASK",
	DEV_TCP_SERVER:   "DEV_TCP_SERVER",
	USER_MOCK:        "USER_MOCK",
	MANAGE_TASK:      "MANAGE_TASK",
}

func init() {
	rt := noq.NewNoqueue()
	NoQM = rt
}

// 获取对应的字符
func GetNoQmsg(code int) string {
	return noqmsg[code]
}

// 获取对应的字符
func PubMsg(id int, obj interface{}) bool {
	ctx, cancel := context.WithTimeout(context.TODO(), time.Millisecond*500)
	defer cancel()
	topic := GetNoQmsg(id)
	err := NoQM.Publish(ctx, topic, obj)
	// if err != nil {
	// 	//switch err {
	// 	//case noq.ErrNotDelivered:
	// 	//case noq.ErrTimedOut:
	// 	//}
	// 	return false
	// }
	// return true

	return err == nil
}

// 获取chan
func GetChan(id int) chan noq.Message {
	topic := GetNoQmsg(id)
	return NoQM.Subscribe(topic)
}

// 删除chan
func DelChan(id int, recv chan noq.Message) {
	<-NoQM.Unsubscribe(GetNoQmsg(id), recv)
}

// 发送信息到接收窗口
type Respon struct {
	Src_id int
	Msg    string
}

// src回传信息
func SrcToDstMsg(src_id int, dst_id int, msg string) {
	respon := Respon{
		Src_id: src_id,
		Msg:    msg,
	}
	PubMsg(dst_id, respon)
}

// 发送信息去src
func ToSrc(src_id int, msg int) {
	PubMsg(src_id, msg)
}

// 获取对应的字符
func PubMsgStr(topic string, obj interface{}) bool {
	ctx, cancel := context.WithTimeout(context.TODO(), time.Millisecond*500)
	defer cancel()
	err := NoQM.Publish(ctx, topic, obj)
	// if err != nil {
	// 	//switch err {
	// 	//case noq.ErrNotDelivered:
	// 	//case noq.ErrTimedOut:
	// 	//}
	// 	return false
	// }
	// return true

	return err == nil
}

func PubMsgStrTimeout(topic string, obj interface{}, timeout time.Duration) bool {
	ctx, cancel := context.WithTimeout(context.TODO(), timeout)
	defer cancel()
	err := NoQM.Publish(ctx, topic, obj)
	// if err != nil {
	// 	//switch err {
	// 	//case noq.ErrNotDelivered:
	// 	//case noq.ErrTimedOut:
	// 	//}
	// 	return false
	// }
	// return true

	return err == nil
}

// 获取chan
func GetChanStr(topic string) chan noq.Message {
	return NoQM.Subscribe(topic)
}

// 删除chan
func DelChanStr(topic string, recv chan noq.Message) {
	<-NoQM.Unsubscribe(topic, recv)
}
