package gb28181

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"yldetection/models"
	"yldetection/models/mmmm"
	"yldetection/work/gb28181/conf"
	"yldetection/work/gps"
	"yldetection/work/zlm"

	"gitee.com/wulalade/hwpack/loglog"
	"github.com/ghettovoice/gosip/sip"
	"github.com/wulalawulala/g28181/client"
	"github.com/wulalawulala/g28181/device"
	"github.com/wulalawulala/g28181/sdp"
)

var (
	srv client.Server //服务器的对象

	h264rtpchan      chan bool
	h264rtpSwtich    bool
	h264pt, h264ssrc int
	h264serverip     string
	h264serverport   int

	record_path  string = "/home/xmrbi/zlm/www/record/"
	record_index string = record_path + "live" // /home/xmrbi/yldetection/etc/ZLMediaKit/www/record/live
	// main_record  string = record_index + "/" + models.Main_stream // /home/xmrbi/yldetection/etc/ZLMediaKit/www/record/live/main_stream
	// sub_record   string = record_index + "/" + models.Sub_stream  // /home/xmrbi/yldetection/etc/ZLMediaKit/www/record/live/sub_stream
	// push_record  string = record_index + "/" + models.Push_stream // /home/xmrbi/yldetection/etc/ZLMediaKit/www/record/live/sub_stream

	gpsInterval int //gps上报的间隔
	// max_save_size float32 = (20 * 1024) //最大保存数据的大小 MB
	max_save_size float32 //最大保存数据的大小 MB
	// push_record   string  = models.Sub_stream
	// push_record string = models.Main_stream
	rtp_udp int = 1
)

func OnMessage(s *client.ServerOpt, req sip.Request, tx sip.ServerTransaction) {
	tx.Respond(sip.NewResponseFromRequest(req.MessageID(), req, http.StatusOK, http.StatusText(http.StatusOK), ""))

	body := req.Body()
	message := &device.MessageReceive{}
	if err := device.XMLDecode([]byte(body), message); err != nil {
		return
	}
	fmt.Println("OnMessage : ", req.String())
	//应答
	switch message.CmdType {
	case "Catalog":
		var source, destination, transport string
		source = req.Source()
		destination = req.Destination()
		transport = req.Transport()
		// gga := gps.GetGGA()
		// longitude := FloatToString(gga.Longitude)
		// latitude := FloatToString(gga.Latitude)
		// r_body := s.ClientConfig.GB28181.CatalogBuild(*message, longitude, latitude)
		r_body := s.ClientConfig.GB28181.CatalogBuild(*message, "", "")
		go func() {
			s.SendMessage(source, destination, transport, r_body)
		}()
	case "DeviceInfo":
		var source, destination, transport string
		source = req.Source()
		destination = req.Destination()
		transport = req.Transport()
		r_body := s.ClientConfig.GB28181.DeviceInfoBuild(*message, "OK")
		go func() {
			s.SendMessage(source, destination, transport, r_body)
		}()
	case "RecordInfo":
		m := &device.MessageRecordInfoReceive{}
		if err := device.XMLDecode([]byte(body), m); err != nil {
			fmt.Println("MessageRecordInfoReceive : ", err)
			return
		}
		var source, destination, transport string
		var msgRsp device.MessageRecordInfoRspV2
		source = req.Source()
		destination = req.Destination()
		transport = req.Transport()

		//读取是哪个
		// toHeader, to_ok := req.To()
		var push_index = models.Sub_stream
		// if to_ok {
		// 	loglog.Handler.Info("record read toHeader : %v,m:%+v", toHeader.Address.String(), m)
		loglog.Handler.Info("record read toHeader : m:%+v", m.DeviceID)
		for i := 0; i < len(s.ClientConfig.GB28181.Devices); i++ {
			if strings.Contains(m.DeviceID, s.ClientConfig.GB28181.Devices[i].DeviceID) {
				push_index = s.ClientConfig.GB28181.Devices[i].Model
				break
			}
		}
		// }
		loglog.Handler.Info("record read toHeader : push_index:%+v", push_index)
		readFile(record_index+"/"+push_index, &msgRsp, m, push_index)
		r_body := msgRsp.BuildString()
		// fmt.Println("r_body : ", r_body)
		go func() {
			s.SendMessage(source, destination, transport, r_body)
		}()
	}
}
func OnSubscribe(s *client.ServerOpt, req sip.Request, tx sip.ServerTransaction) {
	tx.Respond(sip.NewResponseFromRequest(req.MessageID(), req, http.StatusOK, http.StatusText(http.StatusOK), ""))

	from, ok := req.From()
	if !ok {
		return
	}
	serverID := from.Address.User().String()
	if serverID != s.ClientConfig.GB28181.ServerID {
		return
	}
	body := req.Body()
	message := &device.MessageReceive{}
	if err := device.XMLDecode([]byte(body), message); err != nil {
		return
	}
	fmt.Println("OnSubscribe : ", req.String())
	switch message.CmdType {
	case "MobilePosition":
		mobilePosition := &device.MobilePositionReceive{}
		if err := device.XMLDecode([]byte(body), mobilePosition); err != nil {

			return
		}
		gpsInterval = mobilePosition.Interval
		fmt.Println("OnSubscribe gpsInterval : ", gpsInterval)
	}
}

func OnInvite(s *client.ServerOpt, req sip.Request, tx sip.ServerTransaction) {

	tx.Respond(sip.NewResponseFromRequest(req.MessageID(), req, http.StatusContinue, "Trying", ""))
	from, ok := req.From()
	if !ok {
		return
	}
	serverID := from.Address.User().String()
	if serverID != s.ClientConfig.GB28181.ServerID {
		return
	}

	fmt.Printf("OnInvite : %s\n", req.String())

	// toHeader, _ := req.To()
	// loglog.Handler.Info("OnInvite!!!  %+v", toHeader.Address)

	var ssdp string
	//解析sdp
	body := req.Body()
	session, err := sdp.ParseString(body)
	if err == nil {
		if session.Timing == nil || (session.Timing.Start.Unix() == 0 && session.Timing.Stop.Unix() == 0) {
			//实时流
			if len(session.Media) > 0 {
				// if last_app != "" && last_stream != "" {
				// 	go zlm.ZlmStopPushRtp(last_app, last_stream)
				// 	last_app = ""
				// 	last_stream = ""
				// 	time.Sleep(time.Second)
				// }

				// 开始流传输,自定义操作
				ssdp = device.BuildLocalSdp(s.ClientConfig.GB28181.GBID, s.ClientConfig.GB28181.LocalHost, 0, session.Media[0].SSRC)
				//打开流传输
				ssrc, _ := strconv.Atoi(session.Media[0].SSRC)
				// h264ssrc = ssrc
				// h264serverip = session.Connection.Address
				// h264serverport = session.Media[0].Port
				loglog.Handler.Info("ssdp : %v", ssdp)
				s.RespondSdp(req, tx, sdp.ContentType, ssdp)

				toHeader, to_ok := req.To()
				if to_ok {
					loglog.Handler.Info("toHeader : %v", toHeader.Address.String())
					for i := 0; i < len(s.ClientConfig.GB28181.Devices); i++ {
						if strings.Contains(toHeader.Address.String(), s.ClientConfig.GB28181.Devices[i].DeviceID) {

							push_index := s.ClientConfig.GB28181.Devices[i].Model
							address := session.Connection.Address
							pott := session.Media[0].Port
							go zlm.ZlmStopPushRtp("record", push_index)
							//go zlm.ZlmStartPushRtp("live", push_index, ssrc, session.Connection.Address, session.Media[0].Port, rtp_udp)
							go func() {
								if !zlm.ZlmGetIsMediaOnline("live", push_index) {
									aiStream, err := mmmm.GeAiStreamByCode(push_index)
									if err == nil {
										zlm.ZlmAddStreamProxy("live", aiStream.Code, aiStream.Url, true, false)
									}
								}
								time.Sleep(time.Millisecond * 500)
								zlm.ZlmStartPushRtp("live", push_index, ssrc, address, pott, rtp_udp)
							}()
							break
						}
					}
				}
			}
		} else {
			toHeader, to_ok := req.To()
			var push_index = models.Sub_stream
			if to_ok {

				for i := 0; i < len(s.ClientConfig.GB28181.Devices); i++ {
					if strings.Contains(toHeader.Address.String(), s.ClientConfig.GB28181.Devices[i].DeviceID) {
						push_index = s.ClientConfig.GB28181.Devices[i].Model
						break
					}
				}
				go zlm.ZlmStopPushRtp("live", push_index)

				loglog.Handler.Info("record toHeader : %v", toHeader.Address.String())
			}

			//查看录像
			filename := fmt.Sprintf("%02d-%02d-%02d", session.Timing.Start.Local().Hour(), session.Timing.Start.Minute(), session.Timing.Start.Second())
			r, err := models.FindFileName(filename, push_index)
			if err != nil {
				return
			}
			fmt.Printf("filename %s, r: %v \n", filename, r)
			if _, err := os.Stat(r.FilePath); os.IsNotExist(err) {
				return
			}

			ssdp = device.BuildLocalSdpWithTime(s.ClientConfig.GB28181.GBID, s.ClientConfig.GB28181.LocalHost,
				0, session.Media[0].SSRC,
				session.Timing.Start, session.Timing.Stop,
			)
			s.RespondSdp(req, tx, sdp.ContentType, ssdp)

			loglog.Handler.Info("record toHeader r : %v", r)

			ssrc, _ := strconv.Atoi(session.Media[0].SSRC)
			dst_ip := session.Connection.Address
			dst_port := session.Media[0].Port

			go pushMp4ToPS(*r, 96, ssrc, dst_ip, dst_port)
		}
	}
	// s.RespondSdp(req, tx, sdp.ContentType, ssdp)
}
func OnBye(s *client.ServerOpt, req sip.Request, tx sip.ServerTransaction) {

	tx.Respond(sip.NewResponseFromRequest(req.MessageID(), req, http.StatusOK, http.StatusText(http.StatusOK), ""))

	from, ok := req.From()
	if !ok {
		return
	}
	serverID := from.Address.User().String()
	if serverID != s.ClientConfig.GB28181.ServerID {
		return
	}
	// fmt.Printf("OnBye : %s\n", req.String())
	// loglog.Handler.Info("OnBye")
	loglog.Handler.Info("OnBye :%s", req.String())
	// if last_app != "" && last_stream != "" {
	// 	o := zlm.ZlmStopPushRtp(last_app, last_stream)
	// 	fmt.Printf("OnBye : %v :%s \n", o, last_stream)
	// 	last_app = ""
	// 	last_stream = ""
	// }
	// //关闭流传输,自定义操作
	// h264rtpchan <- false
	toHeader, to_ok := req.To()
	if to_ok {
		loglog.Handler.Info("OnBye toHeader : %v", toHeader.Address.String())
		for i := 0; i < len(s.ClientConfig.GB28181.Devices); i++ {
			if strings.Contains(toHeader.Address.String(), s.ClientConfig.GB28181.Devices[i].DeviceID) {
				push_index := s.ClientConfig.GB28181.Devices[i].Model
				go zlm.ZlmStopPushRtp("live", push_index)
				go zlm.ZlmStopPushRtp("record", push_index)
				break
			}
		}
		if strings.Contains(toHeader.Address.String(), s.ClientConfig.GB28181.GBID) {
			for i := 0; i < len(s.ClientConfig.GB28181.Devices); i++ {
				if s.ClientConfig.GB28181.Devices[i].Model != "" {
					go zlm.ZlmStopPushRtp("live", s.ClientConfig.GB28181.Devices[i].Model)
					go zlm.ZlmStopPushRtp("record", s.ClientConfig.GB28181.Devices[i].Model)
				}
			}
		}
	}
}
func OnAck(s *client.ServerOpt, req sip.Request, tx sip.ServerTransaction) {
	fmt.Printf("OnAck : %s\n", req.String())
}

func Run() {

	// go rmTimeout()

	var platform models.PlatInfo
	platform.Read()
	if !platform.GbSwitch {
		loglog.Handler.Info("未开启GB模块")
		return
	}
	if platform.RtpType == "TCP" {
		rtp_udp = 0
	}

	var gb28181Config device.GB28181Config
	conf.Read(&platform, &gb28181Config)
	srvconf := client.ServerConfig{
		ClientConfig: client.ClientConfigOption{
			GB28181: gb28181Config,
		},
	}

	h264rtpchan = make(chan bool, 2)
	// gpsInterval = 60
	gpsInterval = 5

	srv = client.NewServer(srvconf, nil, nil)
	if srv == nil {
		return
	}
	loglog.Handler.Info("gb28181 client config : %+v", srvconf)

	srv.OnRequest(sip.MESSAGE, OnMessage)
	srv.OnRequest(sip.SUBSCRIBE, OnSubscribe)
	srv.OnRequest(sip.INVITE, OnInvite)
	srv.OnRequest(sip.BYE, OnBye)
	srv.OnRequest(sip.ACK, OnAck)
	go srv.Start()

	//录像循环覆盖
	var jInfo models.JpgeInfo
	jInfo.Read()
	if jInfo.MaxMediaCache == 0 {
		max_save_size = float32(jInfo.Maxcache * 5)
	} else {
		max_save_size = float32(jInfo.MaxMediaCache)
	}
	go rmTimeout()

	// time.Sleep(time.Second)

	// //视频流
	// go func() {
	// 	sendDuration := time.Second * 10
	// 	sendDelay := time.NewTimer(sendDuration)
	// 	defer sendDelay.Stop()
	// 	for {
	// 		select {
	// 		case value, ok := <-h264rtpchan:
	// 			if ok {
	// 				if value {
	// 					h264rtpSwtich = true
	// 					// snap.KeepHeart()
	// 					for i := 0; i < 10; i++ {
	// 						//time.Sleep(time.Second * 1)
	// 						if zlm.ZlmGetIsMediaOnline("live", push_record) {
	// 							start_ok := zlm.ZlmStartPushRtp("live", push_record, h264ssrc, h264serverip, h264serverport)
	// 							fmt.Printf("start_ok : %v,h264ssrc :%d,h264serverip :%s,h264serverport :%d\n",
	// 								start_ok,
	// 								h264ssrc,
	// 								h264serverip,
	// 								h264serverport,
	// 							)
	// 							break
	// 						}
	// 						if i == 9 {
	// 							fmt.Println("h264rtpchan start_timeout")
	// 							h264rtpSwtich = false
	// 						}
	// 						time.Sleep(time.Second * 1)
	// 					}

	// 				} else {
	// 					h264rtpSwtich = false
	// 					stop_ok := zlm.ZlmStopPushRtp("live", push_record)
	// 					fmt.Printf("start_stop : %v\n", stop_ok)
	// 				}
	// 			}
	// 		case <-sendDelay.C:
	// 			if h264rtpSwtich {
	// 				// snap.KeepHeart()
	// 			}
	// 			sendDelay.Reset(sendDuration)
	// 		}
	// 	}
	// }()

	//维持
	//保持心跳等操作
	lastkeep := time.Now()
	lastkeep2 := time.Now()
	lastgps := time.Now()
	work := 0
	errNum := 0
	errNum2 := 0
	for {
		time.Sleep(time.Second * 1)
		if work == 1 {
			if lastkeep.Add(60 * time.Second).Before(time.Now()) {
				rsp, err := srv.Keepalive("", "")
				if err != nil || rsp == nil {
					errNum++
				}
				if rsp != nil {
					fmt.Printf("KeepHeart err : %v , rsp : %s\n", err, rsp.String())
				}

				lastkeep = time.Now()
			}

			if lastkeep2.Add(3 * time.Minute).Before(time.Now()) {
				rsp, err := srv.Register()
				if err == nil && rsp != nil {
					fmt.Printf("AutoRegister err : %v , rsp : %s\n", err, rsp.String())
				} else {
					errNum2++
				}
				lastkeep2 = time.Now()
			}

			interval := gpsInterval
			if interval != 0 && lastgps.Add(time.Duration(interval)*time.Second).Before(time.Now()) {

				/*********如果不需要GPS屏蔽这边******/
				//118.06424,24.507242
				gga := gps.GetGGA()
				longitude := FloatToString(gga.Longitude)
				latitude := FloatToString(gga.Latitude)
				rmc := gps.GetRMC()
				speed := fmt.Sprintf("%3.2fkm/h", rmc.Speed*1.852)
				srv.MobileInfo("", longitude, latitude, speed)
				/***************end****************/

				lastgps = time.Now()
			}
		} else {
			if errNum > 3 || errNum2 > 3 {
				//重连才进这个流程,获取原始的数值
				srv.GetConfig().GetUaOption()
				srv.GetConfig().GetServerOption()
				errNum = 0
				errNum2 = 0
			}
			//注册流程
			rsp, err := srv.Register()
			if err == nil && rsp != nil {
				fmt.Printf("AutoRegister err : %v , rsp : %s\n", err, rsp.String())
				work = 1
				errNum = 0
				errNum2 = 0
			} else {
				loglog.Handler.Warn("gb28181 AutoRegister : %v", err)
				time.Sleep(time.Second * 10)
			}
		}
		if errNum > 3 || errNum2 > 3 {
			loglog.Handler.Warn("gb28181 restart")
			work = 0
			// errNum = 0
			// errNum2 = 0
		}
	}
}
func FloatToString(input_num float64) string {
	// to convert a float number to a string
	return strconv.FormatFloat(input_num, 'f', 3, 64)
}
