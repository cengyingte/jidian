package utilstool

import (
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/astaxie/beego/httplib"
)

func GetStringInt(src string) int {
	src_temp := strings.ReplaceAll(src, ".", "")
	src_int, _ := strconv.Atoi(src_temp)
	return src_int
}

func StringCompare(now, local string) bool {
	return GetStringInt(now) > GetStringInt(local)
}

func GetFileMd5(filename string, md5 string) bool {
	file, err := os.Open(filename)
	if err != nil {
		return false
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return false
	}
	sum := hash.Sum(nil)

	return hex.EncodeToString(sum) == md5
}

func GetFile(url, name string, path string, md5 string, md5switch bool) bool {
	fullname := path + name
	req := httplib.Get(url)
	req.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
	err := req.ToFile(fullname)
	if err != nil {
		return false
	}
	if md5switch {
		//是否开启哈希值校验
		if !GetFileMd5(fullname, md5) {
			os.Remove(fullname)
			return false
		}
	}
	return true
}

// 查找字符串中间的字符
func GetBetweenStr(str, start, end string) string {
	n := strings.Index(str, start)
	if n == -1 {
		n = 0
	} else {
		n = n + len(start) // 增加了else，不加的会把start带上
	}
	str = string([]byte(str)[n:])
	m := strings.Index(str, end)
	if m == -1 {
		m = len(str)
	}
	str = string([]byte(str)[:m])
	return str
}

func Uint16ToUint8Slice(uint16Slice []uint16) []uint8 {
	uint8Slice := make([]uint8, 0, len(uint16Slice)*2)

	for _, val := range uint16Slice {
		// 将每个 uint16 拆分为高字节和低字节
		highByte := uint8(val >> 8)
		lowByte := uint8(val & 0xFF)
		// lowByte := uint8(val >> 8)
		// highByte := uint8(val & 0xFF)

		// 将拆分的字节添加到目标切片中
		uint8Slice = append(uint8Slice, highByte, lowByte)
	}

	return uint8Slice
}

func ReverseByteArray(input []byte) []byte {
	length := len(input)
	output := make([]byte, length)
	for i := 0; i < length; i++ {
		output[i] = input[length-i-1]
	}
	return output
}

func ReverseByteArrayFull(input []byte, num int, negation bool) []byte {
	// length := len(input)
	// output := make([]byte, length)
	// for i := 0; i < length; i++ {
	// 	output[i] = input[length-i-1]
	// }
	length := len(input)
	output := make([]byte, num)
	if !negation {
		for i := 0; i < num; i++ {
			if num > length {
				break
			}
			output[i] = input[i]
		}
	} else {
		for i := 0; i < num; i++ {
			if num > length {
				continue
			}
			output[i] = input[length-i-1+(num-length)]
		}
	}
	return output
}
