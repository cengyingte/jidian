package gps

import "strings"

var handler = new_gps_control()

func Run() {

	// hids, _ := usb.EnumerateHid(0x2c7c, 0x0125)
	// if len(hids) > 0 {
	// 	go ec20()
	// } else {
	// 	go sim7600()
	// }

	index, _ := getusbindex()
	if strings.Contains(index, "2c7c:0125") {
		go ec20()
	} else if strings.Contains(index, "05c6:902d") {
		//锐骐物联
		go l170()
	} else {
		go sim7600()
	}
}

func GetGGA() GGAT {
	handler.mx.Lock()
	defer handler.mx.Unlock()
	gga := handler.gga
	return gga
}

func GetGGALast() GGAT {
	handler.mx.Lock()
	defer handler.mx.Unlock()
	l := handler.ggaRing.Length()
	if l > 60 {
		v := handler.ggaRing.Get(60)
		gga, _ := v.(GGAT)
		return gga
	} else if l == 0 {
		gga := handler.gga
		return gga
	}
	v := handler.ggaRing.Get(0)
	gga, _ := v.(GGAT)
	return gga
}

func GetVTG() VTGT {
	handler.mx.Lock()
	defer handler.mx.Unlock()
	vtg := handler.vtg
	return vtg
}

func GetRMC() RMCT {
	handler.mx.Lock()
	defer handler.mx.Unlock()
	rmc := handler.rmc
	return rmc
}
