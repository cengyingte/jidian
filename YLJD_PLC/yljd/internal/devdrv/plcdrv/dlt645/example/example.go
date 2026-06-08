package main

import (
	"fmt"
	"time"
	"yljd/internal/devdrv/dstate"
	"yljd/internal/devdrv/plcdrv/dlt645"
)

func main() {
	h := dlt645.NewHandler()
	h.Init(dstate.ModbusDrv{
		// Com:     "/dev/ttymxc1",
		Com:     "COM6",
		Speed:   1200,
		TimeOut: 3 * time.Second,
	})
	defer h.Close()
	h.Connect()
	err := h.WriteBytes("0x08", 0, []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}, "999999999999")
	fmt.Printf(" err :%v\n", err)

	err = h.WriteBytes("c125", 0, []byte{0x01, 0x02}, "999999999999")
	fmt.Printf(" err :%v\n", err)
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
	// 	fmt.Printf("LightControl is err%v\n", err)
	// 	return
	// }
	// fmt.Printf("read %s\n", addr)
	// time.Sleep(time.Second * 5)
	// a := h.LightControl("000000508129", 10)
	// if a != 0 {
	// 	fmt.Printf("LightControl is err\n")
	// }
	// time.Sleep(time.Second * 5)
	// b := h.LightControl("000000508129", 50)
	// if b != 0 {
	// 	fmt.Printf("LightControl is err\n")
	// }
	// time.Sleep(time.Second * 5)
	// c := h.LightControl("000000508129", 80)
	// if c != 0 {
	// 	fmt.Printf("LightControl is err\n")
	// }
	// time.Sleep(time.Second * 5)
	// d := h.LightControl("000000508129", 0)
	// if d != 0 {
	// 	fmt.Printf("LightControl is err\n")
	// }

	// time.Sleep(time.Second * 5)
	// cf01, err := h.ReadData("000000508129", "cf01")
	// if err != nil {
	// 	fmt.Printf("ReadData is err %v\n", err)
	// }
	// fmt.Printf("ReadData is cf01 %02x\n", cf01)

	// time.Sleep(time.Second * 10)
	// cf34, err := h.ReadData("000000508129", "cf34")
	// if err != nil {
	// 	fmt.Printf("ReadData is err %v\n", err)
	// }
	// fmt.Printf("ReadData is cf34 %02x\n", cf34)
}

// func main() {
// 	h := dlt645.NewHandler()
// 	h.Init(dstate.ModbusDrv{
// 		Com:     "/dev/ttymxc1",
// 		Speed:   1200,
// 		TimeOut: 3 * time.Second,
// 	})
// 	defer h.Close()
// 	// time.Sleep(time.Second * 3)
// 	// a := h.lightControl("000000508129", 0x32)
// 	// a := h.lightControl("000000508129", 10)
// 	// if a != 0 {
// 	// 	t.Errorf("LightControl is err\n")
// 	// }
// 	// time.Sleep(time.Second * 3)
// 	// b := h.lightControl("000000508129", 50)
// 	// if b != 0 {
// 	// 	t.Errorf("LightControl is err\n")
// 	// }
// 	// time.Sleep(time.Second * 3)
// 	// c := h.lightControl("000000508129", 100)
// 	// if c != 0 {
// 	// 	t.Errorf("LightControl is err\n")
// 	// }
// 	// time.Sleep(time.Second * 3)
// 	// d := h.lightControl("000000508129", 0)
// 	// if d != 0 {
// 	// 	t.Errorf("LightControl is err\n")
// 	// }
// 	// addr, err := h.ReadAddr()
// 	// if err != nil {
// 	// 	fmt.Printf("LightControl is err%v\n", err)
// 	// 	return
// 	// }
// 	// fmt.Printf("read %s\n", addr)
// 	time.Sleep(time.Second * 5)
// 	a := h.LightControl("000000508129", 10)
// 	if a != 0 {
// 		fmt.Printf("LightControl is err\n")
// 	}
// 	time.Sleep(time.Second * 5)
// 	b := h.LightControl("000000508129", 50)
// 	if b != 0 {
// 		fmt.Printf("LightControl is err\n")
// 	}
// 	time.Sleep(time.Second * 5)
// 	c := h.LightControl("000000508129", 80)
// 	if c != 0 {
// 		fmt.Printf("LightControl is err\n")
// 	}
// 	time.Sleep(time.Second * 5)
// 	d := h.LightControl("000000508129", 0)
// 	if d != 0 {
// 		fmt.Printf("LightControl is err\n")
// 	}

// 	time.Sleep(time.Second * 5)
// 	cf01, err := h.ReadData("000000508129", "cf01")
// 	if err != nil {
// 		fmt.Printf("ReadData is err %v\n", err)
// 	}
// 	fmt.Printf("ReadData is cf01 %02x\n", cf01)

// 	time.Sleep(time.Second * 10)
// 	cf34, err := h.ReadData("000000508129", "cf34")
// 	if err != nil {
// 		fmt.Printf("ReadData is err %v\n", err)
// 	}
// 	fmt.Printf("ReadData is cf34 %02x\n", cf34)
// }

// import (
// 	"log"
// 	"time"

// 	"github.com/tarm/serial"
// 	"github.com/zcx1218029121/go645"
// )

// // 百富电表
// func main() {

// 	c := go645.NewClient(go645.NewRTUClientProvider(go645.WithEnableLogger(), go645.WithSerialConfig(serial.Config{
// 		Name:        "/dev/ttyUSB3",
// 		Baud:        1200,
// 		StopBits:    1,
// 		Parity:      serial.ParityEven,
// 		ReadTimeout: time.Second * 8,
// 	})))

// 	for {
// 		time.Sleep(time.Second)
// 		pr, _, err := c.Read(go645.NewAddress("000000508129", go645.LittleEndian), 0x01)
// 		if err != nil {
// 			log.Print(err.Error())
// 		} else {
// 			println(pr.GetValue())
// 		}
// 	}
// }
