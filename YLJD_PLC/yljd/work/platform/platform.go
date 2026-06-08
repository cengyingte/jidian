package platform

import (
	"fmt"
	"strconv"
	"yljd/internal/mplatform"
	"yljd/internal/noqM"
	"yljd/internal/protocol"
	"yljd/models"
	"yljd/pkg/globe"
	"yljd/pkg/logtool"
)

func Run() {
	plat_chan := noqM.GetChan(noqM.PLATFORM_RECEIVE)
	defer noqM.DelChan(noqM.PLATFORM_RECEIVE, plat_chan)
	for {
		value, ok := <-plat_chan
		if ok {
			value.Result <- nil
			if s, ok := value.Obj.([]byte); ok {
				var u protocol.NodeCon
				if err := protocol.DecodeCmd(s, &u); err == nil {
					//去执行控制
					//u.NodeUserdata
					if u.CmdType == protocol.D_Node_Download {
						logtool.Handler.Info("deviceId %s control : %+v", u.NodeUserdata, u)
						for i := 0; i < len(u.RegCons); i++ {
							regcon := &u.RegCons[i]
							//regcon.RegLable
							reg, err := models.GetRegisterByNodeUserAndPlatform(u.NodeUserdata, regcon.RegLable)
							if err == nil {
								var regValue string = regcon.RegValue
								// 值类型转换
								// platform, err := models.GetPlatformByUser(reg.PlatformUserdata, false)
								// if err == nil {
								platform := mplatform.GetPlatformByUser(reg.PlatformUserdata)
								if platform != nil {
									var u map[string]string
									err = protocol.DecodeCmd([]byte(platform.MapOneToOne), &u)
									if err == nil {
										for k, v := range u {
											if v == regValue {
												regValue = k
												break
											}
										}
									}
									if platform.Factor > 0 && platform.Factor != 1 {
										//这里做数值换算
										// platform.Factor = regValue / platform.Factor
										if reg.DataType == models.RegDataType_FLOAT {
											regValue_float, err_float := strconv.ParseFloat(regValue, 64)
											if err_float == nil {
												regValue = fmt.Sprintf("%f", (regValue_float)/float64(platform.Factor))
											}
										} else if reg.DataType == models.RegDataType_BYTE ||
											reg.DataType == models.RegDataType_SHORT {
											regValue_float, err_float := strconv.ParseFloat(regValue, 64)
											if err_float == nil {
												regValue = fmt.Sprintf("%d", int((regValue_float)/float64(platform.Factor)))
											}
										}
									}
								}
								noqM.PubMsgStr(
									reg.DeviceUserdata,
									protocol.ControlInfos_t{
										Count: 1,
										ControlInfos: []protocol.ControlInfo_t{
											{
												RegUserdata: reg.RegisterUserdata,
												// Exceptvalue: regcon.RegValue,
												Exceptvalue: regValue,
											},
										},
									})
								logtool.Handler.Info("deviceId %s control : %s ,end", u.NodeUserdata, u.SerialId)
							} else {
								logtool.Handler.Warn("deviceId[%s] reg_lable[%s] get db err: %v", u.NodeUserdata, regcon.RegLable, err)
							}
						}

					}
					if u.CmdType != protocol.D_Node_Rsp {
						var p protocol.NodeRsp
						//组包成平台需要的数据
						p.SerialId = u.SerialId
						p.CmdType = protocol.D_Node_Rsp
						p.ClientId = globe.GetImei()
						p.Message = "ok"
						data, err := protocol.EncodeCmd(p)
						if err == nil {
							noqM.PubMsg(noqM.PLATFORM_SEND, data)
						}
						logtool.Handler.Info("control : %+v", string(s))
					}
				} else {
					logtool.Handler.Warn("%s is decode err: %v", string(s), err)
				}
			}
		}
	}
}
