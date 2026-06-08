package conf

import (
	"fmt"
	"regexp"
	"strings"
	"yldetection/models"
	"yldetection/models/mmmm"

	"gitee.com/wulalade/hwpack/loglog"
	"github.com/astaxie/beego"
	"github.com/axgle/mahonia"
	"github.com/gogf/gf/os/gproc"
	"github.com/wulalawulala/g28181/device"
)

func GetMaybeInterface() string {
	// //获取网卡的名字
	// eths, err := nmcli.ListConnections(true)

	// m := make(map[string]string)

	// if err == nil {
	// 	for _, value := range eths {
	// 		m[value.Type+"_"+value.Device] = value.Device
	// 	}
	// }
	// for k, v := range m {
	// 	if strings.Contains(k, "gsm_cdc-wdm") {
	// 		return v
	// 	}
	// }
	// for k, v := range m {
	// 	if strings.Contains(k, "gsm_ttyUSB2") {
	// 		return v
	// 	}
	// }
	// for k, v := range m {
	// 	if strings.Contains(k, "ethernet_usb1") {
	// 		return v
	// 	}
	// }
	// for k, v := range m {
	// 	if strings.Contains(k, "ethernet_usb0") {
	// 		return v
	// 	}
	// }
	// //有线
	// for k, v := range m {
	// 	if strings.Contains(k, "ethernet_eth") {
	// 		return v
	// 	}
	// }
	// //wifi
	// for k, v := range m {
	// 	if strings.Contains(k, "wifi_wlan") {
	// 		return v
	// 	}
	// }

	// if utils.GetPlatform() == utils.Windows {
	// 	return "以太网"
	// }
	return "eth0"
}

func GetMaybeName() string {
	// //获取网卡的名字
	// eths, err := nmcli.ListConnections(true)

	// m := make(map[string]string)

	// if err == nil {
	// 	for _, value := range eths {
	// 		m[value.Type+"_"+value.Device] = value.Name
	// 	}
	// }
	// for k, v := range m {
	// 	if strings.Contains(k, "gsm_cdc-wdm") {
	// 		return v
	// 	}
	// }
	// for k, v := range m {
	// 	if strings.Contains(k, "gsm_ttyUSB2") {
	// 		return v
	// 	}
	// }
	// for k, v := range m {
	// 	if strings.Contains(k, "ethernet_usb1") {
	// 		return v
	// 	}
	// }
	// for k, v := range m {
	// 	if strings.Contains(k, "ethernet_usb0") {
	// 		return v
	// 	}
	// }
	// //有线
	// for k, v := range m {
	// 	if strings.Contains(k, "ethernet_eth") {
	// 		return v
	// 	}
	// }
	// //wifi
	// for k, v := range m {
	// 	if strings.Contains(k, "wifi_wlan") {
	// 		return v
	// 	}
	// }

	// if utils.GetPlatform() == utils.Windows {
	// 	return "以太网"
	// }
	return "eth0"
}
func GetMIP(name string) string {
	var ip string
	runParas := fmt.Sprintf(`ip addr show %s | grep -Eo "([0-9]{1,3}[.]){3}[0-9]{1,3}" | head -1`, name)
	out, err := gproc.ShellExec(runParas)
	if err != nil {
		return ip
	}

	ips := strings.Split(out, "/")
	if len(ips) < 1 {
		return ""
	}
	ip = ips[0]
	return ip
}

func getImme(example string) string {
	reg, err := regexp.Compile("[^0-9]+")
	if err != nil {
		return ""
	}
	processedString := reg.ReplaceAllString(example, "")
	return processedString
}

func getGBID() string {
	var platInfo models.PlatInfo
	platInfo.Read()
	//福建厦门市
	//35020000 01 07

	return platInfo.GBID
}

func Read(platform *models.PlatInfo, g *device.GB28181Config) {
	// var platform models.PlatInfo
	// platform.Read()

	g.ServerID = platform.ServerID
	g.Realm = platform.Realm
	// g.ServerID = "44010200492000000001"
	// g.Realm = "4401020049"
	g.ServerIp = platform.ServerIp
	g.ServerPort = platform.ServerPort
	// g.ServerIp = "218.107.213.5"
	// g.ServerIp = "117.30.205.219"
	// g.ServerPort = 5060
	g.UserName = platform.UserName
	g.Password = platform.Password
	g.RegExpire = 3600
	g.KeepaliveInterval = 60
	g.MaxKeepaliveRetry = 5

	g.Transport = platform.Transport
	// g.Transport = "TCP"
	// g.LocalHost = utils.GetEthIp(GetMaybeInterface())
	// g.LocalHost = GetMIP(GetMaybeName())
	// if g.LocalHost == "" {
	// 	g.LocalHost = "127.0.0.1"
	// }
	g.LocalHost = "0.0.0.0"
	loglog.Handler.Info("g.LocalHost : %s", g.LocalHost)
	// g.LocalHost = "" //本地ip
	g.LocalSipPort = 45066

	// g.GBID = getGBID() //唯一标识符
	g.GBID = platform.GBID
	g.Version = beego.AppConfig.String("FWVersion")
	// g.Devices = make([]device.DeviceInfo, 3)

	// g.Devices[0].DeviceID = "34020000003310000001"
	// g.Devices[0].Name = "sub_stream"
	// g.Devices[0].Manufacturer = "xmrbi"
	// g.Devices[0].Model = "xmrbi"
	// g.Devices[0].Owner = "Owner"
	// g.Devices[0].CivilCode = "CivilCode"
	// g.Devices[0].Address = g.LocalHost
	// g.Devices[0].Parental = "0"
	// g.Devices[0].ParentID = g.GBID
	// g.Devices[0].SafetyWay = "0"
	// g.Devices[0].RegisterWay = "1"
	// g.Devices[0].Secrecy = "1"
	// g.Devices[0].Status = "ON"

	// g.Devices[1].DeviceID = "34020000003310000002"
	// g.Devices[1].Name = "main_stream"
	// g.Devices[1].Manufacturer = "xmrbi"
	// g.Devices[1].Model = "xmrbi"
	// g.Devices[1].Owner = "Owner"
	// g.Devices[1].CivilCode = "CivilCode"
	// g.Devices[1].Address = g.LocalHost
	// g.Devices[1].Parental = "0"
	// g.Devices[1].ParentID = g.GBID
	// g.Devices[1].SafetyWay = "0"
	// g.Devices[1].RegisterWay = "1"
	// g.Devices[1].Secrecy = "1"
	// g.Devices[1].Status = "ON"

	// g.Devices[2].DeviceID = "34020000003310000003"
	// g.Devices[2].Name = "src_stream"
	// g.Devices[2].Manufacturer = "xmrbi"
	// g.Devices[2].Model = "xmrbi"
	// g.Devices[2].Owner = "Owner"
	// g.Devices[2].CivilCode = "CivilCode"
	// g.Devices[2].Address = g.LocalHost
	// g.Devices[2].Parental = "0"
	// g.Devices[2].ParentID = g.GBID
	// g.Devices[2].SafetyWay = "0"
	// g.Devices[2].RegisterWay = "1"
	// g.Devices[2].Secrecy = "1"
	// g.Devices[2].Status = "ON"

	allstreams, count := mmmm.GetAllStreams()
	g.Devices = make([]device.DeviceInfo, count)
	// loglog.Handler.Info("count %d, %+v", count, allstreams)
	for i := 0; i < int(count); i++ {
		g.Devices[i].DeviceID = allstreams[i].GbID
		g.Devices[i].Name = allstreams[i].Name
		// g.Devices[i].Name = ConvertStr2GBK(allstreams[i].Name)
		g.Devices[i].Manufacturer = "xmrbi"
		// g.Devices[i].Model = "xmrbi"
		g.Devices[i].Model = allstreams[i].Code
		g.Devices[i].Owner = "Owner"
		g.Devices[i].CivilCode = "CivilCode"
		g.Devices[i].Address = g.LocalHost
		g.Devices[i].Parental = "0"
		g.Devices[i].ParentID = g.GBID
		g.Devices[i].SafetyWay = "0"
		g.Devices[i].RegisterWay = "1"
		g.Devices[i].Secrecy = "1"
		g.Devices[i].Status = "ON"
	}

}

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
