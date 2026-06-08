package utilstool

import (
	"errors"
	"net"
)

//获取网卡的Interfaces
func GetInterfaces(lan string) (net.Interface, error) {
	var query string
	interEth := net.Interface{}
	interfaces, err := net.Interfaces()
	if err != nil {
		//fmt.Println("Error : ", err.Error())
		return interEth, errors.New("not found")
	}
	//如果输入数据为默认为eth0
	if lan == "" {
		query = "eth0"
	} else {
		query = lan
	}

	for _, inter := range interfaces {
		//fmt.Println(inter.Name)
		if inter.Name == query {
			interEth = inter
			return interEth, nil
		}
	}
	return interEth, errors.New("not found")
}

//获取设备本机的ip地址[]byte格式
func GetEthernetIpString(lan string) string {
	var ip string
	var query string
	interfaces, err := net.Interfaces()
	if err != nil {
		//fmt.Println("Error : ", err.Error())
		return ip
	}

	//如果输入数据为空判断哪个平台
	if lan == "" {
		query = "eth0"
	} else {
		query = lan
	}

	for _, inter := range interfaces {
		if inter.Name == query {
			addrs, _ := inter.Addrs()
			for _, address := range addrs {
				if ipnet, ok := address.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
					if ipnet.IP.To4() != nil {
						ip = ipnet.IP.String()
						break
					}
				}
			}
		}
	}
	return ip
}

//获取设备本机的ip地址[]byte格式
func GetEthernetIpByte(lan string) []byte {
	ip := make([]byte, 0)
	var query string
	interfaces, err := net.Interfaces()
	if err != nil {
		//fmt.Println("Error : ", err.Error())
		return ip
	}

	//如果输入数据为空判断哪个平台
	if lan == "" {
		query = "eth0"
	} else {
		query = lan
	}

	for _, inter := range interfaces {
		if inter.Name == query {
			addrs, _ := inter.Addrs()
			for _, address := range addrs {
				if ipnet, ok := address.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
					if ipnet.IP.To4() != nil {
						ip = ipnet.IP.To4()
						break
					}
				}
			}
		}
	}
	return ip
}

//获取设备本机的mac地址 []byte格式
func GetEthernetMacByte(lan string) []byte {
	srcMac := make([]byte, 0)
	var query string

	interfaces, err := net.Interfaces()
	if err != nil {
		return srcMac
	}
	//如果输入数据为空判断哪个平台
	if lan == "" {
		query = "eth0"
	} else {
		query = lan
	}

	for _, inter := range interfaces {
		if inter.Name == query {
			srcMac = append(srcMac, inter.HardwareAddr...)
			//fmt.Println("MAC = ", hex.EncodeToString(inter.HardwareAddr))
			break
		}
	}
	return srcMac
}
