package main

import (
	"fmt"
	"time"
	"yldetection/work/gps"
)

func main() {
	gps.Run()

	for {
		time.Sleep(time.Second)
		gga := gps.GetGGA()
		fmt.Println("gga : ", gga)
		vtg := gps.GetVTG()
		fmt.Println("vtg : ", vtg)
		rmc := gps.GetRMC()
		fmt.Println("rmc : ", rmc)
	}

}
