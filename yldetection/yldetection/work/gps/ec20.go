package gps

import (
	"fmt"
	"time"

	"gitee.com/wulalade/hwpack/loglog"
)

func ec20() {

	for {
		time.Sleep(time.Second)
		if handler.modeLocation != nil {
			currentLocation, err := handler.modeLocation.GetCurrentLocation()
			if err != nil {
				loglog.Handler.Error("gps get currentLocation is error : ", err)
				handler.modeLocation = nil
				handler.modem = nil
				handler.modeA = nil
				continue
			}
			handler.resolution(currentLocation.GpsNmea.String())
			fmt.Println("currentLocation : ", currentLocation.String())
		} else {
			handler.init_handler()
			if handler.modeLocation == nil {
				loglog.Handler.Error("gps init is error")
				time.Sleep(time.Second * 10)
			} else {
				loglog.Handler.Info("gps init is successful")
			}
		}
	}
}
