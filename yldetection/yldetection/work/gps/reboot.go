package gps

import (
	"os/exec"
	"strings"
	"time"

	"gitee.com/wulalade/hwpack/loglog"
	"gitee.com/wulalade/hwpack/nmcli"
	"gitee.com/wulalade/hwpack/utils"
)

func ec20wireUpdown() {
	// ec20name := getDeviceName("cdc-wdm")
	// if ec20name != "" {
	// 	nmcli.UpDownConnect(ec20name, nmcli.UP)
	// }
	shell := utils.GetWorkPath() + "/etc/shell/rebootec20.sh"
	exe := exec.Command(shell)
	exe.Start()
	exe.Wait()
	time.Sleep(time.Second * 1)
}

func ruiqiwireUpdown() {
	ruiqiname := getDeviceName("usb")
	if ruiqiname != "" {
		nmcli.UpDownConnect(ruiqiname, nmcli.UP)
	}
	time.Sleep(time.Second * 1)
}

func RebootWire() {
	loglog.Handler.Info("RebootWire start")
	index, _ := getusbindex()
	if strings.Contains(index, "2c7c:0125") {
		ec20wireUpdown()
	} else if strings.Contains(index, "05c6:902d") {
		//锐骐物联,操作GPIO
		ruiqiwireUpdown()
	} else {
		wireUpdown()
	}
	loglog.Handler.Info("RebootWire end")
}
