package gmq

import (
	"encoding/json"
	"time"

	"gitee.com/wulalade/hwpack/loglog"
	"github.com/streadway/amqp"
)

func (h *Handler) task_input() {
	var rmq Rmq_t
	err := json.Unmarshal([]byte(h.paras), &rmq)
	if err != nil {
		loglog.Handler.Info("gmq des %s: %v", h.paras, err)
	}
	var conn *amqp.Connection
	var ch *amqp.Channel
	var msgs <-chan amqp.Delivery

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
			for {
				if h.close_flag {
					break con_loop
				}
				new_msgs, err := rmq.consumeMessages(ch)
				if err != nil {
					loglog.Handler.Info("%+v consumeMessages err %v", rmq, err)
					time.Sleep(time.Second * 5)
					break
				}
				loglog.Handler.Info("%+v consumeMessages successful", rmq)
				msgs = new_msgs
				break
			}
			if msgs == nil {
				continue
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

	sendDuration := time.Second * 1
	sendDelay := time.NewTimer(sendDuration)
	defer sendDelay.Stop()

loop:
	for {
		select {
		case msg, ok := <-msgs:
			if ok {
				// loglog.Handler.Debug("msg : %s", msg.Body)
				h.rec_num++
				if h.call != nil {
					h.call(h.id, nil, h.dst, &msg, rmq.RmqQueue)
					msg.Ack(true)
				}
			}
		case <-sendDelay.C:
			if h.close_flag {
				break loop
			}
			sendDelay.Reset(sendDuration)
		}
	}
	if !h.close_flag {
		h.close_flag = true
	}
	loglog.Handler.Info("gmq close %s: %v", h.paras, err)
}
