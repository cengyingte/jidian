package dstate

import (
	"time"

	"github.com/axgle/mahonia"
)

const (
	SUCCESS               = 0
	ERROR                 = -1
	PLEASEINIT            = -2
	LOADERROR             = -3
	FINDERROR             = -4
	SETCALLBACKERROR      = -5
	CONNECTERROR          = -6
	DISCONNECTERROR       = -7
	TRIGGERERROR          = -8
	GETSTATUSERROR        = -9
	SerialError           = -10
	CONNECTSTATELOST      = -11
	NotFoundSerialFuntion = -12
)

const (
	Default_Buff_INDEX       = 0xffffff
	PLC_OMRON_UDP_PORT_START = 45000 //欧姆龙PLC监听的端口起始
)

type PlcDrv struct {
	Ip       string
	Dst_port int

	Dst_node, Dst_unit byte //目标的信息
	Src_node, Src_unit byte //自己的信息
}

type ModbusDrv struct {
	Ip       string
	Dst_port int

	Com     string
	Speed   uint
	TimeOut time.Duration
}

type SiemensDrv struct {
	Ip       string
	Dst_port int

	LocalTSAP int
	Rack      int
	Slot      int
}

// /**************************************************************************
// * 函数名称: LprCallBack
// * 功能描述: 传入的回调函数
// * 输入参数: ip string : ip地址
// *				plateCl string : 车牌颜色
// *				plateNo string : 车牌字母
// *				plateImageData []byte : 小图片
// *				carImageData []byte : 大图片
// * 输出参数:  无
// * 返 回 值: 无
// * 其它说明: 无
// **************************************************************************/
// type LprCallBack func(ip string, plateCl string, plateNo string, plateImageData []byte, carImageData []byte)

// type LprCallBackHandler struct {
// 	rwMut    sync.RWMutex
// 	callBack LprCallBack
// 	intToIp  map[int]string
// 	strToIp  map[string]string
// }

// func (l *LprCallBackHandler) SetCallBack(call LprCallBack) {
// 	l.rwMut.Lock()
// 	defer l.rwMut.Unlock()
// 	l.callBack = call
// }

// func (l *LprCallBackHandler) GetCallBack() (LprCallBack, bool) {
// 	l.rwMut.RLock()
// 	defer l.rwMut.RUnlock()
// 	call := l.callBack
// 	if call == nil {
// 		return nil, false
// 	}
// 	return call, true
// }

// func (l *LprCallBackHandler) initMap() {
// 	l.intToIp = make(map[int]string)
// }

// func (l *LprCallBackHandler) SetMap(index int, ip string) {
// 	l.rwMut.Lock()
// 	defer l.rwMut.Unlock()
// 	if l.intToIp == nil {
// 		l.initMap()
// 	}
// 	l.intToIp[index] = ip
// }

// func (l *LprCallBackHandler) GetMap(index int) (string, bool) {
// 	l.rwMut.RLock()
// 	defer l.rwMut.RUnlock()
// 	if l.intToIp == nil {
// 		return "", false
// 	}
// 	ip, ok := l.intToIp[index]
// 	return ip, ok
// }

// func (l *LprCallBackHandler) DelMap(index int) {
// 	l.rwMut.Lock()
// 	defer l.rwMut.Unlock()
// 	if l.intToIp == nil {
// 		l.initMap()
// 	}
// 	delete(l.intToIp, index)
// }

// func (l *LprCallBackHandler) initMap_str() {
// 	l.strToIp = make(map[string]string)
// }

// func (l *LprCallBackHandler) SetMap_str(index string, ip string) {
// 	l.rwMut.Lock()
// 	defer l.rwMut.Unlock()
// 	if l.strToIp == nil {
// 		l.initMap_str()
// 	}
// 	l.strToIp[index] = ip
// }

// func (l *LprCallBackHandler) GetMap_str(index string) (string, bool) {
// 	l.rwMut.RLock()
// 	defer l.rwMut.RUnlock()
// 	if l.strToIp == nil {
// 		return "", false
// 	}
// 	ip, ok := l.strToIp[index]
// 	return ip, ok
// }

// func (l *LprCallBackHandler) DelMap_str(index string) {
// 	l.rwMut.Lock()
// 	defer l.rwMut.Unlock()
// 	if l.strToIp == nil {
// 		l.initMap_str()
// 	}
// 	delete(l.strToIp, index)
// }

//github.com/axgle/mahonia

func convertToGBKString(src string, srcCode string) string {
	srcCoder := mahonia.NewEncoder(srcCode)
	srcResult := srcCoder.ConvertString(src)
	return srcResult
}
func ConvertStr2GBK(str string) string {
	// body := ""
	body := convertToGBKString(str, "gbk")
	return body
}

func convertToUTF8String(src string, srcCode string) string {
	srcCoder := mahonia.NewDecoder(srcCode)
	srcResult := srcCoder.ConvertString(src)
	return srcResult
}

func ConvertGBK2UTF8(str string) string {
	// body, _ := iconv.ConvertString(str, "gb2312", "utf-8")
	body := convertToUTF8String(str, "gbk")
	return body
}
