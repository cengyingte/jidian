package gps

import (
	"fmt"
	"strings"

	"gitee.com/wulalade/hwpack/loglog"
	"gitee.com/wulalade/hwpack/utils"
	"github.com/maltegrosse/go-modemmanager"
	"gopkg.in/eapache/queue.v1"
)

func new_gps_control() *gps_control {
	return &gps_control{
		ggaRing: queue.New(),
		//reg: regexp.MustCompile(`\$.* `), //正则匹配的规则
	}
}

func (g *gps_control) init_handler() {
	if g.modeA != nil || g.modem != nil {
		return
	}
	if g.modeA == nil {
		mmgr, err := modemmanager.NewModemManager()
		if err != nil {
			return
		}
		g.modeA = mmgr
	}
	if g.modeA != nil && g.modem == nil {
		modems, err := g.modeA.GetModems()
		if err != nil {
			return
		}
		if len(modems) < 1 {
			return
		}
		g.modem = modems[0]
	}
	if g.modem != nil && g.modeLocation == nil {
		modemLocation, err := g.modem.GetLocation()
		if err != nil {
			loglog.Handler.Warn("modemLocation GetLocation :%v")
			return
		}
		var tmpLocCap []modemmanager.MMModemLocationSource
		tmpLocCap = append(tmpLocCap, modemmanager.MmModemLocationSourceGpsNmea)
		//tmpLocCap = append(tmpLocCap, modemmanager.MmModemLocationSourceGpsNmea)
		// tmpLocCap = append(tmpLocCap, modemmanager.MmModemLocationSourceGpsRaw)
		err = modemLocation.Setup(tmpLocCap, true)
		if err != nil {
			loglog.Handler.Warn("modemLocation Setup :%v")
			return
		}
		err = modemLocation.SetGpsRefreshRate(1)
		if err != nil {
			loglog.Handler.Warn("modemLocation SetGpsRefreshRate :%v")
		}
		g.modeLocation = modemLocation
	}
}

func (g *gps_control) resolution(origin string) {
	fmt.Printf("resolution : %s\n", origin)
	gpsnmeaS := utils.GetBetweenStr(origin, "[", "]")
	//fmt.Printf("GpsNmea : %s\n", gpsnmeaS)
	arrs := strings.Split(gpsnmeaS, " ")
	//fmt.Printf("arrs : %d\n", len(arrs))
	for _, original := range arrs {
		//resoToMap(original)
		g.resoData(original)
	}
}

func (g *gps_control) resolutionV2(origin string) {
	//fmt.Printf("origin : %s\n", origin)
	arrs := strings.Split(origin, "\r\n")
	//fmt.Printf("arrs : %d\n", len(arrs))
	for _, original := range arrs {
		//resoToMap(original)
		g.resoData(original)
	}
}

// 会缓存
var resolutionV3_cache string = ""

func (g *gps_control) resolutionV3(origin string) {
	// fmt.Printf("origin : %s\n", origin)
	// arrs := strings.Split(origin, "\r\n")
	// fmt.Printf("origin : %s\n", resolutionV3_cache+origin)
	arrs := strings.Split(resolutionV3_cache+origin, "\r\n")
	// fmt.Printf("arrs : %d\n", len(arrs))
	//可能粘包了
	if !strings.HasSuffix(origin, "\r\n") && len(arrs) > 0 {
		resolutionV3_cache = arrs[len(arrs)-1]
	} else {
		resolutionV3_cache = ""
	}
	for _, original := range arrs {
		//resoToMap(original)
		g.resoData(original)
	}
}
