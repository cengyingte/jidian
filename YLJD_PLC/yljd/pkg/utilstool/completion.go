package utilstool

import (
	"math"
	"strconv"
	"strings"
)

// 补全缺少的
func ByteCompletion(src []byte, n int) []byte {
	len_src := len(src)
	if len_src == n {
		return src[0:]
	}
	dst := make([]byte, 0)
	if len_src > n {
		dst = append(dst, src[0:n]...)
	} else {
		dst = append(dst, src...)
		for i := 0; i < (n - len_src); i++ {
			dst = append(dst, 0x00)
		}
	}
	return dst
}

// 删除字符串里面的0x00
func StrRmNull(src string) string {
	return strings.ReplaceAll(src, string([]byte{0x00}), "")
}
func Uint16ToBytes(n uint16) []byte {
	return []byte{
		byte(n >> 8),
		byte(n),
	}
}

// []byte转uint16
// func BytesToUint16(array []byte) uint16 {
// 	var data uint16 = 0
// 	if len(array) == 2 {
// 		data = uint16(array[0])<<8 | uint16(array[1])
// 	}
// 	return data
// }

// func BytesToUint32(array []byte) uint32 {
// 	var data uint32 = 0
// 	if len(array) == 4 {
// 		data = uint32(array[0])<<24 | uint32(array[1])<<16 | uint32(array[2])<<8 | uint32(array[3])
// 	}
// 	return data
// }

func BytesToInt(array []byte) int {
	var data int = 0
	if len(array) <= 4 {
		for i := 0; i < len(array); i++ {
			data = data | int(array[i])<<((len(array)-1-i)*8)
		}
	}
	return data
}

func intValueToBool(s int) bool {
	return s != 0
}
func boolToIntValue(b bool) int {
	if b {
		return 1
	}
	return 0
}
func BoolToInt(array []bool) int {
	var data int = 0
	if len(array) <= 4 {
		for i := 0; i < len(array); i++ {
			data = data | int(boolToIntValue(array[i]))<<((len(array)-1-i)*1)
		}
	}
	return data
}
func IntToBool(value int, n int) []bool {
	data := make([]bool, n)
	for i := 0; i < n; i++ {
		data[i] = intValueToBool(value >> ((n - i - 1) * 1) & 0x01)
	}
	return data
}
func StrToBool(value string, n int) ([]bool, error) {
	valuse, err := strconv.Atoi(value)
	if err != nil {
		return []bool{}, err
	}
	return IntToBool(valuse, n), nil
}
func StrToBytes(v string, n int) ([]byte, error) {
	value := make([]byte, n)
	dataint, err := strconv.Atoi(v)
	if err != nil {
		return value, err
	}
	for i := 0; i < n; i++ {
		value[i] = byte(dataint >> ((n - i - 1) * 8))
	}
	return value, nil
}

func StrToUint16(v string, n int, negation bool) ([]uint16, error) {
	value := make([]uint16, n)
	dataint, err := strconv.Atoi(v)
	if err != nil {
		return value, err
	}
	for i := 0; i < n; i++ {
		if negation {
			value[n-i-1] = uint16(dataint >> ((n - i - 1) * 16))
			// value[i] = uint16(dataint >> ((n - i - 1) * 16))
		} else {
			value[i] = uint16(dataint >> ((n - i - 1) * 16))
			//value[n-i-1] = uint16(dataint >> ((n - i - 1) * 16))
		}
	}
	return value, nil
}

// func Float32ToByte(float float32) []byte {
// 	bits := math.Float32bits(float)
// 	bytes := make([]byte, 4)
// 	binary.BigEndian.PutUint32(bytes, bits)

// 	return bytes
// }

// func Float32TUnit16(float float32) []uint16 {
// 	bits := Float32ToByte(float)
// 	bytes := make([]uint16, 2)
// 	binary.BigEndian.PutUint16(bits[:2], bytes[0])
// 	binary.BigEndian.PutUint16(bits[2:4], bytes[1])
// 	return bytes
// }

// func ByteToFloat32(bytes []byte) float32 {
// 	bits := binary.BigEndian.Uint32(bytes)

// 	return math.Float32frombits(bits)
// }

func Uint16ToFloat32(data []uint16, negation bool) float32 {
	l := len(data)
	if l != 2 {
		return 0
	}
	var bits uint32
	if !negation {
		bits = uint32(data[0])<<16 | uint32(data[1])
	} else {
		bits = uint32(data[1])<<16 | uint32(data[0])
	}
	return math.Float32frombits(bits)
}

func Uint16ToInt(data []uint16, negation bool) uint32 {
	l := len(data)

	var bits uint32
	if l != 2 {
		return bits
	}
	if !negation {
		bits = uint32(data[0])<<16 | uint32(data[1])
	} else {
		bits = uint32(data[1])<<16 | uint32(data[0])
	}
	return bits
}

func StrFloatToUnit16s(v string, negation bool) ([]uint16, error) {
	datafloat, err := strconv.ParseFloat(v, 32)
	if err != nil {
		return []uint16{}, err
	}
	u32byte := math.Float32bits(float32(datafloat))
	bytes := make([]uint16, 2)
	n := len(bytes)
	for i := 0; i < n; i++ {
		//bytes[i] = uint16(u32byte >> ((n - i - 1) * 16))
		if negation {
			bytes[n-i-1] = uint16(u32byte >> ((n - i - 1) * 16))
		} else {
			bytes[i] = uint16(u32byte >> ((n - i - 1) * 16))
		}
	}

	return bytes, nil

	// return Float32TUnit16(float32(datafloat)), nil
}
