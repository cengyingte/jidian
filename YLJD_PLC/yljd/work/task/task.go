package task

import (
	"strconv"
	"time"
	"yljd/internal/devdrv/dstate"
	"yljd/internal/devdrv/plcdrv/dlt645"
	"yljd/internal/devdrv/plcdrv/dunwei"
	"yljd/internal/devdrv/plcdrv/fins"
	"yljd/internal/devdrv/plcdrv/ignoremodbus"
	"yljd/internal/devdrv/plcdrv/umodbus"
	"yljd/internal/devdrv/plcdrv/urs485"
	"yljd/internal/devdrv/plcdrv/urs485overtcp"
	"yljd/internal/devdrv/plcdrv/urs485overudp"
	"yljd/internal/devdrv/plcdrv/usiemens"
	"yljd/models"
	"yljd/pkg/logtool"
)

func (t *TaskInfo) CreatTask() {
	if !t.Device.Enable {
		logtool.Handler.Info("device : %+v disable", t.Device.DeviceUserdata)
		return
	}
	logtool.Handler.Info("device : %+v", t.Device.DeviceUserdata)
	timeout := time.Millisecond * 200
	if t.Device.Timeout != 0 {
		timeout = time.Duration(t.Device.Timeout) * time.Millisecond
	}
	switch t.Device.DeviceType {
	case models.DeviceType_PLC_OMR_CJ2M:
		//欧姆龙
		t.handler = fins.NewHandler()
		t.handler.Init(dstate.PlcDrv{
			Ip:       t.Device.SitesIp,
			Dst_port: int(t.Device.SitesPort),
			Src_node: 0, //默认2
		})
		t.handler.Connect()
		// t.handler.SetCache(32)
		if t.Device.MaxCache != 0 {
			t.handler.SetCache(t.Device.MaxCache) //最大为122,不可以超过
		} else {
			t.handler.SetCache(64)
		}
	case models.DeviceType_TONGXINGUANLIJI_PMC_1380:
		//通信管理机,modbusTcp都可以用这套
		t.handler = umodbus.NewHandler()
		t.handler.Init(dstate.ModbusDrv{
			Ip:       t.Device.SitesIp,
			Dst_port: int(t.Device.SitesPort),
			TimeOut:  timeout,
		})
		t.handler.Connect()
		if t.Device.MaxCache != 0 {
			t.handler.SetCache(t.Device.MaxCache) //最大为122,不可以超过
		} else {
			t.handler.SetCache(122) //最大为122,不可以超过
		}
	case models.RS485_DEVICE:
		//有线的485总线
		t.handler = urs485.NewHandler()
		t.handler.Init(dstate.ModbusDrv{
			Com:   t.Device.Uart,
			Speed: uint(t.Device.Baud),
			// TimeOut: time.Millisecond * 100,
			TimeOut: timeout,
			// TimeOut: time.Millisecond * 300,
			// TimeOut: time.Millisecond * 450,
		})
		t.handler.Connect()
		if t.Device.MaxCache != 0 {
			t.handler.SetCache(t.Device.MaxCache) //最大为122,不可以超过
		} else {
			t.handler.SetCache(2)
		}
		// t.handler.SetCache(16)
	case models.RS485_OVER_TCP_DEVICE:
		//有线的485总线
		t.handler = urs485overtcp.NewHandler()
		t.handler.Init(dstate.ModbusDrv{
			Ip:       t.Device.SitesIp,
			Dst_port: int(t.Device.SitesPort),
			TimeOut:  timeout,
		})
		t.handler.Connect()
		if t.Device.MaxCache != 0 {
			t.handler.SetCache(t.Device.MaxCache) //最大为122,不可以超过
		} else {
			t.handler.SetCache(2)
		}
	case models.RS485_OVER_UDP_DEVICE:
		//有线的485总线
		t.handler = urs485overudp.NewHandler()
		t.handler.Init(dstate.ModbusDrv{
			Ip:       t.Device.SitesIp,
			Dst_port: int(t.Device.SitesPort),
			TimeOut:  timeout,
		})
		t.handler.Connect()
		if t.Device.MaxCache != 0 {
			t.handler.SetCache(t.Device.MaxCache) //最大为122,不可以超过
		} else {
			t.handler.SetCache(2)
		}
	case models.RS485_DLT645_DEVICE:
		//有线的485总线dlt645
		t.handler = dlt645.NewHandler()
		t.handler.Init(dstate.ModbusDrv{
			Com:     t.Device.Uart,
			Speed:   uint(t.Device.Baud),
			TimeOut: timeout,
		})
		t.handler.Connect()
		t.handler.SetCache(64)
	case models.MODBUSTCP_TESHU:
		//通信管理机,modbusTcp都可以用这套
		t.handler = ignoremodbus.NewHandler()
		t.handler.Init(dstate.ModbusDrv{
			Ip:       t.Device.SitesIp,
			Dst_port: int(t.Device.SitesPort),
			TimeOut:  timeout,
		})
		t.handler.Connect()
		if t.Device.MaxCache != 0 {
			t.handler.SetCache(t.Device.MaxCache) //最大为122,不可以超过
		} else {
			t.handler.SetCache(100) //最大为122,不可以超过
		}
	case models.PLC_XIMENZI_SNAP7:
		//西门子
		rack, _ := strconv.Atoi(t.Device.Rack)
		//某些有特殊需求的需要设置本地的地址  这个时候用uart代替参数传递
		localTSAP, _ := strconv.Atoi(t.Device.Uart)
		t.handler = usiemens.NewHandler()
		t.handler.Init(dstate.SiemensDrv{
			Ip:        t.Device.SitesIp,
			Dst_port:  int(t.Device.SitesPort),
			LocalTSAP: localTSAP,
			Rack:      rack,
			Slot:      int(t.Device.Slot),
		})
		t.handler.Connect()
		if t.Device.MaxCache != 0 {
			t.handler.SetCache(t.Device.MaxCache) //最大为122,不可以超过
		} else {
			t.handler.SetCache(32)
		}
	case models.RS485_DUNWEI_DEVICE:
		//有线的485总线
		t.handler = dunwei.NewHandler()
		t.handler.Init(dstate.ModbusDrv{
			Com:     t.Device.Uart,
			Speed:   uint(t.Device.Baud),
			TimeOut: timeout,
		})
		t.handler.Connect()
		if t.Device.MaxCache != 0 {
			t.handler.SetCache(t.Device.MaxCache) //最大为122,不可以超过
		} else {
			t.handler.SetCache(2)
		}
	default:
		return
	}
	//申请map数组
	// t.liveModbusId = make(map[string]bool)
	t.m.Lock()
	t.liveModbusId = make(map[string]models.LiveTable)
	t.m.Unlock()

	//保存到数据内容
	t.updatas()

	//一个线程专门去读数据
	go t.read()
	//一个线程等待写入数据
	go t.write()
}
