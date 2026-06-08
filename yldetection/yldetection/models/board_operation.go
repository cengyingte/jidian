package models

import (
	"fmt"
	"net"

	"gitee.com/wulalade/hwpack/nmcli"
)

func getDeviceName(device string) string {
	var ethName string
	//获取网卡的名字
	eths, err := nmcli.ListConnections(false)
	if err == nil {
		for _, value := range eths {
			if value.Device == device {
				ethName = value.Name
				break
			}
		}
	}
	return ethName
}

// 通过nmcli修改ip
func UpBoardEth(ip, mask, gateway, ip2, dns string, deviceName string, ignore bool) {

	if deviceName == "" || net.ParseIP(ip) == nil || net.ParseIP(mask) == nil || net.ParseIP(gateway) == nil || net.ParseIP(dns) == nil {
		return
	}

	setIp := nmcli.IpDefaults{
		DNS:         dns,
		Ipv4Address: fmt.Sprintf("%s/%d", ip, nmcli.StringIpToInt(mask)), //默认为255.255.255.0
		Ipv4Gateway: gateway,
	}
	nmcli.ModifyIp(deviceName, setIp)
	if net.ParseIP(ip2) != nil {
		nmcli.AddOrDeleteIp(deviceName, ip2, mask, nmcli.ADD)
	}
	if ignore {
		nmcli.UnusedRoute(deviceName, nmcli.YES)
	} else {
		nmcli.UnusedRoute(deviceName, nmcli.No)
	}

	nmcli.UpDownConnect(deviceName, nmcli.UP)
}

func StartInitBoard() {

	// if utils.GetPlatformValue() != utils.Linux_nano46 {
	// 	return
	// }
	w := WanInfo{}
	w.Read()
	// l := LanInfo{}
	// l.Read()
	deviceName := getDeviceName("eth0")
	if w.NmcliName != deviceName {
		w.NmcliName = deviceName
		if w.NmcliName != "" {
			UpBoardEth(w.Ip, w.Mask, w.Gateway, w.Ip2, w.Dns, deviceName, w.Wireless)
		}
	}

	// deviceName = getDeviceName("eth1")
	// if ReadTable(ETH_LAN_SETCTION, NAME) != deviceName {
	// 	WriteTable(ETH_LAN_SETCTION, NAME, deviceName)
	// 	if deviceName != "" {
	// 		UpBoardEth(l.Ip, l.Mask, l.Gateway, l.Ip2, l.Dns, deviceName)
	// 	}
	// }

}

func ReSetDefaultBoard() {
	w := WanInfo{
		Ip:       default_lan_ip,
		Mask:     default_lan_mask,
		Gateway:  default_lan_gateway,
		Dns:      default_lan_dns1,
		Ip2:      "",
		Wireless: true,
	}
	w.Change(true)
	// l := LanInfo{
	// 	Ip:      default_ETH_LAN_IP,
	// 	Mask:    default_ETH_LAN_Mask,
	// 	Gateway: default_ETH_LAN_Gateway,
	// 	Dns:     default_ETH_LAN_Dns,
	// 	Ip2:     "",
	// }
	// l.Change(true)
	// WriteTable(ETH_WAN_SETCTION, Ip2, "")
	// WriteTable(ETH_LAN_SETCTION, Ip2, "")
}
