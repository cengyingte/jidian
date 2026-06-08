package dlt645

import (
	"testing"
	"time"
	"yljd/internal/devdrv/dstate"
)

// func TestDlt645ClientModbus(t *testing.T) {
// 	h := NewHandler()
// 	h.Init(dstate.ModbusDrv{
// 		Com:     "COM35",
// 		Speed:   1200,
// 		TimeOut: time.Second,
// 	})
// 	_, err1 := h.ReadData("000000508008", "cf01")
// 	if err1 != nil {
// 		t.Errorf("ReadData is Err\n")
// 	}
// 	time.Sleep(time.Second * 2)
// 	_, err2 := h.ReadData("000000501610", "cf01")
// 	if err2 != nil {
// 		t.Errorf("ReadData is Err\n")
// 	}
// }

// // 设置组播地址
// func TestMulticastAddr(t *testing.T) {
// 	h := NewHandler()
// 	h.Init(dstate.ModbusDrv{
// 		Com:     "COM35",
// 		Speed:   1200,
// 		TimeOut: 1 * time.Second,
// 	})

// 	_, err := h.SetAddr("000000501610", 2)
// 	if err != nil {
// 		t.Errorf("SetAddr1 is Err\n")
// 	}
// 	time.Sleep(time.Second)
// 	_, err = h.SetAddr("000000508008", 1)
// 	if err != nil {
// 		t.Errorf("SetAddr2 is Err\n")
// 	}
// }

// // 广播调光
// func TestMuticast(t *testing.T) {
// 	h := NewHandler()
// 	h.Init(dstate.ModbusDrv{
// 		Com:     "COM35",
// 		Speed:   1200,
// 		TimeOut: 1 * time.Second,
// 	})
// 	a := h.SendMulticast(1, 0x32)
// 	if a != 0 {
// 		t.Errorf("Multicast is err\n")
// 	}
// 	time.Sleep(time.Second)
// 	b := h.SendMulticast(1, 0x00)
// 	if b != 0 {
// 		t.Errorf("Multicast is err\n")
// 	}
// }

// 单灯调光
func TestLightControl(t *testing.T) {
	h := NewHandler()
	h.Init(dstate.ModbusDrv{
		Com:     "COM5",
		Speed:   1200,
		TimeOut: 1 * time.Second,
	})
	defer h.Close()
	// time.Sleep(time.Second * 3)
	// a := h.lightControl("000000508129", 0x32)
	// a := h.lightControl("000000508129", 10)
	// if a != 0 {
	// 	t.Errorf("LightControl is err\n")
	// }
	// time.Sleep(time.Second * 3)
	// b := h.lightControl("000000508129", 50)
	// if b != 0 {
	// 	t.Errorf("LightControl is err\n")
	// }
	// time.Sleep(time.Second * 3)
	// c := h.lightControl("000000508129", 100)
	// if c != 0 {
	// 	t.Errorf("LightControl is err\n")
	// }
	// time.Sleep(time.Second * 3)
	// d := h.lightControl("000000508129", 0)
	// if d != 0 {
	// 	t.Errorf("LightControl is err\n")
	// }
	// addr, err := h.ReadAddr()
	// if err != nil {
	// 	t.Errorf("LightControl is err%v\n", err)
	// }
	// t.Logf("read %s\n", addr)
}

// func TestLightControl(t *testing.T) {
// 	h := NewHandler()
// 	h.Init(dstate.ModbusDrv{
// 		Com:     "COM3",
// 		Speed:   1200,
// 		TimeOut: 1 * time.Second,
// 	})
// 	h.Connect()
// 	// a := h.lightControl("000000508008", 0x32)
// 	// if a != 0 {
// 	// 	t.Errorf("LightControl is err\n")
// 	// }
// 	// a := h.lightControl("000000508008", 0)
// 	// a := h.lightControl("000000508008", 0)
// 	// time.Sleep(time.Second * 4)
// 	a2 := h.WriteBytes("c125", 0, []byte{0x30, 0x00}, "000000508008")
// 	if a2 != nil {
// 		t.Errorf("LightControl is err %+v\n", a2)
// 	}
// 	// time.Sleep(time.Second)
// 	// // b := h.lightControl("000000501610", 0x32)
// 	// b := h.lightControl("000000501610", 0)
// 	// if b != 0 {
// 	// 	t.Errorf("LightControl is err\n")
// 	// }
// }
