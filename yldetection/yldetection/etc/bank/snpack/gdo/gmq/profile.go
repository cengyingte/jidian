package gmq

import (
	"crypto/tls"
	"fmt"
	"net/url"

	"github.com/streadway/amqp"
)

type Rmq_t struct {
	// RmqUser  string `json:"rmq_user"`
	// RmqPass  string `json:"rmq_pass"`
	// RmqUrl   string `json:"rmq_url"`
	// RmqQueue string `json:"rmq_queue"`

	RmqUser  string `gorm:"column:ai_rmq_type_rmq_user"  json:"ai_rmq_type_rmq_user"`   // rmq用户名
	RmqPass  string `gorm:"column:ai_rmq_type_rmq_pass"  json:"ai_rmq_type_rmq_pass"`   // rmq密码
	RmqUrl   string `gorm:"column:ai_rmq_type_rmq_url"  json:"ai_rmq_type_rmq_url"`     //rmq的url  "amqp://%s:%s@172.16.186.101:5672/ai-server"
	RmqQueue string `gorm:"column:ai_rmq_type_rmq_queue"  json:"ai_rmq_type_rmq_queue"` // rmq队列

}

func (g *Rmq_t) connectToRabbitMQ() (*amqp.Connection, *amqp.Channel, error) {

	// conn, err := amqp.Dial(fmt.Sprintf(g.RmqUrl, url.QueryEscape(g.RmqUser), url.QueryEscape(g.RmqPass)))
	conn, err := amqp.DialTLS(
		fmt.Sprintf(g.RmqUrl, url.QueryEscape(g.RmqUser), url.QueryEscape(g.RmqPass)),
		&tls.Config{InsecureSkipVerify: true},
	)
	if err != nil {
		return nil, nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, nil, err
	}

	return conn, ch, nil
}

func (g *Rmq_t) consumeMessages(ch *amqp.Channel) (<-chan amqp.Delivery, error) {
	msgs, err := ch.Consume(
		g.RmqQueue, // queue name
		"",         // consumer tag
		// true,       // auto-ack
		false, // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		return nil, err
	}
	return msgs, nil
}
