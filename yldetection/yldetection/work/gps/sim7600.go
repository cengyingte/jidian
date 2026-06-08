package gps

import (
	"fmt"
	"strings"
	"time"

	"gitee.com/wulalade/hwpack/loglog"
	"gitee.com/wulalade/hwpack/nmcli"
	serial "github.com/tarm/goserial"
)

const (
	nmeaCom = "/dev/ttyUSB1"
	atCom   = "/dev/ttyUSB2"

	nmeaCom3 = "/dev/ttyUSB3"
)

func rebootgps() int {
	cfg := &serial.Config{Name: atCom, Baud: 115200, ReadTimeout: time.Millisecond * 100 /*毫秒*/}
	iorwc, err := serial.OpenPort(cfg)
	if err != nil {
		return -1
	}
	defer iorwc.Close()
	buf := make([]byte, 128)

	_, err = iorwc.Write([]byte("at+cgps?\r\n"))
	if err != nil {
		return -2
	}
	time.Sleep(time.Second)
	n, _ := iorwc.Read(buf[0:])
	if n < 0 {
		return -3
	}
	fmt.Println("read : ", string(buf[0:n]))
	if strings.Contains(string(buf[0:n]), "+CGPS: 1,1") {
		//先关闭在打开
		_, err = iorwc.Write([]byte("at+cgps=0\r\n"))
		if err != nil {
			return -4
		}
		time.Sleep(time.Second)
		n, _ = iorwc.Read(buf[0:])
		if n < 0 {
			return -5
		}
		time.Sleep(time.Second * 10)
		_, err = iorwc.Write([]byte("at+cgps=1,1\r\n"))
		if err != nil {
			return -6
		}
		time.Sleep(time.Second)
		n, _ = iorwc.Read(buf[0:])
		if n < 0 {
			return -7
		}
		if !strings.Contains(string(buf[0:n]), "\r\nOK\r\n") {
			return -8
		}
		return 0
	} else {
		_, err = iorwc.Write([]byte("at+cgps=1,1\r\n"))
		if err != nil {
			return -9
		}
		time.Sleep(time.Second)
		n, _ = iorwc.Read(buf[0:])
		if n < 0 {
			return -10
		}
		if !strings.Contains(string(buf[0:n]), "\r\nOK\r\n") {
			return -11
		}
		return 0
	}

}

func opengps() bool {
	cfg := &serial.Config{Name: atCom, Baud: 115200, ReadTimeout: time.Millisecond * 100 /*毫秒*/}
	iorwc, err := serial.OpenPort(cfg)
	if err != nil {
		return false
	}
	defer iorwc.Close()
	buf := make([]byte, 128)

	_, err = iorwc.Write([]byte("at+cgps?\r\n"))
	if err != nil {
		return false
	}
	n, _ := iorwc.Read(buf[0:])
	if n < 0 {
		return false
	}
	fmt.Println("read : ", string(buf[0:n]))
	if strings.Contains(string(buf[0:n]), "+CGPS: 1,1") {
		return true
	}

	_, err = iorwc.Write([]byte("at+cgps=1,1\r\n"))
	if err != nil {
		return false
	}
	n, _ = iorwc.Read(buf[0:])
	if n < 0 {
		return false
	}
	return strings.Contains(string(buf[0:n]), "\r\nOK\r\n")

}

func readGps() {
	cfg := &serial.Config{Name: nmeaCom, Baud: 115200, ReadTimeout: time.Second * 2 /*秒*/}
	iorwc, err := serial.OpenPort(cfg)
	if err != nil {
		return
	}
	defer iorwc.Close()

	buf := make([]byte, 1024*16)
	for {
		n, err := iorwc.Read(buf[0:])
		if err != nil {
			break
		}
		if n > 0 {
			handler.resolutionV2(string(buf[0:n]))
		}
	}
}

func readGpsTest() {
	cfg := &serial.Config{Name: nmeaCom, Baud: 115200, ReadTimeout: time.Second * 2 /*秒*/}
	iorwc, err := serial.OpenPort(cfg)
	if err != nil {
		return
	}
	defer iorwc.Close()
	start_time := time.Now()
	buf := make([]byte, 1024*16)
	for {
		n, err := iorwc.Read(buf[0:])
		if err != nil {
			break
		}
		if n > 0 {
			gpsStr := string(buf[0:n])
			handler.resolutionV2(gpsStr)
			nowtime := time.Now()
			if start_time.Add(time.Second * 30).After(nowtime) {
				loglog.Handler.Info("gps : %s", gpsStr)
			}
			if handler.last_upload.Add(time.Hour).Before(nowtime) {
				start_time = nowtime
				handler.last_upload = nowtime
				ok := rebootgps()
				loglog.Handler.Info("reboot gps : %d", ok)
			}
		}
	}
}
func getDeviceName(device string) string {
	var ethName string
	//获取网卡的名字
	eths, err := nmcli.ListConnections(true)
	if err == nil {
		for _, value := range eths {
			if strings.Contains(value.Device, device) {
				ethName = value.Name
				break
			}
		}
	}
	return ethName
}

func wireUpdown() {
	sim7600name := getDeviceName("usb")
	if sim7600name != "" {
		nmcli.UpDownConnect(sim7600name, nmcli.UP)
	}
	time.Sleep(time.Second * 1)
}

func sim7600h() {
	handler.last_upload = time.Now()

	ok := rebootgps()
	loglog.Handler.Info("reboot gps %d", ok)

	loglog.Handler.Info("gps start")
	for {
		readGpsTest()
		for {
			ok := opengps()
			if ok {
				loglog.Handler.Info("gps init successful")
				break
			} else {
				loglog.Handler.Info("gps init err")
				time.Sleep(time.Second * 10)
			}
		}
	}
}

func sim7600() {
	//复位4g网卡
	wireUpdown()

	//判断是哪个版本的4G
	if sim7600_select() == 1 {
		loglog.Handler.Info("gps sim7600c")
		sim7600c()
	} else {
		loglog.Handler.Info("gps sim7600h")
		sim7600h()
	}
	//sim7600h()

}
