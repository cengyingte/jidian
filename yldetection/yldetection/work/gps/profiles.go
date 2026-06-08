package gps

import (
	"sync"
	"time"

	"gopkg.in/eapache/queue.v1"

	"github.com/maltegrosse/go-modemmanager"
)

const (
	GSV = "GSV" //可见卫星信息
	VTG = "VTG" //地面速度信息
	GSA = "GSA" //当前卫星信息
	GGA = "GGA" //GPS定位信息
	RMC = "RMC" //推荐最小定位信息

	maxggaLen = 200
)

type gps_control struct {
	modeA        modemmanager.ModemManager //总管理
	modem        modemmanager.Modem
	modeLocation modemmanager.ModemLocation
	//dataMap      sync.Map
	//reg          *regexp.Regexp
	gsv         GSVT
	vtg         VTGT
	gsa         GSAT
	gga         GGAT
	rmc         RMCT
	mx          sync.Mutex
	last_upload time.Time
	ggaRing     *queue.Queue 
}
