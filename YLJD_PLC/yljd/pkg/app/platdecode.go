package app

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"time"
	"yljd/internal/protocol"
	"yljd/models"
	"yljd/pkg/globe"
	"yljd/pkg/logtool"
	"yljd/pkg/upgrade"
	"yljd/pkg/utilstool"
)

func platDecode(platdata []byte) {
	// fmt.Printf("platDecode : %+v\n", string(platdata))
	msgPack, err := globe.DecodeMessagePack([]byte(platdata))
	// var msgPack globe.MsgPack
	// err := json.Unmarshal([]byte(platdata), &msgPack)
	if err != nil {
		// fmt.Println("platDecode decode err")
		logtool.Handler.Info("platDecode [ %s ] err : %v", string(platdata), err)
		return
	}
	var msgRspData globe.MsgRspData = globe.MsgRspData{
		Code: 0,
		Msg:  "success",
	}
	nowTime := time.Now()
	if msgPack.MsgType == globe.MSG_TIME_RESP {
		//时间的应答
		sysTime([]byte(msgPack.Data))
		return
	} else if msgPack.MsgType == globe.MSG_CTRL {
		//这里打开md5校验
		// if msgPack.Sign != globe.MD5String(fmt.Sprintf("%s%s", msgPack.SerialId, msgPack.Data)) {
		// 	// fmt.Println("platDecode sign err")
		// 	msgRspData.Code = 20400
		// 	msgRspData.Msg = "sign err"
		// 	toplat(globe.RspMessagePack(msgPack.SerialId, nowTime, globe.MSG_CTRL_RESP, &msgRspData).ToBytes())
		// 	return
		// }
		//end
		var commandType protocol.CmdTypeReq
		err := protocol.DecodeCmd([]byte(msgPack.Data), &commandType)
		if err == nil {
			switch commandType.CmdType {
			case protocol.CMD_GET_STATE:
				var getStateReq protocol.GetStateReq
				err = protocol.DecodeCmd([]byte(msgPack.Data), &getStateReq)
				if err == nil {
					//go toplat(globe.ReqMessagePack(time.Now(), globe.MSG_ALARM, getcon(getStateReq.Id)).ToBytes())
				}
			case protocol.CMD_SET_STATE:
				// //用电安全设备控制命令
				// var setStateReq protocol.SetStateReq
				// err = protocol.DecodeCmd([]byte(msgPack.Data), &setStateReq)
				// if err == nil {
				// 	do_CMD_SET_STATE(&setStateReq)
				// }
				// jputout, _ := json.MarshalIndent(setStateReq, "", " ")
				// logtool.Handler.Info("CMD_SET_STATE \n%s", string(jputout))
			case protocol.CMD_REBOOT:
				logtool.Handler.Info("CMD_REBOOT")
				go func() {
					time.Sleep(time.Second * 2)
					os.Exit(0)
				}()
			case protocol.CMD_UPGRADE:
				var upgradeReq protocol.UpgradeReq
				err = protocol.DecodeCmd([]byte(msgPack.Data), &upgradeReq)
				if err == nil {
					go upgrade.UpgradeTask(&upgradeReq)
				}
				logtool.Handler.Info("CMD_UPGRADE %+v", upgradeReq)
			case protocol.CMD_GETINFO:
				var versioninfo models.VersionInfo
				versioninfo.Read()
				var platfromInfo models.PlatfromInfo
				platfromInfo.Read()
				var lanInfo models.LanInfo
				lanInfo.Read()
				var deviceInfo models.DeviceInfo
				deviceInfo.Read()
				info := protocol.GetParaRsp{
					Code:         models.SUCCSE,
					VersionInfo:  string(models.ToBytes(versioninfo)),
					PlatfromInfo: string(models.ToBytes(platfromInfo)),
					LanInfo:      string(models.ToBytes(lanInfo)),
					DeviceInfo:   string(models.ToBytes(deviceInfo)),
				}
				go toplat(globe.ReqMessagePack(nowTime, globe.MSG_ALARM, info).ToBytes())
			case protocol.CMD_SETINFO:
				var info protocol.SetParaReq
				err := json.Unmarshal([]byte(msgPack.Data), &info)
				if err == nil {
					fmt.Println("CMD_SETINFO : ", info)
					if info.PlatfromInfo != "" {
						var platfromInfo models.PlatfromInfo
						err = json.Unmarshal([]byte(info.PlatfromInfo), &platfromInfo)
						if err == nil {
							platfromInfo.Change()
						}
					}
					if info.LanInfo != "" {
						var lanInfo models.LanInfo
						err = json.Unmarshal([]byte(info.LanInfo), &lanInfo)
						if err == nil {
							lanInfo.Change()
						}
					}
				}
			default:
				msgRspData.Code = 20401
				msgRspData.Msg = "cmdType not found"
				toplat(globe.RspMessagePack(msgPack.SerialId, nowTime, globe.MSG_CTRL_RESP, &msgRspData).ToBytes())
				logtool.Handler.Info("cmdType %d not found", commandType.CmdType)
				return
			}
		}
		toplat(globe.RspMessagePack(msgPack.SerialId, nowTime, globe.MSG_CTRL_RESP, &msgRspData).ToBytes())
	}

}

func sysTime(data []byte) {
	messageDataglobe, err := globe.DecodeMessageData(data)
	if err == nil {
		var u globe.HeartbeatRsp
		err = json.Unmarshal([]byte(messageDataglobe.Text), &u)
		if err == nil {
			logtool.Handler.Info("sysTime %+v", u.TimeStr)
			//超过3s的延迟，重新写时间
			p_time, err := time.ParseInLocation("2006-01-02 15:04:05", u.TimeStr, time.Local)
			if err == nil {
				if math.Abs(float64(utilstool.GetExpendTime(p_time))) > 3000 {
					//同步系统时间
					// runParas := fmt.Sprintf(`date "%s" && hwclock -w`, u.TimeStr)
					// gproc.ShellExec(runParas)
				}
			}
		}
	}
}
