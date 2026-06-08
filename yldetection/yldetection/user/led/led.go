package led

import (
	"fmt"
	"io/ioutil"
	"net"
	"strconv"
	"strings"
	"time"
)

const (
	RED     = 0
	GREEN   = 1
	BLUE    = 2
	YELLOW  = 3
	CYAN    = 4
	PURPLE  = 5
	WHITE   = 6
	TURNOFF = 7

	IGNORE = 0xff
)

//创建连接
func ConnectLedCon(address string) (net.Conn, error) {
	return net.DialTimeout("tcp", address, 1*time.Second)
}

//清空缓冲区数据所有数据WitByte
func CleanLedConWitByte(con net.Conn) ([]byte, error) {
	buf := make([]byte, 128)

	err := con.SetReadDeadline(time.Now().Add(1 * time.Second))
	if err != nil {
		return nil, err
	}
	n, err := con.Read(buf[0:])
	if err != nil {
		return nil, err
	}
	return buf[0:n], nil

}

//发送信息WitByte
func WriteLedConWitByte(con net.Conn, conWrite []byte) ([]byte, error) {
	var err error
	buf := make([]byte, 128)
	_, err = con.Write(conWrite)
	if err != nil {
		return nil, err
	}
	err = con.SetReadDeadline(time.Now().Add(3 * time.Second))
	if err != nil {
		return nil, err
	}

	n, err := con.Read(buf[0:])
	if err != nil {
		return nil, err
	}

	return buf[0:n], nil

}

//短链接通信
func ConLedComWitByte(address string, packet []byte) ([]byte, error) {
	con, err := ConnectLedCon(address)
	if err != nil {
		return nil, err
	}
	defer con.Close()

	rec, err := WriteLedConWitByte(con, packet)
	if err != nil {
		return nil, err
	}
	return rec, err
}

//ip转为[]byte
func ipAddrToInt(ipAddr string) []byte {
	if net.ParseIP(ipAddr) == nil {
		return nil
	}
	bits := strings.Split(ipAddr, ".")
	b0, _ := strconv.Atoi(bits[0])
	b1, _ := strconv.Atoi(bits[1])
	b2, _ := strconv.Atoi(bits[2])
	b3, _ := strconv.Atoi(bits[3])
	var buf [4]byte
	buf[0] = byte(b0)
	buf[1] = byte(b1)
	buf[2] = byte(b2)
	buf[3] = byte(b3)
	return buf[0:]
}
func uint16ToBytes(n uint16) []byte {
	return []byte{
		byte(n),
		byte(n >> 8),
	}
}

func getUploadCheck(data []byte) uint16 {
	var check uint16
	check = 0
	for i := 0; i < len(data); i++ {
		check = check + uint16(data[i])
	}
	return check
}

func UploadLedCon(address string, binFile string) (bool, error) {

	var binSize uint16  //文件大小
	var binCheck uint16 //校验码
	content, err := ioutil.ReadFile(binFile)
	if err != nil {
		fmt.Println("UploadLedCon ReadFile err:", err)
		return false, err
	}
	binSize = uint16(len(content))
	//连接
	con, err := ConnectLedCon(address)
	if err != nil {

		return false, err
	}
	defer con.Close()

	CleanLedConWitByte(con)

	//0xff 0xff 为文件大小 00 00 01为版本信息 0xee 0xee为带升级文件效验码
	start_buf := [11]byte{0xfb, 0xd1, 0x08, 0xff, 0xff, 0x00, 0x00, 0x03, 0xee, 0xee, 0xbf}
	binCheck = getUploadCheck(content[0:])
	binSize_buf := uint16ToBytes(binSize)
	start_buf[3] = binSize_buf[0]
	start_buf[4] = binSize_buf[1]
	binCheck_buf := uint16ToBytes(binCheck)
	start_buf[8] = binCheck_buf[0]
	start_buf[9] = binCheck_buf[1]
	fmt.Printf("start_buf:%02x\r\n", start_buf[0:])
	//发送开始指令
	start_rec, err := WriteLedConWitByte(con, start_buf[0:])
	if err != nil {
		return false, err
	}

	//fmt.Printf("start_rec:%02x\r\n", start_rec)

	if len(start_rec) != 13 {
		return false, err
	} else {

	}

	var total_frames uint16
	var i uint16
	up_buf := make([]byte, 139)

	if binSize%128 == 0 {
		total_frames = binSize / 128
		for i = 0; i < total_frames; i++ {
			up_buf[0] = 0xfb
			up_buf[1] = 0xd2
			up_buf[2] = 0x88 //数据域长度
			up_buf[3] = byte(total_frames)
			up_buf[4] = byte(total_frames >> 8)
			up_buf[5] = byte(i)
			up_buf[6] = byte(i >> 8)
			copy(up_buf[7:], content[i*128:128+i*128])
			binCheck = getUploadCheck(content[i*128 : 128+i*128])
			up_buf[136] = byte(binCheck)
			up_buf[137] = byte(binCheck >> 8)
			up_buf[138] = 0xbf
			//循环发送升级包
			up_rec, err := WriteLedConWitByte(con, up_buf[0:])
			if err != nil {
				return false, err
			}
			if len(up_rec) != 12 {
				return false, err
			}
		}
	} else {
		total_frames = (binSize / 128) + 1
		for i = 0; i < total_frames; i++ {
			up_buf[0] = 0xfb
			up_buf[1] = 0xd2
			//不是最后一帧
			if (i + 1) != total_frames {
				up_buf[2] = 0x88 //数据域长度
				up_buf[3] = byte(total_frames)
				up_buf[4] = byte(total_frames >> 8)
				up_buf[5] = byte(i + 1)
				up_buf[6] = byte((i + 1) >> 8)
				up_buf[7] = 128
				copy(up_buf[8:], content[i*128:128+i*128])
				binCheck = getUploadCheck(content[i*128 : 128+i*128])
				up_buf[136] = byte(binCheck)
				up_buf[137] = byte(binCheck >> 8)
				up_buf[138] = 0xbf
				//循环发送升级包
				fmt.Printf("up_buf[%d]:%02x\r\n", len(up_buf[0:]), up_buf[0:])

				up_rec, err := WriteLedConWitByte(con, up_buf[0:])
				if err != nil {
					return false, err
				}
				fmt.Printf("up_rec:%02x\r\n", up_rec)
				if len(up_rec) != 12 {
					return false, err
				}
			} else {
				real_len := binSize % 128
				up_buf[2] = byte(real_len) + 8 //数据域长度
				up_buf[3] = byte(total_frames)
				up_buf[4] = byte(total_frames >> 8)
				up_buf[5] = byte(i + 1)
				up_buf[6] = byte((i + 1) >> 8)
				up_buf[7] = byte(real_len)
				copy(up_buf[8:], content[i*128:])
				binCheck = getUploadCheck(content[i*128:])
				up_buf[8+real_len] = byte(binCheck)
				up_buf[9+real_len] = byte(binCheck >> 8)
				up_buf[10+real_len] = 0xbf
				fmt.Printf("up_buf[%d],%d end:%02x\r\n", real_len, len(content[i*128:]), up_buf[0:11+real_len])
				//循环发送升级包
				up_rec, err := WriteLedConWitByte(con, up_buf[0:11+real_len])
				if err != nil {
					return false, err
				}
				fmt.Printf("up_rec end:%02x\r\n", up_rec)
				if len(up_rec) != 12 {
					return false, err
				}
			}
		}
	}

	//00为完成
	end_buf := []byte{0xfb, 0xd3, 0x02, 0x00, 0xbf}
	//发送开始指令
	end_rec, err := WriteLedConWitByte(con, end_buf[0:])
	fmt.Printf("end_rec:%02x\r\n", end_rec)
	if err != nil {
		return false, err
	}
	if len(end_rec) == 14 {

	}
	return true, nil
}
