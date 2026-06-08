package utilstool

import (
	"testing"
)

func Test_Bool(t *testing.T) {
	// bs := []bool{true, false}
	bs := []bool{true}
	v := BoolToInt(bs)
	t.Logf("BoolToInt[%d]", v)

	bss, _ := StrToBool("2", 2)
	t.Logf("StrToBool[%+v]", bss)
}

func Test_Int(t *testing.T) {
	bs := []uint16{0x01, 0x02}
	v := Uint16ToInt(bs, false)
	t.Logf("BytesToInt[%d]", v)

	bss, _ := StrToUint16("65538", 2, false)
	t.Logf("StrToUint16[%+02x]", bss)

	t.Logf("BytesToInt[%d]", Uint16ToInt(bss, false))
}

func Test_FLOAT(t *testing.T) {

	bss, err := StrFloatToUnit16s("258", false)
	t.Logf("err[%+v]", err)
	t.Logf("StrFloatToBytes[%+v]", bss)

	v := Uint16ToFloat32(bss, false)
	t.Logf("Uint16ToFloat32[%.3f]", v)

}

func Test_CRC7(t *testing.T) {
	v1 := Crc_7([]byte{0x22, 0xce, 0xdb, 0x80})
	t.Errorf("Test_CRC7[%02x]\n", v1)
	v0 := Crc_7([]byte{0x22, 0xce, 0xdb, 0x00})
	t.Errorf("Test_CRC7[%02x]\n", v0)

	// r_buf := []byte{0x22, 0xce, 0xdb, 0xc7}
	r_buf := []byte{0x22, 0xce, 0xdb, 0xc7, 0x01, 0x22, 0xce, 0xdb, 0x06, 0x02}
	// r_buf := []byte{0x22, 0xce, 0xdb, 0x06}
	n := len(r_buf)

	cache := make([]byte, 0)
	cache_lan := 0
	offset := 0

	cache = append(cache, r_buf[0:n]...)
	cache_lan = len(cache)
	offset = 0
	calc_temp := make([]byte, 4)
	t.Logf("cache %02x\n", cache)

	for i := 0; i < cache_lan; i++ {
		if cache_lan-i >= 4 {
			calc_temp[0] = cache[i]
			calc_temp[1] = cache[i+1]
			calc_temp[2] = cache[i+2]
			calc_temp[3] = cache[i+3] & 0b10000000
			value := calc_temp[3] >> 7

			// t.Logf("calc %02x\n", calc_temp)
			// t.Logf("value %d\n", value)
			// t.Logf("cache %02x\n", cache)
			// t.Logf("crc value %02x\n", cache[i+3])
			// t.Logf("Crc_7(calc) %02x\n", Crc_7(calc_temp)|calc_temp[3])
			//剩余大于4
			if Crc_7(calc_temp)|value<<7 == cache[i+3] {
				t.Errorf("%02x, value %d\n", cache[i:i+4], value)
				offset = i + 4
				i = offset - 1
			}
		} else {
			break
		}
	}
	t.Logf("offset %d\n", offset)
	t.Logf("cache %02x\n", cache)
	cache = cache[offset:]
	t.Logf("cache %02x\n", cache)
}
