package task

import (
	"math"
	"time"
	"yljd/models"
	"yljd/pkg/logtool"
	"yljd/pkg/utilstool"
)

func (t *TaskInfo) updatas() {
	Set(t.Device.DeviceUserdata, *t)
}

// func (t *TaskInfo) upNodes() {
// 	t.m.Lock()
// 	defer t.m.Unlock()

// 	nodes, err := models.GetNodesByDeviceUser(t.DeviceInfo.Device.DeviceUserdata)
// 	if err == nil {
// 		for _, node := range nodes {
// 			t.Nodes[node.NodeUserdata] = protocol.NodeInfo{
// 				Node:  &node,                                                     //节点信息赋值
// 				Count: int(models.GetRegisterCountByNodeUser(node.NodeUserdata)), //获取个数
// 			}
// 		}
// 	}
// }

func (t *TaskInfo) readwork() {
	// for k, node := range t.Nodes {
	// 	models.GetRegisterCountByNodeUser(k)
	// }
	if t.Device.RegisterTable == nil {
		return
	}
	if len(t.Device.RegisterTable) <= 0 {
		return
	}
	var save_flag bool = false
	// var memoryArea byte
	var memoryArea string
	var timeoutFlag bool = false
	var negation bool = false

	// var rs485_id uint8 = 0
	var rs485_id string = ""
	var rs485_lost bool = false

	if t.Device.DeviceType == models.DeviceType_PLC_OMR_CJ2M {
		negation = true
	}
	//清除缓存区
	t.handler.ReloadCache()
	starttime := time.Now()
	for i := 0; i < len(t.Device.RegisterTable); i++ {
		regtable := &t.Device.RegisterTable[i]
		//去掉多余的数据,防止内存过大 by xqm20230617
		if regtable.RegisterDescription != "" {
			regtable.RegisterDescription = ""
			save_flag = true
		}
		//end
		if !regtable.Enable {
			continue
		}
		// if t.Device.DeviceType != models.DeviceType_PLC_OMR_CJ2M {
		// 	fmt.Printf(" reg : %+v\n", regtable)
		// }
		//这里判断是否是485模式下,如果出现第一次通信失败,后面都不在尝试
		// if t.Device.DeviceType == models.RS485_DEVICE && regtable.ModbusId != 0 {
		if regtable.ModbusId != "" {
			if rs485_lost && rs485_id == regtable.ModbusId {
				//每个ID根据第一次查询为准,如果第一次查询失败了,那么就当这个ID已经断线
				//logtool.Handler.Warn("t.Device %s,modbus %s,regtable.ModbusId %s, lost %v", t.Device.DeviceUserdata, rs485_id, regtable.ModbusId, rs485_lost)
				continue
			}
		}
		//20240829 写操作不进行循环
		if regtable.RegisterLimit == models.Register_LIMIT_WRITE {
			continue
		}
		//假设有设置读取的周期
		if regtable.RegisterCycle != 0 {
			if regtable.LastReadTime.Add(time.Duration(regtable.RegisterCycle) * time.Millisecond).After(starttime) {
				//还未到达读取的间隔
				continue
			}
		}
		rs485_id = regtable.ModbusId

		if regtable.RegisterLimit == models.Register_LIMIT_READ || regtable.RegisterLimit == models.Register_LIMIT_READ_AND_WRITE {
			//读写才进行读写
			if regtable.RegisterType == models.RegisterType_None {
				//未定义不执行
			} else if regtable.RegisterType == models.RegisterType_IODisc {
				//按位
				memoryArea = regtable.RegName
				if regtable.RegisterBitNum == 0 {
					regtable.RegisterBitNum = 1
				}
				dataBools, err := t.handler.ReadBits(memoryArea, uint16(regtable.RegisterIndex), byte(regtable.RegisterBit), uint16(regtable.RegisterBitNum), regtable.ModbusId)
				if err == nil && len(dataBools) >= regtable.RegisterBitNum {
					dataInt := utilstool.BoolToInt(dataBools)
					if dataInt != regtable.DataInt {
						regtable.DataInt = dataInt
						save_flag = true
						regtable.UpRegisterPara("data_int", regtable.DataInt)
						// logtool.Handler.Info("%s value to %d", regtable.RegisterUserdata, regtable.DataInt)
					}
					// fmt.Println("read ok err : ", err)
				}
				//  else {
				// 	fmt.Println("err : ", err)
				// }
				if err == nil {
					timeoutFlag = true
					rs485_lost = false
					//logtool.Handler.Info("ReadBits %s is live", rs485_id)
				} else {
					rs485_lost = true
					logtool.Handler.Info("ReadBits %s is lost RegisterUserdata %s err %v", rs485_id, regtable.RegisterUserdata, err)
				}
				// if t.Device.DeviceType != models.DeviceType_PLC_OMR_CJ2M {
				// 	fmt.Printf(" err : %+v\n", err)
				// }
			} else if regtable.RegisterType == models.RegisterType_IOByte || regtable.RegisterType == models.RegisterType_IOChar {
				memoryArea = regtable.RegName
				if regtable.RegisterNum < 1 {
					regtable.RegisterNum = 1
				}
				dataInts, err := t.handler.ReadBytes(memoryArea, uint16(regtable.RegisterIndex), uint16(regtable.RegisterNum), regtable.ModbusId)
				if err == nil && len(dataInts) >= (regtable.RegisterNum) {
					dataInt := int(dataInts[0])
					if dataInt != regtable.DataInt {
						regtable.DataInt = dataInt
						save_flag = true
						regtable.UpRegisterPara("data_int", regtable.DataInt)
					}
				}
				if err == nil {
					timeoutFlag = true
					rs485_lost = false
					//logtool.Handler.Info("ReadBytes %s is live", rs485_id)
				} else {
					rs485_lost = true
					logtool.Handler.Info("ReadBytes %s is lost RegisterUserdata %s", rs485_id, regtable.RegisterUserdata)
				}
			} else if regtable.RegisterType == models.RegisterType_IOWord || regtable.RegisterType == models.RegisterType_IOShort {

				memoryArea = regtable.RegName
				if regtable.RegisterNum < 2 {
					regtable.RegisterNum = 2
				}
				dataInts, err := t.handler.ReadWords(memoryArea, uint16(regtable.RegisterIndex), uint16(regtable.RegisterNum/2), regtable.ModbusId)
				if err == nil && len(dataInts) >= (regtable.RegisterNum/2) {
					dataInt := int(dataInts[0])
					if dataInt != regtable.DataInt {
						regtable.DataInt = dataInt
						save_flag = true
						regtable.UpRegisterPara("data_int", regtable.DataInt)
					}
				}
				if err == nil {
					timeoutFlag = true
					rs485_lost = false
				} else {
					rs485_lost = true
					logtool.Handler.Info("ReadWords %s is lost RegisterUserdata %s", rs485_id, regtable.RegisterUserdata)
				}
			} else if regtable.RegisterType == models.RegisterType_IODWord || regtable.RegisterType == models.RegisterType_IOLong {

				memoryArea = regtable.RegName
				if regtable.RegisterNum < 4 {
					regtable.RegisterNum = 4
				}
				dataInts, err := t.handler.ReadWords(memoryArea, uint16(regtable.RegisterIndex), uint16(regtable.RegisterNum/2), regtable.ModbusId)
				if err == nil && len(dataInts) >= (regtable.RegisterNum/2) {
					temp_negation := negation
					if regtable.Negation {
						temp_negation = !negation
					}
					dataInt := int(utilstool.Uint16ToInt(dataInts, temp_negation))
					if dataInt != regtable.DataInt {
						regtable.DataInt = dataInt
						save_flag = true
						regtable.UpRegisterPara("data_int", regtable.DataInt)
					}
				}
				if err == nil {
					timeoutFlag = true
					rs485_lost = false
					//logtool.Handler.Info("ReadWords %s is live", rs485_id)
				} else {
					rs485_lost = true
					logtool.Handler.Info("ReadWords %s is lost RegisterUserdata %s", rs485_id, regtable.RegisterUserdata)
				}
			} else if regtable.RegisterType == models.RegisterType_IOFloat {

				memoryArea = regtable.RegName
				if regtable.RegisterNum < 4 {
					regtable.RegisterNum = 4
				}
				dataFloat32s, err := t.handler.ReadWords(memoryArea, uint16(regtable.RegisterIndex), uint16(regtable.RegisterNum/2), regtable.ModbusId)
				if err == nil && len(dataFloat32s) >= (regtable.RegisterNum/2) {
					temp_negation := negation
					if regtable.Negation {
						temp_negation = !negation
					}
					dataFloat32 := utilstool.Uint16ToFloat32(dataFloat32s, temp_negation)
					var changeRange float64 = 1
					if dataFloat32 < -50 || regtable.Datafloat32 < -50 {
						changeRange = 0.8
					} else if dataFloat32 < -38 || regtable.Datafloat32 < -38 {
						changeRange = 0.5
					} else if dataFloat32 < -20 || regtable.Datafloat32 < -20 {
						changeRange = 0.3
					} else if dataFloat32 < 10 || regtable.Datafloat32 < 10 {
						changeRange = 0.01
					} else if dataFloat32 < 20 || regtable.Datafloat32 < 20 {
						changeRange = 0.3
					} else if dataFloat32 < 38 || regtable.Datafloat32 < 38 {
						changeRange = 0.5
					} else if dataFloat32 < 50 || regtable.Datafloat32 < 50 {
						changeRange = 0.8
					}
					// if dataFloat32 != regtable.Datafloat32 {
					if math.Abs(float64(dataFloat32-regtable.Datafloat32)) >= changeRange {
						// if math.Abs(float64(dataFloat32-regtable.Datafloat32)) >= 0.05 {
						// if math.Abs(float64(dataFloat32-regtable.Datafloat32)) >= 0.5 {
						// if math.Abs(float64(dataFloat32-regtable.Datafloat32)) >= 0.1 {
						regtable.Datafloat32 = dataFloat32
						save_flag = true
						regtable.UpRegisterPara("datafloat32", dataFloat32)
					}
					// fmt.Printf("read float err %v : %f\n", err, dataFloat32)
				}
				// fmt.Println("read float : ", err)
				if err == nil {
					timeoutFlag = true
					rs485_lost = false
					//logtool.Handler.Info("ReadWords %s is live", rs485_id)
				} else {
					rs485_lost = true
					logtool.Handler.Info("ReadWords %s is lost RegisterUserdata %s", rs485_id, regtable.RegisterUserdata)
				}
				// if t.Device.DeviceType != models.DeviceType_PLC_OMR_CJ2M {
				// 	fmt.Printf(" err : %+v\n", err)
				// }
			}

		} else {
			continue
		}

		//赋值
		// if modbuslive, ok := t.liveModbusId[(rs485_id)]; !ok || modbuslive != (!rs485_lost) {
		t.m.RLock()
		modbuslive, ok := t.liveModbusId[(rs485_id)]
		t.m.RUnlock()
		if !ok || modbuslive.Live != (!rs485_lost) || !rs485_lost && modbuslive.LostNum != 0 {
			if !ok {
				// t.liveModbusId[(rs485_id)] = false
				// t.m.Lock()
				// t.liveModbusId[(rs485_id)] = models.LiveTable{Live: false, LostNum: 3}
				// t.m.Unlock()
				// logtool.Handler.Info("%s modbusid %s found %v change %v", t.Device.DeviceUserdata, rs485_id, ok, false)
				t.m.Lock()
				t.liveModbusId[(rs485_id)] = models.LiveTable{Live: !rs485_lost, LostNum: 3}
				t.m.Unlock()
				logtool.Handler.Info("%s modbusid %s found %v change %v", t.Device.DeviceUserdata, rs485_id, ok, !rs485_lost)
			} else {
				if modbuslive.Live != (!rs485_lost) {
					// t.liveModbusId[(rs485_id)] = !rs485_lost
					if !rs485_lost {
						//在线
						modbuslive.LostNum = 0
						modbuslive.Live = !rs485_lost
						logtool.Handler.Info("%s modbusid %s found %v change %v", t.Device.DeviceUserdata, rs485_id, ok, !rs485_lost)
					} else {
						modbuslive.LostNum++
						if modbuslive.LostNum > 3 {
							modbuslive.Live = !rs485_lost
							logtool.Handler.Info("%s modbusid %s found %v change %v", t.Device.DeviceUserdata, rs485_id, ok, !rs485_lost)
						} else {
							logtool.Handler.Info("%s modbusid %s found %v want change %v,count %d", t.Device.DeviceUserdata, rs485_id, ok, !rs485_lost, modbuslive.LostNum)
						}
					}
					t.m.Lock()
					t.liveModbusId[(rs485_id)] = modbuslive
					t.m.Unlock()
					// logtool.Handler.Info("%s modbusid %s found %v change %v", t.Device.DeviceUserdata, rs485_id, ok, !rs485_lost)
				} else if !rs485_lost && modbuslive.LostNum != 0 {
					modbuslive.LostNum = 0
					t.m.Lock()
					t.liveModbusId[(rs485_id)] = modbuslive
					t.m.Unlock()
					logtool.Handler.Info("%s modbusid %s found %v change %v, reload count", t.Device.DeviceUserdata, rs485_id, ok, !rs485_lost)
				}
			}
			// logtool.Handler.Info("%s modbusid %s found %v change %v", t.Device.DeviceUserdata, rs485_id, ok, !rs485_lost)
			save_flag = true
		}
		if regtable.RegisterCycle != 0 && !rs485_lost {
			//如果有设置读取周期，更新数据,要刷新最后的时间
			// regtable.LastReadTime = starttime
			regtable.LastReadTime = time.Now()
			save_flag = true
		}
	}
	// logtool.Handler.Info("%s modbus : %+v", t.Device.DeviceUserdata, t.liveModbusId)
	//logtool.Handler.Info("%s len : %d", t.Device.DeviceUserdata, len(t.Device.RegisterTable))
	//存活状态确认
	if len(t.Device.RegisterTable) != 0 {
		if timeoutFlag {
			// logtool.Handler.Info("%s is live", t.Device.DeviceUserdata)
			if !t.Live {
				t.Live = true
				save_flag = true
				logtool.Handler.Info("%s is live", t.Device.DeviceUserdata)
			}
		} else {
			// logtool.Handler.Info("%s is not live", t.Device.DeviceUserdata)
			if t.Live {
				t.Live = false
				save_flag = true
				logtool.Handler.Info("%s is not live", t.Device.DeviceUserdata)
			}
		}
	}
	if save_flag {
		//自动保存
		t.updatas()
	}

}

func (t *TaskInfo) read() {

	if t.handler == nil {
		logtool.Handler.Warn("%s handler is err,read err", t.Device.DeviceUserdata)
		return
	}
	// //读取所有的节点信息
	// t.upNodes()
	logtool.Handler.Info("device_userdata[%s] start read", t.Device.DeviceUserdata)

	// readInterval := time.Second * 5
	readInterval := time.Second * 1
	readTimer := time.NewTimer(time.Second)
	defer readTimer.Stop()

	for {
		select {
		case <-readTimer.C:
			// now := time.Now()
			// logtool.Handler.Info("device_userdata[%s] start read %v", t.Device.DeviceUserdata, now)
			//时间设置
			t.readwork()
			// logtool.Handler.Info("device_userdata[%s] start read end %v, live %v", t.Device.DeviceUserdata, time.Since(now).Seconds(), t.Live)
			if !t.Live {
				readTimer.Reset(readInterval * 5)
			} else {
				readTimer.Reset(readInterval)
			}
		}
	}
}
