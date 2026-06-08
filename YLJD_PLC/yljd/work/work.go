package work

import (
	"yljd/internal/hmq"
	"yljd/work/job"
	"yljd/work/ntp"
	"yljd/work/platform"
	"yljd/work/sensor"
	"yljd/work/task2"
)

func Run() {
	findTask()

	// go app.Run()
	go ntp.Run()

	go hmq.Run()

	go sensor.Run()

	go task2.Run()

	go platform.Run()

	go job.Run()

	go keep_task()
	// go manage.Run()

	// var p models.PlatfromInfo
	// p.Read()
	// go whb.TcpServer_PRO(noqM.MANAGE_TASK, noqM.DEV_TCP_SERVER, p.TcpPort)

}
