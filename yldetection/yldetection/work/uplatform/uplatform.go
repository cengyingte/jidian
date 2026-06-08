package uplatform

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
	"yldetection/internal/noqM"
	"yldetection/user/globe"
	"yldetection/user/protocol"
	subcontractupload "yldetection/user/subcontractUpload"
	"yldetection/work/autocreat"

	"yldetection/work/gps"

	"gitee.com/wulalade/hwpack/loglog"
	"gitee.com/wulalade/hwpack/utils"
	uuid "github.com/satori/go.uuid"
)

var mu sync.Mutex

func Run() {

	/***********不需要GPS的话屏蔽这里**********/
	go func() {
		var nodeCon_GPS protocol.NodeCon_GPS
		nodeCon_GPS.SerialId = uuid.Must(uuid.NewV4()).String()
		nodeCon_GPS.CmdType = protocol.D_Node_GPS
		nodeCon_GPS.ClientId = globe.GetMqttClientId()
		nodeCon_GPS.ProductId = globe.GetProductId()
		nodeCon_GPS.Live = "on"
		nodeCon_GPS.Current = 1
		for {
			time.Sleep(time.Second * 5)
			gga := gps.GetGGA()
			rmc := gps.GetRMC()
			loglog.Handler.Info("now gps = longitude : %.6f,latitude : %.6f,speed : %3.2fkm/h",
				gga.Longitude, gga.Latitude, rmc.Speed*1.852)
			gga_l := gps.GetGGALast()
			loglog.Handler.Info("last gps = longitude : %.6f,latitude : %.6f",
				gga_l.Longitude, gga_l.Latitude)
			notTime := time.Now()
			nodeCon_GPS.Time = notTime.Format("2006-01-02") + fmt.Sprintf(" %02d:%02d:%02d", notTime.Hour(), notTime.Minute(), notTime.Second())
			nodeCon_GPS.Latitude = gga.Latitude
			nodeCon_GPS.Longitude = gga.Longitude
			nodeCon_GPS.Altitude = gga.Altitude
			nodeCon_GPS.Speed = rmc.Speed * 1.852 * 10
			nodeCon_GPS.FixQuality = gga.FixQuality
			nodeCon_GPS.NumSatellites = gga.NumSatellites
			nodeCon_GPS.HDOP = gga.HDOP
			nodeCon_GPS.Separation = gga.Separation
			nodeCon_GPS.DGPSAge = gga.DGPSAge
			nodeCon_GPS.DGPSId = gga.DGPSId
			p_bytes, err := json.Marshal(nodeCon_GPS)
			if err == nil {
				noqM.PubMsg(noqM.PLATFORM_SEND, p_bytes)
			}
		}
	}()
	/******************end****************/

	go func() {

		for {
			time.Sleep(time.Second * 60)
			var heart protocol.NodeBase
			//组包成平台需要的数据
			heart.SerialId = uuid.Must(uuid.NewV4()).String()
			heart.CmdType = protocol.D_Node_Heart
			heart.ClientId = globe.GetMqttClientId()
			heart.ProductId = globe.GetProductId()
			heart.Live = "on"
			data, err := protocol.EncodeCmd(heart)
			if err == nil {
				noqM.PubMsg(noqM.PLATFORM_SEND, data)
			}

			// gps
			// var nodeCon_GPS protocol.NodeCon_GPS
			// nodeCon_GPS.SerialId = uuid.Must(uuid.NewV4()).String()
			// nodeCon_GPS.CmdType = protocol.D_Node_GPS
			// nodeCon_GPS.ClientId = platInfo.Mqtt_clientId
			// nodeCon_GPS.ProductId = protocol.D_ProductId
			// nodeCon_GPS.Live = "on"
			// nodeCon_GPS.Current = 1
			// notTime := time.Now()
			// nodeCon_GPS.Time = notTime.Format("2006-01-02") + fmt.Sprintf(" %02d:%02d:%02d", notTime.Hour(), notTime.Minute(), notTime.Second())
			// nodeCon_GPS.DeviceId = "test"
			// data1, err := protocol.EncodeCmd(nodeCon_GPS)
			// if err == nil {
			// 	noqM.PubMsg(noqM.PLATFORM_SEND, data1)
			// }
		}
	}()

	//启动先删除 add by xqm 20250618
	os.RemoveAll(utils.GetWorkPath() + "/etc/temp/")
	os.RemoveAll(utils.GetWorkPath() + "/etc/mp4/")
	//end

	plat_chan := noqM.GetChan(noqM.PLATFORM_RECEIVE)
	defer noqM.DelChan(noqM.PLATFORM_RECEIVE, plat_chan)
	for {
		value, ok := <-plat_chan
		if ok {
			value.Result <- nil
			if s, ok := value.Obj.([]byte); ok {
				loglog.Handler.Info("rec : %v", string(s))
				var u protocol.NodeBase
				if err := protocol.DecodeCmd(s, &u); err == nil {
					if u.CmdType == protocol.D_Node_MP4 {
						var p_mp4 protocol.NodeGetMp4
						if err := protocol.DecodeCmd(s, &p_mp4); err == nil {
							//todo:
							// go autocreat.CreatMp4(p_mp4, utils.GetWorkPath()+"/etc/temp/")
							go func() {
								//增加锁,不然会导致程序崩溃
								mu.Lock()

								err, out_fullname, out_name := autocreat.CreatMp4(p_mp4, utils.GetWorkPath()+"/etc/temp/")
								if err == nil {
									// err = subcontractupload.Push2Fujian(p_mp4.Url, out_fullname, "", out_name, out_name, out_name, "")
									// err = subcontractupload.Push2Fujian(p_mp4.Url, out_fullname, p_mp4.TaskId, out_name, out_name, out_name, "")
									var msg string
									if strings.HasPrefix(p_mp4.Url, "http") {
										err = subcontractupload.Push2Fujian(p_mp4.Url, out_fullname, p_mp4.TaskId, out_name, out_name, out_name, "")
									} else {
										err, msg = subcontractupload.PutOss(p_mp4.Stream, p_mp4.Url, out_fullname, p_mp4.TaskId, out_name, out_name, out_name, "")
									}
									loglog.Handler.Info("推送附件服务 out_fullname[%s],out_name[%s] err: %v", out_fullname, out_name, err)

									//组包成平台需要的数据
									var p protocol.NodeGetMp4Rsp
									p.SerialId = uuid.Must(uuid.NewV4()).String()
									p.CmdType = protocol.D_Node_MP4_RSP
									p.ClientId = globe.GetMqttClientId()
									p.ProductId = globe.GetProductId()
									p.Live = "on"
									if err == nil {
										// p.Message = "ok"
										p.Message = msg
									} else {
										// p.Message = err.Error()
										p.ErrMessage = err.Error()
									}
									p.TaskId = p_mp4.TaskId
									p.DeviceId = u.DeviceId
									p.Stream = p_mp4.Stream
									data, err := protocol.EncodeCmd(p)
									if err == nil {
										noqM.PubMsg(noqM.PLATFORM_SEND, data)
									}
									//上传完成后删除文件
									err = os.Remove(out_fullname)
									if err != nil {
										loglog.Handler.Info("Remove out_fullname[%s],err: %v", out_fullname, err)
									}
								} else {
									loglog.Handler.Info("CreatMp4 out_fullname[%s],out_name[%s] err: %v", out_fullname, out_name, err)
								}

								mu.Unlock()
							}()
						}
					} else if u.CmdType == protocol.D_Node_AI_START {
						var p_aicontrol protocol.NodeAiControl
						if err := protocol.DecodeCmd(s, &p_aicontrol); err == nil {
							go AiStart(p_aicontrol)
						}
					} else if u.CmdType == protocol.D_Node_AI_STOP {
						var p_aicontrol protocol.NodeAiControl
						if err := protocol.DecodeCmd(s, &p_aicontrol); err == nil {
							go AiStop(p_aicontrol)
						}
					} else if u.CmdType == protocol.D_Node_AI_MODEL_REQ {
						var p_aimodel protocol.NodeAiModel
						if err := protocol.DecodeCmd(s, &p_aimodel); err == nil {
							go AiModelDown(p_aimodel)
						}
					} else if u.CmdType == protocol.D_Node_CLOUD_MODEL_REQ {
						var p_aicontrol protocol.NodeAiControl
						if err := protocol.DecodeCmd(s, &p_aicontrol); err == nil {
							go AiModelCloud(p_aicontrol)
						} else {
							loglog.Handler.Warn("rec decode err %v", err)
						}
					}
					if u.CmdType != protocol.D_Node_Rsp {
						var p protocol.NodeRsp
						//组包成平台需要的数据
						p.SerialId = u.SerialId
						p.CmdType = protocol.D_Node_Rsp
						p.ClientId = globe.GetMqttClientId()
						p.ProductId = globe.GetProductId()
						p.Message = "ok"
						p.Live = "on"
						p.DeviceId = u.DeviceId
						data, err := protocol.EncodeCmd(p)
						if err == nil {
							noqM.PubMsg(noqM.PLATFORM_SEND, data)
						}
						loglog.Handler.Info("rec : %+v", string(s))
					}
				}
			}
		}
	}
}
