package pushFlow

import (
	"sync"
	"time"

	"github.com/gogf/gf/os/gproc"
)

const (
	//maxPushCamera = models.MaxCamera

	Start  = "Start"
	Stop   = "Stop"
	Reload = "Reload"
)

/*
	type PushCamera struct {
		Use       bool
		StartTime int64
		UserID    uint
		Cmd       *exec.Cmd
	}
*/
type pubCameraT struct {
	StartTime time.Time //时间
	Pid       int       //进程pid
	rtspUrl   string    //视频流地址
}

type ControlPub struct {
	UserID uint
	Status string
}

type PushFlowHandler struct {
	Pub_ch      chan ControlPub //用来和外部通信的
	rtcUrl      string
	rtcUrl2     string
	waitgroup   sync.WaitGroup //同步信号
	timeMap     sync.Map       //用来记录时间的 int为user_id 与 gprocManger通信通过pid
	gprocManger *gproc.Manager //用来记录线程的

	//PushCon [maxPushCamera]PushCamera //即将删除

	ip string
}

var handler PushFlowHandler
