package led

import (
	"errors"
	"net"
)

//内置灯是否闪烁
func OnOffBlink(address string, blinkstat bool) (bool, error) {

	buf := [5]byte{0xc0, 0x05, 0x02, 0x01, 0x0c}
	if blinkstat {
		buf[3] = 0x00
	}
	rec, err := ConLedComWitByte(address, buf[0:])
	if err != nil {
		return false, err
	}
	//fmt.Printf("rec:%02x\r\n", rec)
	if len(rec) == 5 && rec[3] == 0x00 {
		return true, nil
	}

	return false, nil
}

//修改设备的属性
func SetLedPara(address string, ip string, port uint16, gateway string, mask string) error {
	if net.ParseIP(ip) == nil || net.ParseIP(gateway) == nil || net.ParseIP(mask) == nil {
		return errors.New("SetLedPara paras is err")
	}
	buf := [18]byte{0xc0, 0x01, 0x0f, 0xc0, 0xa8, 0x03, 0xa5, 0x13, 0x88, 0xc0, 0xa8, 0x03, 0x01, 0xff, 0xff, 0xff, 0x00, 0x0c}
	ip_buf := ipAddrToInt(ip)
	if ip_buf == nil {
		return errors.New("ip_buf is err")
	}
	buf[3] = ip_buf[0]
	buf[4] = ip_buf[1]
	buf[5] = ip_buf[2]
	buf[6] = ip_buf[3]
	port_buf := uint16ToBytes(port)
	buf[7] = port_buf[0]
	buf[8] = port_buf[1]
	gateway_buf := ipAddrToInt(gateway)
	if gateway_buf == nil {
		return errors.New("gateway_buf is err")
	}
	buf[9] = gateway_buf[0]
	buf[10] = gateway_buf[1]
	buf[11] = gateway_buf[2]
	buf[12] = gateway_buf[3]
	mask_buf := ipAddrToInt(mask)
	if ip_buf == nil {
		return errors.New("mask_buf is err")
	}
	buf[13] = mask_buf[0]
	buf[14] = mask_buf[1]
	buf[15] = mask_buf[2]
	buf[16] = mask_buf[3]
	rec, err := ConLedComWitByte(address, buf[0:])
	if err != nil {
		return errors.New("SetLedPara tx is err")
	}
	//fmt.Printf("rec:%02x\r\n", rec)
	if len(rec) == 5 && rec[3] == 0x00 {
		return nil
	}

	return errors.New("SetLedPara rec is err")
}

//控制
func ControlLed(address string, insideCor uint8, outsideCor0 uint8, outsideCor1 uint8, outsideCor2 uint8) (bool, error) {

	buf := [12]byte{0xc0, 0x04, 0x09, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0c}
	if insideCor != 0xff {
		buf[3] = 0x01
		buf[4] = insideCor
	}
	if outsideCor0 != 0xff {
		buf[5] = 0x01
		buf[6] = outsideCor0
	}
	if outsideCor1 != 0xff {
		buf[7] = 0x01
		buf[8] = outsideCor1
	}
	if outsideCor2 != 0xff {
		buf[9] = 0x01
		buf[10] = outsideCor2
	}
	rec, err := ConLedComWitByte(address, buf[0:])
	if err != nil {
		return false, err
	}
	//fmt.Printf("rec:%02x\r\n", rec)
	if len(rec) == 5 && rec[3] == 0x00 {
		return true, nil
	}

	return false, nil
}

//控制摄像头开关
func OnOffCamera(address string, camerastat bool) (bool, error) {

	buf := [5]byte{0xc0, 0x06, 0x02, 0x01, 0x0c}
	if camerastat {
		buf[3] = 0x00
	}
	rec, err := ConLedComWitByte(address, buf[0:])
	if err != nil {
		return false, err
	}
	//fmt.Printf("rec:%02x\r\n", rec)
	if len(rec) == 5 && rec[3] == 0x00 {
		return true, nil
	}

	return false, nil
}
