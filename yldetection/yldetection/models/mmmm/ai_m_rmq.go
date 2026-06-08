package mmmm

type AiRmqType struct {
	RmqUser  string `gorm:"column:ai_rmq_type_rmq_user"  json:"ai_rmq_type_rmq_user"`   // rmq用户名
	RmqPass  string `gorm:"column:ai_rmq_type_rmq_pass"  json:"ai_rmq_type_rmq_pass"`   // rmq密码
	RmqUrl   string `gorm:"column:ai_rmq_type_rmq_url"  json:"ai_rmq_type_rmq_url"`     //rmq的url  "amqp://%s:%s@172.16.186.101:5672/ai-server"
	RmqQueue string `gorm:"column:ai_rmq_type_rmq_queue"  json:"ai_rmq_type_rmq_queue"` // rmq队列
}
