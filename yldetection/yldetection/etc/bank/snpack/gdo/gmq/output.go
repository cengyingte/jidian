package gmq

import (
	"container/list"
	"encoding/json"
	"snpack/gdo/gimage"
	"snpack/gdo/gstate"
	"sync"
	"time"

	"gitee.com/wulalade/hwpack/loglog"
	"github.com/streadway/amqp"
)

// func (h *Handler) task_output() {
// }

func (h *Handler) task_output() {
	cache := list.New()
	var mux sync.Mutex

	var rmq Rmq_t
	err := json.Unmarshal([]byte(h.paras), &rmq)
	if err != nil {
		loglog.Handler.Info("gmq des %s: %v", h.paras, err)
	}
	var conn *amqp.Connection
	var ch *amqp.Channel

	go func() {

		go func() {
		con_loop:
			for {
				if h.close_flag {
					break con_loop
				}

				for {
					if h.close_flag {
						break con_loop
					}
					new_conn, new_ch, err := rmq.connectToRabbitMQ()
					if err != nil {
						loglog.Handler.Info("%+v connectToRabbitMQ err %v", rmq, err)
						time.Sleep(time.Second * 5)
						continue
					}
					loglog.Handler.Info("%+v connectToRabbitMQ successful", rmq)
					conn = new_conn
					ch = new_ch
					break
				}
				notifyClose := conn.NotifyClose(make(chan *amqp.Error))
				<-notifyClose
				loglog.Handler.Info("%+v Connection closed, attempting to reconnect...", rmq)
				if ch != nil {
					ch.Close()
				}
				if conn != nil {
					conn.Close()
				}
			}
		}()

		defer func() {
			if ch != nil {
				ch.Close()
			}
			if conn != nil {
				conn.Close()
			}
		}()

		var closeFlag bool
		var msg gimage.Gimage
		for {
			msg = nil
			closeFlag = false
			mux.Lock()
			e := cache.Front()
			if e != nil {
				value := cache.Remove(e)
				if temp, ok := value.(gimage.Gimage); ok {
					msg = temp
				} else if temp, ok := value.(bool); ok {
					closeFlag = temp
				}
			}
			mux.Unlock()
			if closeFlag {
				if msg != nil {
					msg.Close()
					msg = nil
				}
				break
			}
			if !h.suspend {
				// if v != nil {
				if msg != nil && msg.GetType() == gstate.IMAGE_DEFAULT {
					//发送队列信息
					if h.call != nil {
						h.call(h.id, msg, nil, ch, rmq.RmqQueue)
					}
				}
			}
			if msg != nil {
				msg.Close()
				msg = nil
			}
			time.Sleep(time.Millisecond * 20)
		}

	}()

	for {
		if h.src == nil {
			break
		}
		img, ok := <-h.src
		if ok {
			h.rec_num++
			if !h.suspend {
				//没有被挂起
				mux.Lock()
				if h.dst == nil {
					cache.PushBack(img)
				} else {
					cache.PushBack(img.Clone())
				}
				mux.Unlock()
			}
			if h.dst != nil {
				h.dst <- img
			}
		} else {
			//通知关闭
			mux.Lock()
			cache.PushBack(bool(true))
			mux.Unlock()
			break
		}
	}
	if !h.close_flag {
		h.close_flag = true
	}
	loglog.Handler.Info("gmq close %s: %v", h.paras, err)
}
