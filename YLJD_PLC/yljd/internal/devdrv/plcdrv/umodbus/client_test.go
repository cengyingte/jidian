package umodbus

import (
	"fmt"
	"testing"
	"time"
	"yljd/pkg/logtool"

	"github.com/simonvetter/modbus"
	"github.com/stretchr/testify/assert"
)

func TestClient(t *testing.T) {
	c, err := modbus.NewClient(
		&modbus.ClientConfiguration{
			URL: fmt.Sprintf("tcp://%s:%d", "210.34.89.21", 502),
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

func TestClient2(t *testing.T) {
	c, err := modbus.NewClient(
		&modbus.ClientConfiguration{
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

func TestClientddd2(t *testing.T) {
	fmt.Printf("test\n")
	c, err := modbus.NewClient(
		&modbus.ClientConfiguration{
			// URL: fmt.Sprintf("tcp://%s:%d", "210.34.89.21", 502),
			URL: fmt.Sprintf("tcp://%s:%d", "10.96.87.161", 503),
			//URL: fmt.Sprintf("tcp://%s:%d", "127.0.0.1", 502),
			// URL:     fmt.Sprintf("rtuovertcp://%s:%d", "210.34.89.21", 502),
			// URL:     fmt.Sprintf("rtuovertcp://%s:%d", "127.0.0.1", 502),
			Timeout: time.Second * 2,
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
	// byte1, err := c.ReadRegisters(257, 1, 0)
	// c.SetEncoding(BIG_ENDIAN, HIGH_WORD_FIRST)
	//c.SetEncoding(LITTLE_ENDIAN, HIGH_WORD_FIRST)
	//c.SetEncoding(BIG_ENDIAN, HIGH_WORD_FIRST)
	// c.SetEncoding(LITTLE_ENDIAN, LOW_WORD_FIRST)
	c.SetUnitId(100)
	byte1, err := c.ReadCoils(200, 1)
	assert.Nil(t, err)
	t.Logf("ReadCoils : %v\n", byte1)

	logtool.Handler.Info("ReadCoils : %v\n", byte1)
}

func TestClientRTU(t *testing.T) {
	// Modbus RTU (485) 配置
	// URL 格式: rtu://串口号
	// Windows 环境下串口号需要处理，例如 \\.\COM1
	url := "rtu://\\\\.\\COM1"

	c, err := modbus.NewClient(&modbus.ClientConfiguration{
		URL:      url,
		Speed:    9600,
		DataBits: 8,
		Parity:   modbus.PARITY_NONE,
		StopBits: 1,
		Timeout:  time.Second * 2,
	})
	if err != nil {
		t.Fatalf("NewClient err : %v", err)
	}

	err = c.Open()
	if err != nil {
		t.Fatalf("open err: %v", err)
	}
	defer c.Close()

	// 设置从站 ID (根据图片配置为 2)
	c.SetUnitId(2)

	// 1. 读取保持寄存器 (Holding Registers, 功能码 03)
	// 读取地址 0 开始的 2 个寄存器
	regs, err := c.ReadRegisters(0, 2, modbus.HOLDING_REGISTER)
	if err != nil {
		t.Errorf("ReadRegisters (03) err: %v", err)
	} else {
		t.Logf("ReadRegisters (03) success: %v", regs)
	}

	// 2. 读取线圈 (Coils, 功能码 01)
	coils, err := c.ReadCoils(0, 1)
	if err != nil {
		t.Errorf("ReadCoils (01) err: %v", err)
	} else {
		t.Logf("ReadCoils (01) success: %v", coils)
	}

	// 3. 写入单个寄存器 (功能码 06) 示例
	/*
		err = c.WriteRegister(0, 123)
		if err != nil {
			t.Errorf("WriteRegister err: %v", err)
		} else {
			t.Log("WriteRegister success")
		}
	*/
}
