package models

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"yljd/pkg/logtool"
	"yljd/pkg/utilstool"

	"github.com/astaxie/beego"
	"github.com/gogf/gf/os/gproc"
)

// 通过nmcli修改ip
func UpBoardEth(ip, mask, gateway, ip2, mask2, dns string, deviceName string) {

	if deviceName == "" || net.ParseIP(ip) == nil || net.ParseIP(mask) == nil || net.ParseIP(gateway) == nil || net.ParseIP(dns) == nil {
		beego.Info("UpBoardEth is err", ip, mask, gateway, dns, deviceName)
		return
	}

}

// 修改/etc/network/interfaces的文件
func changeInterfaces(l *LanInfo) {
	shellPath := utilstool.GetAbsPath() + "/etc/shell"
	interfaces := shellPath + "/interfaces"
	//不存在创建目录
	if _, err := os.Stat(shellPath); os.IsNotExist(err) {
		os.MkdirAll(shellPath, os.ModePerm)
	}
	if _, err := os.Stat(interfaces); !os.IsNotExist(err) {
		os.Remove(interfaces)
	}
	file, err := os.OpenFile(interfaces, os.O_WRONLY|os.O_CREATE, 0666)
	if err != nil {
		logtool.Handler.Info("interfacesopen file error=%v", err)
		return
	}
	defer file.Close()
	writer := bufio.NewWriter(file)
	paras := make([]string, 0)

	paras = append(paras, "auto lo\n")
	paras = append(paras, "iface lo inet loopback\n")
	paras = append(paras, "\n")
	paras = append(paras, "auto eth0\n")
	paras = append(paras, "iface eth0 inet static\n")
	paras = append(paras, fmt.Sprintf("    address %s\n", l.Ip))
	paras = append(paras, fmt.Sprintf("    netmask %s\n", l.Mask))
	temArr := strings.Split(l.Ip, ".")
	if len(temArr) == 4 {
		temArr[3] = "255"
		paras = append(paras, fmt.Sprintf("    broadcast %s\n", strings.Join(temArr, ".")))
	}
	//logtool.Handler.Info("temArr : %v", temArr)
	// paras = append(paras, fmt.Sprintf("broadcast %s\n", l.Mask))
	paras = append(paras, fmt.Sprintf("    gateway %s\n", l.Gateway))
	paras = append(paras, "\n")
	if net.ParseIP(l.Ip2) != nil {
		//双ip启用
		paras = append(paras, "auto eth1\n")
		paras = append(paras, "iface eth1 inet static\n")
		paras = append(paras, fmt.Sprintf("    address %s\n", l.Ip2))
		temArr2 := strings.Split(l.Ip2, ".")
		if len(temArr2) == 4 {
			temArr2[3] = "255"
			paras = append(paras, fmt.Sprintf("    broadcast %s\n", strings.Join(temArr2, ".")))
		}
		paras = append(paras, fmt.Sprintf("    netmask %s\n", "255.255.255.0"))
		paras = append(paras, "\n")
	}

	for _, value := range paras {
		writer.WriteString(value)
	}
	writer.Flush()
	//复制到目录下
	os.Rename(interfaces, "/etc/network/interfaces")
}

func UpA7Eth(l LanInfo) bool {
	shellPath := utilstool.GetAbsPath() + "/etc/shell"
	interfaces := shellPath + "/interfaces"
	//不存在创建目录
	if _, err := os.Stat(shellPath); os.IsNotExist(err) {
		os.MkdirAll(shellPath, os.ModePerm)
	}
	if _, err := os.Stat(interfaces); !os.IsNotExist(err) {
		os.Remove(interfaces)
	}
	file, err := os.OpenFile(interfaces, os.O_WRONLY|os.O_CREATE, 0666)
	if err != nil {
		beego.Info("interfacesopen file error=%v", err)
		return false
	}
	defer file.Close()
	writer := bufio.NewWriter(file)
	paras := make([]string, 0)

	paras = append(paras, "# /etc/network/interfaces -- configuration file for ifup(8), ifdown(8)\n")
	paras = append(paras, "\n")
	paras = append(paras, "# The loopback interface\n")
	paras = append(paras, "auto lo\n")
	paras = append(paras, "iface lo inet loopback\n")
	paras = append(paras, "\n")

	paras = append(paras, "# Wireless interfaces\n")
	paras = append(paras, "iface wlan0 inet dhcp\n")
	paras = append(paras, "        wireless_mode managed\n")
	paras = append(paras, "        wireless_essid any\n")
	paras = append(paras, "        wpa-driver wext\n")
	paras = append(paras, "        wpa-conf /etc/wpa_supplicant.conf\n")
	paras = append(paras, "\n")

	paras = append(paras, "iface atml0 inet dhcp\n")
	paras = append(paras, "\n")

	paras = append(paras, "# Wired or wireless interfaces\n")
	paras = append(paras, "# auto eth0\n")
	paras = append(paras, "# iface eth0 inet dhcp\n")
	paras = append(paras, "iface eth1 inet dhcp\n")
	paras = append(paras, "\n")

	paras = append(paras, "# Ethernet/RNDIS gadget (g_ether)\n")
	paras = append(paras, "# ... or on host side, usbnet and random hwaddr\n")
	paras = append(paras, "iface usb0 inet static\n")
	paras = append(paras, "        address 192.168.7.2\n")
	paras = append(paras, "        netmask 255.255.255.0\n")
	paras = append(paras, "        network 192.168.7.0\n")
	paras = append(paras, "        gateway 192.168.7.1\n")
	paras = append(paras, "\n")

	paras = append(paras, "# Bluetooth networking\n")
	paras = append(paras, "iface bnep0 inet dhcp\n")

	paras = append(paras, "auto eth0\n")
	paras = append(paras, "iface eth0 inet static\n")
	paras = append(paras, fmt.Sprintf("        address %s\n", l.Ip))
	paras = append(paras, fmt.Sprintf("        netmask %s\n", l.Mask))
	paras = append(paras, fmt.Sprintf("        gateway %s\n", l.Gateway))
	paras = append(paras, fmt.Sprintf("        metric %d\n", 100))
	paras = append(paras, "\n")
	if net.ParseIP(l.Ip2) != nil {
		//双ip启用
		paras = append(paras, "auto eth0:1\n")
		paras = append(paras, "iface eth0:1 inet static\n")
		paras = append(paras, fmt.Sprintf("address %s\n", l.Ip2))
		paras = append(paras, fmt.Sprintf("netmask %s\n", "255.255.255.0"))
		paras = append(paras, "\n")
	}

	for _, value := range paras {
		writer.WriteString(value)
	}
	writer.Flush()
	//复制到目录下
	os.Rename(interfaces, "/etc/network/interfaces")
	return true
}

func StartInitBoard(force bool) {
	l := LanInfo{}
	l.Read()
	var runParas string
	// if l.Ip != utilstool.GetEthernetIpString("eth0") || l.Ip2 != utilstool.GetEthernetIpString("eth1") {
	// 	// runParas = fmt.Sprintf("ifconfig eth0 %s", l.Ip)
	// 	// gproc.ShellExec(runParas)
	// 	changeInterfaces(&l)
	// 	//重启网络
	// 	runParas := "/etc/init.d/S40network restart"
	// 	gproc.ShellExec(runParas)
	// 	logtool.Handler.Info("change board ip")
	// }
	platform := utilstool.GetPlatform()
	if l.Ip != utilstool.GetEthernetIpString("eth0") {
		if platform == utilstool.Linux_a7 {
			UpA7Eth(l)
			runParas := "/etc/init.d/networking restart"
			gproc.ShellExec(runParas)
		}
		// UpA7Eth(l)
		// logtool.Handler.Info("change board ip")
	}

	if force {
		// if l.Gateway != "" {
		// 	runParas = fmt.Sprintf(`route add default  gw %s`, l.Gateway)
		// 	gproc.ShellExec(runParas)
		// }
		if platform == utilstool.Linux_a7 {
			if l.Dns1 != "" && l.Dns2 != "" {
				runParas = fmt.Sprintf(`echo -e  "nameserver %s\nnameserver %s" > /etc/resolv.conf`, l.Dns1, l.Dns2)
				gproc.ShellExec(runParas)
			} else if l.Dns1 != "" {
				runParas = fmt.Sprintf(`echo -e  "nameserver %s" > /etc/resolv.conf`, l.Dns1)
				gproc.ShellExec(runParas)
			} else if l.Dns2 != "" {
				runParas = fmt.Sprintf(`echo -e  "nameserver %s" > /etc/resolv.conf`, l.Dns2)
				gproc.ShellExec(runParas)
			}
		}
	}

}

func FireWallSet(src *string) {
	if *src == "" {
		return
	}
	arrs := strings.Split(*src, ",")
	if len(arrs) == 0 {
		arrs2 := strings.Split(*src, "/")
		if len(arrs2) != 2 {
			*src = ""
		}
	} else {
		for _, original := range arrs {
			arrs2 := strings.Split(original, "/")
			if len(arrs2) != 2 {
				*src = ""
				break
			}
		}
	}

	var runParas string
	runParas = "iptables -F"
	gproc.ShellExec(runParas)
	if *src != "" {
		runParas = fmt.Sprintf(`iptables -I INPUT -s %s -p tcp -j ACCEPT`, *src)
		gproc.ShellExec(runParas)
		runParas = "iptables -A INPUT -p tcp -j DROP"
		gproc.ShellExec(runParas)
	}
}
