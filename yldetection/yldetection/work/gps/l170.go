package gps

import (
	"io"
	"net"
	"time"

	"gitee.com/wulalade/hwpack/loglog"
)

type TCP_L170 struct {
	conn       net.Conn
	address    string
	loseCount  int  //断开次数
	runFlag    bool //运行标识符
	last_reset time.Time
}

var tcp_L170 TCP_L170

func (t *TCP_L170) Run() {
	loglog.Handler.Info("L170")
	buf := make([]byte, 2048)
	for {
		if t.conn == nil {
			conn, err := net.DialTimeout("tcp4", t.address, 10*time.Second)
			if err != nil {
				loglog.Handler.Warn("%s connect is %v", t.address, err)
				time.Sleep(time.Second * 1)
			} else {
				t.conn = conn
				//初始化
				loglog.Handler.Info("%s connect is successful", t.address)
				t.last_reset = time.Now()
				t.conn = conn
				t.runFlag = true
			}
		} else {
			t.conn.SetReadDeadline(time.Now().Add(time.Second * 3))
			n, err := t.conn.Read(buf[0:])
			if err == io.EOF {
				t.conn.Close()
				t.conn = nil
				t.runFlag = false
			} else if err != nil {
				t.loseCount++
				if t.loseCount > 10 {
					loglog.Handler.Warn("%s heart is err", t.address)
					t.conn.Close()
					t.conn = nil
					t.loseCount = 0
					t.runFlag = false
				}
			} else {
				if n > 0 {
					handler.resolutionV2(string(buf[0:n]))
				}
			}
		}

	}
}
func l170() {
	//复位4g网卡
	wireUpdown()

	handler.last_upload = time.Now()

	tcp_L170.address = "192.168.225.1:5050"
	tcp_L170.Run()
	// ok := rebootgps()
	// loglog.Handler.Info("reboot gps %d", ok)

	// loglog.Handler.Info("gps start")
	// for {
	// 	readGpsTest()
	// 	for {
	// 		ok := opengps()
	// 		if ok {
	// 			loglog.Handler.Info("gps init successful")
	// 			break
	// 		} else {
	// 			loglog.Handler.Info("gps init err")
	// 			time.Sleep(time.Second * 10)
	// 		}
	// 	}
	// }
}
