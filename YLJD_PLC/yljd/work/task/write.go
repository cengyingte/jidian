package task

import (
	"container/list"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"yljd/internal/noqM"
	"yljd/internal/protocol"
	"yljd/models"
	"yljd/pkg/logtool"
	"yljd/pkg/utilstool"
)

func (t *TaskInfo) write_do(pdata protocol.ControlInfos_t, runflag *int32) {

	defer atomic.StoreInt32(runflag, 0)

	// var save_flag bool = false
	// var memoryArea byte
	var memoryArea string
	var negation bool = false
	if t.Device.DeviceType == models.DeviceType_PLC_OMR_CJ2M {
		negation = true
	}
	if pdata.Count != 0 && pdata.ControlInfos != nil {
		device_userdata := t.Device.DeviceUserdata
		controlInfos_len := len(pdata.ControlInfos)
		registerTable_len := len(t.Device.RegisterTable)
		var regtable *models.RegisterTable
		var controlinfo *protocol.ControlInfo_t
		for i := 0; i < controlInfos_len; i++ {
			controlinfo = &pdata.ControlInfos[i]
			for j := 0; j < registerTable_len; j++ {
				regtable = &t.Device.RegisterTable[j]
				if regtable.RegisterLimit == models.Register_LIMIT_READ {
					//如果是只读寄存器,直接跳过写入
					continue
				}
				//判断是否是这个寄存器
				if controlinfo.RegUserdata == regtable.RegisterUserdata {
					/**这里判断设备是否在线**/
					device_modbus := fmt.Sprintf("%s_%s", regtable.DeviceUserdata, regtable.ModbusId)
					live_ok := GetLive_userdata_Modbus(device_modbus)
					if !live_ok && regtable.RegisterLimit != models.Register_LIMIT_WRITE {
						//假设设备不在线
						logtool.Handler.Info("device_modbus %s is not live,lost control", device_modbus)
						break
					}
					/**end**/
					//具体去执行操作
					if regtable.RegisterType == models.RegisterType_None {
						//未定义不执行
					} else if regtable.RegisterType == models.RegisterType_IODisc {
						memoryArea = regtable.RegName
						if regtable.RegisterBitNum == 0 {
							regtable.RegisterBitNum = 1
						}
						// dataBool, err := strconv.ParseBool(controlinfo.Exceptvalue)
						dataBool, err := utilstool.StrToBool(controlinfo.Exceptvalue, regtable.RegisterBitNum)
						if err == nil {
							err = t.handler.WriteBits(memoryArea, uint16(regtable.RegisterIndex), byte(regtable.RegisterBit), dataBool, regtable.ModbusId)
							logtool.Handler.Info(
								"device[%s] : reg[%s] write %s, value %s, dataBool :%+v WriteBits err : %v",
								device_userdata,
								controlinfo.RegUserdata,
								regtable.RegisterType,
								controlinfo.Exceptvalue,
								dataBool,
								err,
							)
						} else {
							logtool.Handler.Warn(
								"device[%s] : reg[%s] write %s err, value %s, parse err : %v",
								device_userdata,
								controlinfo.RegUserdata,
								regtable.RegisterType,
								controlinfo.Exceptvalue,
								err,
							)
						}
					} else if regtable.RegisterType == models.RegisterType_IOByte ||
						regtable.RegisterType == models.RegisterType_IOChar {
						memoryArea = regtable.RegName
						if regtable.RegisterNum < 1 {
							regtable.RegisterNum = 1
						}
						databytes, err := strconv.Atoi(controlinfo.Exceptvalue)
						if err == nil {
							err = t.handler.WriteBytes(memoryArea, uint16(regtable.RegisterIndex), []uint8{uint8(databytes)}, regtable.ModbusId)
							logtool.Handler.Info(
								"device[%s] : reg[%s] write %s, value %s, WriteBytes err : %v",
								device_userdata,
								controlinfo.RegUserdata,
								regtable.RegisterType,
								controlinfo.Exceptvalue,
								err,
							)
						} else {
							logtool.Handler.Warn(
								"device[%s] : reg[%s] write %s err, value %s, parse err : %v",
								device_userdata,
								controlinfo.RegUserdata,
								regtable.RegisterType,
								controlinfo.Exceptvalue,
								err,
							)
						}
					} else if regtable.RegisterType == models.RegisterType_IOWord ||
						regtable.RegisterType == models.RegisterType_IOShort {
						memoryArea = regtable.RegName
						if regtable.RegisterNum < 2 {
							regtable.RegisterNum = 2
						}
						// logtool.Handler.Info(
						// 	"device[%s] : reg[%s] write %s, value %s, WriteWords start",
						// 	device_userdata,
						// 	controlinfo.RegUserdata,
						// 	regtable.RegisterType,
						// 	controlinfo.Exceptvalue,
						// )
						databytes, err := strconv.Atoi(controlinfo.Exceptvalue)
						if err == nil {
							err = t.handler.WriteWords(memoryArea, uint16(regtable.RegisterIndex), []uint16{uint16(databytes)}, regtable.ModbusId)
							logtool.Handler.Info(
								"device[%s] : reg[%s] write %s, value %s, WriteWords err : %v",
								device_userdata,
								controlinfo.RegUserdata,
								regtable.RegisterType,
								controlinfo.Exceptvalue,
								err,
							)
						} else {
							logtool.Handler.Warn(
								"device[%s] : reg[%s] write %s err, value %s, parse err : %v",
								device_userdata,
								controlinfo.RegUserdata,
								regtable.RegisterType,
								controlinfo.Exceptvalue,
								err,
							)
						}
					} else if regtable.RegisterType == models.RegisterType_IODWord ||
						regtable.RegisterType == models.RegisterType_IOLong {
						memoryArea = regtable.RegName
						if regtable.RegisterNum < 4 {
							regtable.RegisterNum = 4
						}
						if strings.HasPrefix(regtable.PlatformUserdata, "C_") {
							//针对中电的设备DO进行延迟控制
							temp_registerIndex := uint16(regtable.RegisterIndex)
							// go func() {
							err := t.handler.WriteBits(memoryArea, temp_registerIndex, 0, []bool{true}, regtable.ModbusId)
							if err == nil {
								time.Sleep(time.Second * 3)
								err = t.handler.WriteBits(memoryArea, temp_registerIndex+1, 0, []bool{true}, regtable.ModbusId)
								if err == nil {
									logtool.Handler.Info(
										"device[%s] : reg[%s] zhongdian all write %s, value %s, WriteWords err : %v",
										device_userdata,
										controlinfo.RegUserdata,
										regtable.RegisterType,
										controlinfo.Exceptvalue,
										err,
									)
								} else {
									logtool.Handler.Warn(
										"device[%s] : reg[%s] zhongdian2 write %s err, value %s, parse err : %v",
										device_userdata,
										controlinfo.RegUserdata,
										regtable.RegisterType,
										controlinfo.Exceptvalue,
										err,
									)
								}
							} else {
								logtool.Handler.Warn(
									"device[%s] : reg[%s] zhongdian1 write %s err, value %s, parse err : %v",
									device_userdata,
									controlinfo.RegUserdata,
									regtable.RegisterType,
									controlinfo.Exceptvalue,
									err,
								)
							}
							// }()
						} else {
							//一般情况下走这个流程
							temp_negation := negation
							if regtable.Negation {
								temp_negation = !negation
							}
							databytes, err := utilstool.StrToUint16(controlinfo.Exceptvalue, regtable.RegisterNum/2, temp_negation)
							if err == nil {
								err = t.handler.WriteWords(memoryArea, uint16(regtable.RegisterIndex), databytes, regtable.ModbusId)
								logtool.Handler.Info(
									"device[%s] : reg[%s] write %s, value %s, WriteWords err : %v",
									device_userdata,
									controlinfo.RegUserdata,
									regtable.RegisterType,
									controlinfo.Exceptvalue,
									err,
								)
							} else {
								logtool.Handler.Warn(
									"device[%s] : reg[%s] write %s err, value %s, parse err : %v",
									device_userdata,
									controlinfo.RegUserdata,
									regtable.RegisterType,
									controlinfo.Exceptvalue,
									err,
								)
							}
						}

					} else if regtable.RegisterType == models.RegisterType_IOFloat {
						memoryArea = regtable.RegName
						temp_negation := negation
						if regtable.Negation {
							temp_negation = !negation
						}
						databytes, err := utilstool.StrFloatToUnit16s(controlinfo.Exceptvalue, temp_negation)
						if err == nil {
							err = t.handler.WriteWords(memoryArea, uint16(regtable.RegisterIndex), databytes, regtable.ModbusId)
							logtool.Handler.Info(
								"device[%s] : reg[%s] write %s, value %s, WriteWords err : %v",
								device_userdata,
								controlinfo.RegUserdata,
								regtable.RegisterType,
								controlinfo.Exceptvalue,
								err,
							)
						} else {
							logtool.Handler.Warn(
								"device[%s] : reg[%s] write %s err, value %s, parse err : %v",
								device_userdata,
								controlinfo.RegUserdata,
								regtable.RegisterType,
								controlinfo.Exceptvalue,
								err,
							)
						}
					} else if regtable.RegisterType == models.RegisterType_IOAnyByte {
						memoryArea = regtable.RegName
						temp_negation := negation
						if regtable.Negation {
							temp_negation = !negation
						}
						// exceptvalue, err := base64.StdEncoding.DecodeString(controlinfo.Exceptvalue)
						exceptvalue, err := hex.DecodeString(controlinfo.Exceptvalue)
						if err == nil {
							databytes := utilstool.ReverseByteArrayFull(exceptvalue, regtable.RegisterNum, temp_negation)
							err = t.handler.WriteBytes(memoryArea, uint16(regtable.RegisterIndex), databytes, regtable.ModbusId)
							logtool.Handler.Info(
								"device[%s] : reg[%s] write %s, value %s, WriteBytes err : %v",
								device_userdata,
								controlinfo.RegUserdata,
								regtable.RegisterType,
								controlinfo.Exceptvalue,
								err,
							)
						} else {
							logtool.Handler.Warn(
								"device[%s] : reg[%s] write %s err, value %s, parse err : %v",
								device_userdata,
								controlinfo.RegUserdata,
								regtable.RegisterType,
								controlinfo.Exceptvalue,
								err,
							)
						}
					}

					break
				}
				if j+1 == registerTable_len {
					//未找到寄存器
					logtool.Handler.Warn(
						"device[%s] : reg[%s] can not found, value %s",
						device_userdata,
						controlinfo.RegUserdata,
						controlinfo.Exceptvalue,
					)
				}
			}
		}
	}
}

// 设备user 寄存器的地址 要修改的值
func (t *TaskInfo) write() {
	if t.handler == nil {
		logtool.Handler.Warn("%s handler is err,write err", t.Device.DeviceUserdata)
		return
	}
	device_userdata := t.Device.DeviceUserdata
	logtool.Handler.Info("device_userdata[%s] start write", device_userdata)
	//启动一个线程去接收
	ch := noqM.GetChanStr(device_userdata)
	defer noqM.DelChanStr(device_userdata, ch)

	//缓存队列
	cache_list := list.New()

	//心跳队列
	sendDuration := time.Microsecond * 100
	sendDelay := time.NewTimer(sendDuration)
	defer sendDelay.Stop()

	var runflag int32 = 0
	for {
		select {
		case v, ok := <-ch:
			if ok {
				//通知事件已经接收到
				v.Result <- nil
				if pdata, ok := v.Obj.(protocol.ControlInfos_t); ok {
					if pdata.Priority == -1 {
						//优先级最高
						cache_list.PushFront(v.Obj)
					} else {
						cache_list.PushBack(v.Obj)
					}
				}
			}
		case <-sendDelay.C:
			now_runflag := atomic.LoadInt32(&runflag)
			if now_runflag == 0 {
				//如果没有锁住
				e := cache_list.Front()
				if e != nil {
					if pdata, ok := e.Value.(protocol.ControlInfos_t); ok {
						logtool.Handler.Info("write rec : %+v", pdata)
						atomic.StoreInt32(&runflag, 1)
						go t.write_do(pdata, &runflag)
						cache_list.Remove(e)
					} else {
						//值类型错误直接删除
						cache_list.Remove(e)
					}
				}
			}
			//执行
			sendDelay.Reset(sendDuration)
		}
	}

	// for {
	// 	select {
	// 	case v, ok := <-ch:
	// 		if ok {
	// 			//通知事件已经接收到
	// 			v.Result <- nil
	// 			beego.Info("write rec : ", v.Obj)
	// 			//去实际操作
	// 			if pdata, ok := v.Obj.(protocol.ControlInfos_t); ok {
	// 				t.write_do(&pdata)
	// 			}
	// 		}
	// 	}
	// }
}
