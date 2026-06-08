package fins

import (
	"testing"
	"time"
	"yljd/pkg/utilstool"

	"github.com/stretchr/testify/assert"
)

// func TestFinsClient(t *testing.T) {
// 	clientAddr := NewAddress("", 9600, 0, 2, 0)
// 	plcAddr := NewAddress("", 9601, 0, 10, 0)

// 	toWrite := []uint16{5, 4, 3, 2, 1}

// 	s, e := NewPLCSimulator(plcAddr)
// 	if e != nil {
// 		panic(e)
// 	}
// 	defer s.Close()

// 	c, e := NewClient(clientAddr, plcAddr)
// 	if e != nil {
// 		panic(e)
// 	}
// 	defer c.Close()

// 	// ------------- Test Words
// 	err := c.WriteWords(MemoryAreaDMWord, 100, toWrite)
// 	assert.Nil(t, err)

// 	vals, err := c.ReadWords(MemoryAreaDMWord, 100, 5)
// 	assert.Nil(t, err)
// 	assert.Equal(t, toWrite, vals)

// 	// test setting response timeout
// 	c.SetTimeoutMs(50)
// 	_, err = c.ReadWords(MemoryAreaDMWord, 100, 5)
// 	assert.Nil(t, err)

// 	// ------------- Test Strings
// 	err = c.WriteString(MemoryAreaDMWord, 10, "ф1234")
// 	assert.Nil(t, err)

// 	v, err := c.ReadString(MemoryAreaDMWord, 12, 1)
// 	assert.Nil(t, err)
// 	assert.Equal(t, "12", v)

// 	v, err = c.ReadString(MemoryAreaDMWord, 10, 3)
// 	assert.Nil(t, err)
// 	assert.Equal(t, "ф1234", v)

// 	v, err = c.ReadString(MemoryAreaDMWord, 10, 5)
// 	assert.Nil(t, err)
// 	assert.Equal(t, "ф1234", v)

// 	// ------------- Test Bytes
// 	err = c.WriteBytes(MemoryAreaDMWord, 10, []byte{0x00, 0x00, 0xC1, 0xA0})
// 	assert.Nil(t, err)

// 	b, err := c.ReadBytes(MemoryAreaDMWord, 10, 2)
// 	assert.Nil(t, err)
// 	assert.Equal(t, []byte{0x00, 0x00, 0xC1, 0xA0}, b)

// 	buf := make([]byte, 8, 8)
// 	binary.LittleEndian.PutUint64(buf[:], math.Float64bits(-20))
// 	err = c.WriteBytes(MemoryAreaDMWord, 10, buf)
// 	assert.Nil(t, err)

// 	b, err = c.ReadBytes(MemoryAreaDMWord, 10, 4)
// 	assert.Nil(t, err)
// 	assert.Equal(t, []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x34, 0xc0}, b)

// 	// ------------- Test Bits
// 	err = c.WriteBits(MemoryAreaDMBit, 10, 2, []bool{true, false, true})
// 	assert.Nil(t, err)

// 	bs, err := c.ReadBits(MemoryAreaDMBit, 10, 2, 3)
// 	assert.Nil(t, err)
// 	assert.Equal(t, []bool{true, false, true}, bs)

// 	bs, err = c.ReadBits(MemoryAreaDMBit, 10, 1, 5)
// 	assert.Nil(t, err)
// 	assert.Equal(t, []bool{false, true, false, true, false}, bs)

// }

// func TestFinsClientDongfu(t *testing.T) {
// 	clientAddr := NewAddress("", 19600, 0, 2, 0)
// 	plcAddr := NewAddress("35.37.66.88", 9603, 0, 0, 0)
// 	// plcAddr := NewAddress("127.0.0.1", 9600, 0, 0, 0)

// 	c, e := NewClient(clientAddr, plcAddr)
// 	if e != nil {
// 		panic(e)
// 	}
// 	defer c.Close()

// 	// vals, err := c.ReadWords(MemoryAreaDMWord, 2000, 200)
// 	// assert.Nil(t, err)
// 	// t.Logf("dongfu : %02x\n", vals)
// 	//H21.3		风机柜2反转_反馈
// 	//H21.2		风机柜2正转_反馈
// 	// vals, err := c.ReadBits(MemoryAreaHRBit, 20, 2, 2)
// 	// assert.Nil(t, err)
// 	// t.Logf("20 dongfu : %v\n", vals)
// 	// vals, err = c.ReadBits(MemoryAreaHRBit, 21, 2, 2)
// 	// assert.Nil(t, err)
// 	// t.Logf("21 dongfu : %v\n", vals)
// 	// vals, err = c.ReadBits(MemoryAreaHRBit, 22, 2, 2)
// 	// assert.Nil(t, err)
// 	// t.Logf("22 dongfu : %v\n", vals)
// 	// vals, err = c.ReadBits(MemoryAreaHRBit, 23, 2, 2)
// 	// assert.Nil(t, err)
// 	// t.Logf("23 dongfu : %v\n", vals)
// 	// vals, err = c.ReadBits(MemoryAreaHRBit, 24, 2, 2)
// 	// assert.Nil(t, err)
// 	// t.Logf("24 dongfu : %v\n", vals)
// 	vals, err := c.ReadBits(MemoryAreaHRBit, 25, 2, 2)
// 	assert.Nil(t, err)
// 	t.Logf("25 dongfu : %v\n", vals)
// 	// vals, err = c.ReadBits(MemoryAreaHRBit, 26, 2, 2)
// 	// assert.Nil(t, err)
// 	// t.Logf("26 dongfu : %v\n", vals)
// 	// vals, err = c.ReadBits(MemoryAreaHRBit, 27, 2, 2)
// 	// assert.Nil(t, err)
// 	// t.Logf("27 dongfu : %v\n", vals)
// 	// vals, err = c.ReadBits(MemoryAreaHRBit, 28, 2, 2)
// 	// assert.Nil(t, err)
// 	// t.Logf("28 dongfu : %v\n", vals)
// 	// vals, err = c.ReadBits(MemoryAreaHRBit, 29, 2, 2)
// 	// assert.Nil(t, err)
// 	// t.Logf("29 dongfu : %v\n", vals)
// 	// vals, err := c.ReadBits(MemoryAreaHRBit, 21, 0, 16)
// 	// assert.Nil(t, err)
// 	// t.Logf("dongfu : %v\n", vals)

// 	// err = c.WriteWords(MemoryAreaWRWord, 2206, []uint16{0x02})
// 	err = c.WriteWords(MemoryAreaDMWord, 2206, []uint16{0x02})
// 	assert.Nil(t, err)

// 	time.Sleep(time.Second)
// 	vals, err = c.ReadBits(MemoryAreaHRBit, 25, 2, 2)
// 	assert.Nil(t, err)
// 	t.Logf("25 dongfu change: %v\n", vals)
// 	// b, err := c.ReadBytes(MemoryAreaDMWord, 10, 2)
// 	// assert.Nil(t, err)
// 	// assert.Equal(t, []byte{0x00, 0x00, 0xC1, 0xA0}, b)

// }

func TestFinsClientBendi(t *testing.T) {
	clientAddr := NewUdpAddress("", 19600, 0, 0, 0)
	// plcAddr := NewUdpAddress("35.37.66.88", 9603, 0, 0, 0)
	plcAddr := NewUdpAddress("127.0.0.1", 9600, 0, 0, 0)

	c, e := NewUdpClient(clientAddr, plcAddr)
	if e != nil {
		panic(e)
	}
	defer c.Close()

	// err := c.WriteWords(MemoryAreaDMWord, 2206, []uint16{0x02})
	// assert.Nil(t, err)

	// err = c.WriteWords(MemoryAreaDMWord, 2206, []uint16{0x02, 0x02})
	// assert.Nil(t, err)

	// err = c.WriteBytes(MemoryAreaDMWord, 2206, []uint8{0x00, 0x02})
	// assert.Nil(t, err)

	// byte1, err := c.ReadWords(MemoryAreaDMWord, 2206, 1)
	// assert.Nil(t, err)
	// t.Logf("dongfu : %02x\n", byte1)
	// byte3, err := c.ReadWords(MemoryAreaDMWord, 2206, 2)
	// assert.Nil(t, err)
	// t.Logf("dongfu : %d\n", utilstool.Uint16ToInt(byte3))
	//131074 双停 65538 反转 131073 正转
	// byte2, err := c.ReadBytes(MemoryAreaDMWord, 2206, 2)
	// assert.Nil(t, err)
	// t.Logf("dongfu : %02x\n", byte2)

	//2204
	// byte4, err := c.ReadBytes(MemoryAreaDMWord, 2204, 2)
	// assert.Nil(t, err)
	// t.Logf("dongfu : %02x\n", byte4)
	err := c.WriteWords(MemoryAreaDMWord, 2106, []uint16{0x02})
	t.Logf("err : %v\n", err)
}

func TestFinsClientTCP(t *testing.T) {
	// clientAddr := NewTcpAddress("", 19600, 0, 2, 0)
	// clientAddr := NewTcpAddress("", 19600, 0, 2, 0)
	// clientAddr := NewTcpAddress("", 0, 0, 2, 0)
	clientAddr := NewTcpAddress("", 0, 0, 0, 0)
	// plcAddr := NewUdpAddress("35.37.66.88", 9603, 0, 0, 0)
	// plcAddr := NewTcpAddress("172.16.3.139", 9600, 0, 2, 0)
	plcAddr := NewTcpAddress("172.16.3.139", 9600, 0, 0, 0)
	// plcAddr := NewTcpAddress("172.16.3.141", 9600, 0, 2, 0)
	// plcAddr := NewTcpAddress("172.16.3.140", 9600, 0, 2, 0)

	c, e := NewTcpClient(clientAddr, plcAddr)
	if e != nil {
		panic(e)
	}
	defer c.Close()

	// err := c.WriteWords(MemoryAreaDMWord, 2206, []uint16{0x02})
	// assert.Nil(t, err)

	// err = c.WriteWords(MemoryAreaDMWord, 2206, []uint16{0x02, 0x02})
	// assert.Nil(t, err)

	// err = c.WriteBytes(MemoryAreaDMWord, 2206, []uint8{0x00, 0x02})
	// assert.Nil(t, err)

	// byte1, err := c.ReadWords(MemoryAreaDMWord, 6, 1)
	// c.SetTimeoutMs(5000)
	// byte1, err := c.ReadWords(MemoryAreaHRWord, 6, 1)
	// assert.Nil(t, err)
	// t.Logf("dongfu111 : %02x\n", byte1)
	// byte3, err := c.ReadWords(MemoryAreaDMWord, 6, 2)
	time.Sleep(time.Second * 3)
	// c.SetTimeoutMs(5000)
	// byte3, err := c.ReadWords(MemoryAreaHRWord, 7, 1)
	// assert.Nil(t, err)
	// t.Logf("dongfu222 : 0X%02X\n", byte3)
	// t.Logf("dongfu222 : %d\n", utilstool.Uint16ToInt(byte3, true))

	// byte7, err := c.ReadWords(MemoryAreaHRWord, 7, 1)
	// assert.Nil(t, err)
	// t.Logf("control no start 7: 0X%02X\n", byte7)
	// t.Logf("control no start : %d\n", utilstool.Uint16ToInt(byte7, true))

	// byte9, err := c.ReadWords(MemoryAreaHRWord, 9, 1)
	// assert.Nil(t, err)
	// t.Logf("control no start 9: 0X%02X\n", byte9)
	// t.Logf("control no start : %d\n", utilstool.Uint16ToInt(byte9, true))

	// byte11, err := c.ReadWords(MemoryAreaHRWord, 11, 1)
	// assert.Nil(t, err)
	// t.Logf("control no start 11: 0X%02X\n", byte11)
	// t.Logf("control no start : %d\n", utilstool.Uint16ToInt(byte11, true))

	// byte13, err := c.ReadWords(MemoryAreaHRWord, 13, 1)
	// assert.Nil(t, err)
	// t.Logf("control no start 13: 0X%02X\n", byte13)
	// t.Logf("control no start : %d\n", utilstool.Uint16ToInt(byte13, true))

	// byte15, err := c.ReadWords(MemoryAreaHRWord, 15, 1)
	// assert.Nil(t, err)
	// t.Logf("control no start 15: 0X%02X\n", byte15)
	// t.Logf("control no start : %d\n", utilstool.Uint16ToInt(byte15, true))

	byte17, err := c.ReadWords(MemoryAreaHRWord, 6, 1)
	assert.Nil(t, err)
	t.Logf("control no start 17: 0X%02X\n", byte17)
	t.Logf("control no start : %d\n", utilstool.Uint16ToInt(byte17, true))

	// return

	// err = c.WriteBits(MemoryAreaHRWord, 16, 0, []bool{false, true, false, false, true, false})
	err = c.WriteBytes(MemoryAreaHRWord, 6, []byte{0, 10})
	t.Logf("control control err: %v\n", err)
	time.Sleep(time.Second * 3)
	byte17, err = c.ReadWords(MemoryAreaHRWord, 6, 1)
	assert.Nil(t, err)
	t.Logf("control control : 0X%02X\n", byte17)
	t.Logf("control control : %d\n", utilstool.Uint16ToInt(byte17, true))

	time.Sleep(time.Second * 10)

	// err = c.WriteBits(MemoryAreaHRWord, 16, 0, []bool{true, false, false, false, true, false})
	err = c.WriteBytes(MemoryAreaHRWord, 6, []byte{0, 9})
	t.Logf("control control err: %v\n", err)
	byte17, err = c.ReadWords(MemoryAreaHRWord, 6, 1)
	assert.Nil(t, err)
	t.Logf("dongfu333 : 0X%02X\n", byte17)
	t.Logf("dongfu333 : %d\n", utilstool.Uint16ToInt(byte17, true))

	//131074 双停 65538 正转 131073 反转
	// byte2, err := c.ReadBytes(MemoryAreaDMWord, 2206, 2)
	// assert.Nil(t, err)
	// t.Logf("dongfu : %02x\n", byte2)

	//2204
	// byte4, err := c.ReadBytes(MemoryAreaDMWord, 2204, 2)
	// assert.Nil(t, err)
	// t.Logf("dongfu : %02x\n", byte4)
}
