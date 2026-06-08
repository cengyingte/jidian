package ignoremodbus

import (
	"fmt"
	"log"
	"testing"
	"time"
	"yljd/pkg/logtool"

	"github.com/stretchr/testify/assert"
)

func TestClientddd(t *testing.T) {
	fmt.Printf("test\n")
	c, err := NewClient(
		&ClientConfiguration{
			// URL: fmt.Sprintf("tcp://%s:%d", "210.34.89.21", 502),
			// URL: fmt.Sprintf("tcp://%s:%d", "10.96.5.169", 502),
			URL: fmt.Sprintf("tcp://%s:%d", "127.0.0.1", 45000),
			// URL:     fmt.Sprintf("rtuovertcp://%s:%d", "210.34.89.21", 502),
			// URL:     fmt.Sprintf("rtuovertcp://%s:%d", "127.0.0.1", 502),
			Timeout: time.Second * 6,
			Logger:  log.Default(),
		})
	if err != nil {
		fmt.Println("NewClient err : ", err)
		return
	}
	err = c.Open()
	if err != nil {
		fmt.Println("open err", err)
		return
	}
	defer c.Close()
	time.Sleep(time.Second)
	logtool.Handler.Info("dddd")
	//byte1, err := c.ReadRegisters(651, 2, 0)
	// c.SetEncoding(BIG_ENDIAN, HIGH_WORD_FIRST)
	//c.SetEncoding(LITTLE_ENDIAN, HIGH_WORD_FIRST)
	//c.SetEncoding(BIG_ENDIAN, HIGH_WORD_FIRST)
	// c.SetEncoding(LITTLE_ENDIAN, LOW_WORD_FIRST)
	// c.SetUnitId(1)
	// byte1, err := c.ReadCoils(1, 100)
	// byte1, err := c.ReadCoils(3001, 100)
	// assert.Nil(t, err)
	// t.Logf("ReadCoils : %v\n", byte1)

	// logtool.Handler.Info("ReadCoils : %v\n", byte1)

	// byte1, err := c.ReadCoils(1, 100)
	// t.Logf("ReadCoils : %v\n", byte1)

	err = c.WriteCoil(6045, false)
	t.Logf("WriteCoil : %v\n", err)

	// // time.Sleep(time.Second)
	// byte2, err := c.ReadFloat32s(40001, 1, 0)
	// assert.Nil(t, err)
	// t.Logf("dongfu : %.3f\n", byte2)

	// byte3, err := c.ReadRegisters(46000, 2, 0)
	// assert.Nil(t, err)
	// t.Logf("dongfu : %02x\n", byte3)

	// // byte1, err := c.ReadRegisters(257, 1, 0)
	// byte1, err := c.ReadFloat32s(40000, 1, 0)
	// assert.Nil(t, err)
	// t.Logf("dongfu : %.3f\n", byte1)
	// // time.Sleep(time.Second)
	// byte2, err := c.ReadFloat32s(40001, 1, 0)
	// assert.Nil(t, err)
	// t.Logf("dongfu : %.3f\n", byte2)

	// byte3, err := c.ReadRegisters(46000, 2, 0)
	// assert.Nil(t, err)
	// t.Logf("dongfu : %02x\n", byte3)
}

func TestClient2(t *testing.T) {
	c, err := NewClient(
		&ClientConfiguration{
			URL: fmt.Sprintf("tcp://%s:%d", "192.168.1.203", 502),
			// URL:     fmt.Sprintf("rtuovertcp://%s:%d", "210.34.89.21", 502),
			Timeout: time.Second,
		})
	if err != nil {
		fmt.Println("NewClient err : ", err)
		return
	}
	err = c.Open()
	if err != nil {
		fmt.Println("open err", err)
		return
	}
	defer c.Close()
	c.SetUnitId(0x11)
	// byte1, err := c.ReadRegisters(257, 1, 0)
	byte1, err := c.ReadFloat32s(40000, 1, 0)
	assert.Nil(t, err)
	t.Logf("dongfu : %.3f\n", byte1)
	// time.Sleep(time.Second)
	byte2, err := c.ReadFloat32s(40001, 1, 0)
	assert.Nil(t, err)
	t.Logf("dongfu : %.3f\n", byte2)

	byte3, err := c.ReadRegisters(46000, 2, 0)
	assert.Nil(t, err)
	t.Logf("dongfu : %02x\n", byte3)
}
