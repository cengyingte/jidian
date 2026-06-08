package gps

import (
	"fmt"
	"strings"
	"time"

	"gitee.com/wulalade/hwpack/loglog"
	serial "github.com/tarm/goserial"
)

func rebootgps3() int {
	cfg := &serial.Config{Name: atCom, Baud: 115200, ReadTimeout: time.Millisecond * 100 /*毫秒*/}
	iorwc, err := serial.OpenPort(cfg)
	if err != nil {
		return -1
	}
	defer iorwc.Close()
	buf := make([]byte, 128)

	_, err = iorwc.Write([]byte("AT+CGNSSPWR?\r\n"))
	if err != nil {
		return -2
	}
	time.Sleep(time.Second)
	n, _ := iorwc.Read(buf[0:])
	if n < 0 {
		return -3
	}
	fmt.Println("read : ", string(buf[0:n]))
	if strings.Contains(string(buf[0:n]), "+CGNSSPWR: 0") {
		//直接打开
		_, err = iorwc.Write([]byte("AT+CGNSSPWR=1\r\n"))
		if err != nil {
			return -4
		}
		time.Sleep(time.Second)
		n, _ = iorwc.Read(buf[0:])
		if n < 0 {
			return -5
		}
		time.Sleep(time.Second * 10)
		_, err = iorwc.Write([]byte("AT+CGNSSTST=1\r\n"))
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
		_, err = iorwc.Write([]byte("AT+CGNSSTST=1\r\n"))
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
func readGpsTest3() {
	cfg := &serial.Config{Name: nmeaCom3, Baud: 115200, ReadTimeout: time.Second * 2 /*秒*/}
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
			handler.resolutionV3(gpsStr)
			nowtime := time.Now()
			if start_time.Add(time.Second * 30).After(nowtime) {
				loglog.Handler.Info("sim 7600c gps : %s", gpsStr)
			}
		}
	}
}

func sim7600c() {
	for {
		if rebootgps3() == 0 {
			break
		}
		time.Sleep(time.Second * 10)
	}
	for {
		readGpsTest3()
		time.Sleep(time.Second * 10)
	}
}

func sim7600_select() int {
	cfg := &serial.Config{Name: atCom, Baud: 115200, ReadTimeout: time.Millisecond * 100 /*毫秒*/}
	iorwc, err := serial.OpenPort(cfg)
	if err != nil {
		return -1
	}
	defer iorwc.Close()
	buf := make([]byte, 1024)

	_, err = iorwc.Write([]byte("AT+SIMCOMATI\r\n"))
	if err != nil {
		return -2
	}
	time.Sleep(time.Second)
	n, _ := iorwc.Read(buf[0:])
	if n < 0 {
		return -3
	}
	fmt.Println("read : ", string(buf[0:n]))
	if strings.Contains(string(buf[0:n]), "Revision: A50C4B06A7600M7") {
		return 1
	}
	return 0
}
