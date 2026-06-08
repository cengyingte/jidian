package ntp

import (
	"time"
	"yljd/models"
	"yljd/pkg/logtool"
	"yljd/pkg/utilstool"
)

func Run() {
	var platform models.PlatfromInfo
	platform.Read()

	if !platform.NtpSwitch {
		return
	}
	for {
		ntptime, ok := utilstool.GetSetSystem(platform.NtpUrl, platform.NtpChange)
		if ok {
			logtool.Handler.Info("ntptime :%s", ntptime)
			if utilstool.GetPlatformValue() != utilstool.Windows {
				utilstool.SetSystemTime(ntptime)
			}
		}
		time.Sleep(time.Hour * 24)
	}
}
