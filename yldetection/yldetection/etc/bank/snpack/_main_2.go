package main

import (
	"fmt"
	"math"
	"os"
	"snpack/gcv"
	"snpack/gdo/gall"
	"snpack/gdo/gall/gmubiaojiance"
	"snpack/gdo/gdata"
	"snpack/gdo/gimage"
	"snpack/gdo/gimage/imagenormal"
	"snpack/gdo/gmq"
	"snpack/gdo/gstate"
	"strconv"
	"strings"
	"time"
	"yldetection/user/protocol"

	"github.com/streadway/amqp"
)

/*
	{
	    "address": "127.0.0.1:5672",
	    "username": "xmrbi",
	    "password": "xmrbi.rmq@123",
	    "callbackQueues": [
	        {
				"cameraId": "f00fe4bcf86a4a31a8ef3ee33485e0db",
	            "virtualHost": "ai-server",
	            "exchange": "exchange-ai-server",
	            "queue": "ai-app-file-callback.f00fe4bcf86a4a31a8ef3ee33485e0db",
	            "routingKey": "ai-app-file-callback.f00fe4bcf86a4a31a8ef3ee33485e0db",
	            "type": "topic"
	        }
	    ],
	    "queues": [
	        {
				"cameraId": "f00fe4bcf86a4a31a8ef3ee33485e0db",
	            "virtualHost": "ai-server",
	            "exchange": "exchange-ai-server",
	            "queue": "ai-app-file.f00fe4bcf86a4a31a8ef3ee33485e0db",
	            "routingKey": "ai-app-file.f00fe4bcf86a4a31a8ef3ee33485e0db",
	            "type": "topic"
	        }
	    ]
	}

{"cameraId":"5c40bb70e8a8493c8dc00ff9dbce1b21","sceneCameraId":"04cdf9ea5d834e6c8f6dc197b7cd29fe","sceneCode":"BJDGTJGDJT2024410","lineCode":"XMDT03","stationCode":"XMDT03CZ02","screenshot":1,"collectDate":"20240929_1825","fileDate":1727605325000,"path":"/home/xmrbi/tensorrt8.6-jobs/yldetection_gd/etc/ftp/intraday/XMDT03/XMDT03CZ02/intraday/20240929_1825/5c40bb70e8a8493c8dc00ff9dbce1b21/20240929_182256_040_3247.jpg","createDate":1729499331620,"cameraSceneLabelList":[{"cameraId":"5c40bb70e8a8493c8dc00ff9dbce1b21","cameraName":"test","modelId":"c7900c9a621d49d1a5da6f6525551659","modelCode":"CZKL","labels":"[[{\"x\":812.7607361963189,\"y\":637.5460122699386},{\"x\":958.5276073619632,\"y\":643.4355828220858}]]"},{"cameraId":"5c40bb70e8a8493c8dc00ff9dbce1b21","cameraName":"test","modelId":"9cd1804e622b4013adf65a4da1c79ae7","modelCode":"BAOJIE","labels":"[[{\"x\":812.7607361963189,\"y\":637.5460122699386},{\"x\":958.5276073619632,\"y\":643.4355828220858}]]"}]}
*/

// 接收
type MqRec struct {
	CameraID             string                   `json:"cameraId"`      //摄像头id
	SceneCameraId        string                   `json:"sceneCameraId"` //场景摄像头id
	SceneCode            string                   `json:"sceneCode"`     //场景名称
	LineCode             string                   `json:"lineCode"`      //
	StationCode          string                   `json:"stationCode"`   //
	Screenshot           int                      `json:"screenshot"`    //抓拍频率
	CollectDate          string                   `json:"collectDate"`   //检索时间
	FileDate             int64                    `json:"fileDate"`      //文件时间
	Path                 string                   `json:"path"`          //文件地址
	CreateDate           int64                    `json:"createDate"`    //创建时间
	CameraSceneLabelList []CameraSceneLabelList_t `json:"cameraSceneLabelList"`
}

type CameraSceneLabelList_t struct {
	CameraID   string `json:"cameraId"` //摄像头唯一标识符
	CameraName string `json:"cameraName"`
	ModelID    string `json:"modelId"`   //模型id
	ModelCode  string `json:"modelCode"` //code内容 CZKL
	Labels     string `json:"labels"`    //区域
}

type MqRecFile struct {
	Path string `json:"path"` //文件地址
}

// 发送
type MqSend struct {
	CameraID      string `json:"cameraId"`      //摄像头id
	SceneCameraId string `json:"sceneCameraId"` //场景摄像头id
	SceneCode     string `json:"sceneCode"`     //场景名称
	LineCode      string `json:"lineCode"`      //原样
	StationCode   string `json:"stationCode"`   //原样
	Screenshot    int    `json:"screenshot"`    //原样
	CollectDate   string `json:"collectDate"`   //原样
	FileDate      int64  `json:"fileDate"`      //原样
	Path          string `json:"path"`          //原样
	CreateDate    int64  `json:"createDate"`    //原样

	ModelID      string `json:"modelId"`
	ModelCode    string `json:"modelCode"`
	Labels       string `json:"labels"` //识别后的区域
	Result       string `json:"result"` //识别结果
	TimeLocation int64  `json:"timeLocation"`
}

type PointT struct {
	X float64
	Y float64
}

func IsContain2(points []PointT, points2 []float64) bool {
	if len(points) != 4 || len(points2) != 4 {
		return false
	}
	if math.Max(points[0].X, points2[0]) < math.Min(points[2].X, points2[2]) &&
		math.Max(points[0].Y, points2[1]) < math.Min(points[2].Y, points2[3]) {
		return true
	}
	return false
}

func main() {
	var rmq gmq.Rmq_t
	rmq.RmqUrl = "amqp://%s:%s@172.16.186.101:5672/ai-server"
	rmq.RmqUser = "xmrbi"
	rmq.RmqPass = "xmrbi.rmq@123"
	rmq.RmqQueue = "ai-app-file.5c40bb70e8a8493c8dc00ff9dbce1b2d"
	// rmq.RmqQueue = "test4"
	handler := gmq.NewHandler("1", false, string(gall.EncodePack(rmq)), nil, nil, true, func(id string, image gimage.Gimage, para any, para2 any, queue string) bool {
		//delivery *amqp.Delivery
		// delivery.Body mq的数据
		delivery := gmq.ToMqDelivery(para2)
		if delivery != nil {
			fmt.Printf("body %s\n", string(delivery.Body))
			var value gstate.Image_Value = make(gstate.Image_Value)
			value[id] = gstate.Image_Objetc{
				T:      time.Now(),
				Object: string(delivery.Body),
			}
			// para  chan gimage.Gimage 写入后续用
			// ch获取
			ch := gmq.ToImageChan(para)
			if ch != nil {
				// 发送
				var send gimage.Gimage
				send = imagenormal.NewImageNoPoint(0, 0, -1)
				send.SetValue(value)
				ch <- send
			}
		}

		return false
	})
	handler.Start()

	gdata_handler := gdata.NewHandler("2", handler.GetChan(), nil, true, nil, func(id string, image gimage.Gimage, para any) bool {
		//转换图片
		//		if _, err := os.Stat(absPath + "/init.sh"); os.IsNotExist(err) {
		// return true
		//		}
		// image.ReloadPtr()
		//fmt.Printf("2222\n")
		value := image.GetValue()
		object, ok := value["1"]
		if !ok {
			return true
		}
		var u MqRecFile
		err := gall.DecodeCmd([]byte(object.Object), &u)
		if err != nil {
			return true
		}
		if strings.HasPrefix(u.Path, "/home/xmrbi/tensorrt8.6-jobs") {
			u.Path = strings.ReplaceAll(u.Path, "/home/xmrbi/tensorrt8.6-jobs", "/trt8.6-jobs")
		}
		if _, err := os.Stat(u.Path); os.IsNotExist(err) {
			return true
		}
		img := gcv.IMRead(u.Path, gcv.IMReadUnchanged)
		if img.Empty() {
			img.Close()
			return true
		}
		image.ReloadPtr(&img)
		return false
	})
	//./qat_0.8822_yolov9-c-metro-converted.transd.INT8.B8.trtmodel
	jiance_handler := gmubiaojiance.NewHandler("3", "./qat_0.8822_yolov9-c-metro-converted.transd.INT8.B8.trtmodel", 0, 0, gdata_handler.GetChan(), nil, 0)
	// jiance_handler := gmubiaojiance.NewHandler("3", "/home/xmrbi/data/yldetection/etc/bank/mubiao/qat_0.8527_yolov9-c-metro-converted.INT8.transd.onnx", 0, 0, gdata_handler.GetChan(), nil, 0)

	var rmq2 gmq.Rmq_t
	rmq2.RmqUrl = "amqp://%s:%s@172.16.186.101:5672/ai-server"
	rmq2.RmqUser = "xmrbi"
	rmq2.RmqPass = "xmrbi.rmq@123"
	rmq2.RmqQueue = "ai-app-file-callback.5c40bb70e8a8493c8dc00ff9dbce1b2d"
	// rmq2.RmqQueue = "test5"
	handler2 := gmq.NewHandler("4", true, string(gall.EncodePack(rmq2)), jiance_handler.GetChan(), nil, false, func(id string, image gimage.Gimage, para any, para2 any, queue string) bool {
		//fmt.Printf("4444\n")
		value := image.GetValue()
		object, ok := value["1"]
		if !ok {
			//fmt.Printf("4444  1 : %v\n", ok)
			return true
		}
		var u MqRec
		err := gall.DecodeCmd([]byte(object.Object), &u)
		if err != nil {
			//fmt.Printf("4444  2 : %v\n", err)
			return true
		}
		object3, ok := value["3"]
		if !ok {
			//fmt.Printf("4444  3 : %v\n", ok)
			return true
		}
		var ch *amqp.Channel
		events := protocol.TargetRec{}
		err = gall.DecodeCmd([]byte(object3.Object), &events)
		for i := 0; i < len(u.CameraSceneLabelList); i++ {
			//场景
			if u.CameraSceneLabelList[i].ModelCode == "RYTJ" {
				//人员统计
				detection_num := 0
				labels := [][]float64{}
				var LabelByte [][]PointT
				if u.CameraSceneLabelList[i].Labels == "" {
					gall.DecodeCmd([]byte(u.CameraSceneLabelList[i].Labels), &LabelByte)
				}
				//遍历
				for j := 0; j < len(events.TargetInfos); j++ {
					if events.TargetInfos[j].Score > 0.55 {
					}
					if events.TargetInfos[j].ClassID != 2 {
						continue
					}
					if len(LabelByte) < 1 {
						//空的区域,默认直接添加
						detection_num++
						labels = append(labels, events.TargetInfos[j].Box)
						continue
					}
					//一个区域满足即可
				loopren:
					for k := 0; j < len(LabelByte); k++ {
						if IsContain2(LabelByte[k], events.TargetInfos[j].Box) {
							//添加
							detection_num++
							labels = append(labels, events.TargetInfos[j].Box)
							break loopren
						}
					}
				}
				if detection_num < 0 {
					detection_num = 0
				}
				if ch == nil {
					ch = gmq.ToMqchan(para2)
				}
				var pushmessage MqSend
				pushmessage.CameraID = u.CameraID
				pushmessage.SceneCameraId = u.SceneCameraId
				pushmessage.SceneCode = u.SceneCode
				pushmessage.LineCode = u.LineCode
				pushmessage.StationCode = u.StationCode
				pushmessage.Screenshot = u.Screenshot
				pushmessage.CollectDate = u.CollectDate
				pushmessage.FileDate = u.FileDate
				pushmessage.Path = u.Path
				pushmessage.CreateDate = u.CreateDate

				pushmessage.ModelID = u.CameraSceneLabelList[i].ModelID
				pushmessage.ModelCode = u.CameraSceneLabelList[i].ModelCode
				pushmessage.Labels = string(gall.EncodePack(labels))
				pushmessage.Result = strconv.Itoa(detection_num)
				pushmessage.TimeLocation = object3.T.Unix()
				err = ch.Publish("", rmq2.RmqQueue, false, false, amqp.Publishing{
					Body: []byte(gall.EncodePack(pushmessage)),
				})
			} else if u.CameraSceneLabelList[i].ModelCode == "CZKL" {
				//出站客流
			} else if u.CameraSceneLabelList[i].ModelCode == "JZKL" {
				//进站客流
			} else if u.CameraSceneLabelList[i].ModelCode == "ANBAO" {
				//安保/安检员
				detection_num := 0
				labels := [][]float64{}
				var LabelByte [][]PointT
				if u.CameraSceneLabelList[i].Labels == "" {
					gall.DecodeCmd([]byte(u.CameraSceneLabelList[i].Labels), &LabelByte)
				}
				//遍历
				for j := 0; j < len(events.TargetInfos); j++ {
					if events.TargetInfos[j].Score > 0.55 {
					}
					if events.TargetInfos[j].ClassID != 0 {
						continue
					}
					if len(LabelByte) < 1 {
						//空的区域,默认直接添加
						detection_num++
						labels = append(labels, events.TargetInfos[j].Box)
						continue
					}
					//一个区域满足即可
				loopan:
					for k := 0; j < len(LabelByte); k++ {
						if IsContain2(LabelByte[k], events.TargetInfos[j].Box) {
							//添加
							detection_num++
							labels = append(labels, events.TargetInfos[j].Box)
							break loopan
						}
					}
				}
				if detection_num < 0 {
					detection_num = 0
				}
				if ch == nil {
					ch = gmq.ToMqchan(para2)
				}
				var pushmessage MqSend
				pushmessage.CameraID = u.CameraID
				pushmessage.SceneCameraId = u.SceneCameraId
				pushmessage.SceneCode = u.SceneCode
				pushmessage.LineCode = u.LineCode
				pushmessage.StationCode = u.StationCode
				pushmessage.Screenshot = u.Screenshot
				pushmessage.CollectDate = u.CollectDate
				pushmessage.FileDate = u.FileDate
				pushmessage.Path = u.Path
				pushmessage.CreateDate = u.CreateDate

				pushmessage.ModelID = u.CameraSceneLabelList[i].ModelID
				pushmessage.ModelCode = u.CameraSceneLabelList[i].ModelCode
				pushmessage.Labels = string(gall.EncodePack(labels))
				pushmessage.Result = strconv.Itoa(detection_num)
				pushmessage.TimeLocation = object3.T.Unix()
				err = ch.Publish("", rmq2.RmqQueue, false, false, amqp.Publishing{
					Body: []byte(gall.EncodePack(pushmessage)),
				})
			} else if u.CameraSceneLabelList[i].ModelCode == "BAOJIE" {
				//保洁
				detection_num := 0
				labels := [][]float64{}
				var LabelByte [][]PointT
				if u.CameraSceneLabelList[i].Labels == "" {
					gall.DecodeCmd([]byte(u.CameraSceneLabelList[i].Labels), &LabelByte)
				}
				//遍历
				for j := 0; j < len(events.TargetInfos); j++ {
					if events.TargetInfos[j].Score > 0.55 {
					}
					if events.TargetInfos[j].ClassID != 1 {
						continue
					}
					if len(LabelByte) < 1 {
						//空的区域,默认直接添加
						detection_num++
						labels = append(labels, events.TargetInfos[j].Box)
						continue
					}
					//一个区域满足即可
				loopbao:
					for k := 0; j < len(LabelByte); k++ {
						if IsContain2(LabelByte[k], events.TargetInfos[j].Box) {
							//添加
							detection_num++
							labels = append(labels, events.TargetInfos[j].Box)
							break loopbao
						}
					}
				}
				if detection_num < 0 {
					detection_num = 0
				}
				if ch == nil {
					ch = gmq.ToMqchan(para2)
				}
				var pushmessage MqSend
				pushmessage.CameraID = u.CameraID
				pushmessage.SceneCameraId = u.SceneCameraId
				pushmessage.SceneCode = u.SceneCode
				pushmessage.LineCode = u.LineCode
				pushmessage.StationCode = u.StationCode
				pushmessage.Screenshot = u.Screenshot
				pushmessage.CollectDate = u.CollectDate
				pushmessage.FileDate = u.FileDate
				pushmessage.Path = u.Path
				pushmessage.CreateDate = u.CreateDate

				pushmessage.ModelID = u.CameraSceneLabelList[i].ModelID
				pushmessage.ModelCode = u.CameraSceneLabelList[i].ModelCode
				pushmessage.Labels = string(gall.EncodePack(labels))
				pushmessage.Result = strconv.Itoa(detection_num)
				pushmessage.TimeLocation = object3.T.Unix()
				err = ch.Publish("", rmq2.RmqQueue, false, false, amqp.Publishing{
					Body: []byte(gall.EncodePack(pushmessage)),
				})
			} else if u.CameraSceneLabelList[i].ModelCode == "KELIU" {
				//客流
				detection_num := 0
				labels := [][]float64{}
				var LabelByte [][]PointT
				if u.CameraSceneLabelList[i].Labels == "" {
					gall.DecodeCmd([]byte(u.CameraSceneLabelList[i].Labels), &LabelByte)
				}
				//遍历
				for j := 0; j < len(events.TargetInfos); j++ {
					if events.TargetInfos[j].Score > 0.55 {
					}
					if events.TargetInfos[j].ClassID != 2 {
						if events.TargetInfos[j].ClassID == 0 || events.TargetInfos[j].ClassID == 1 {
							//计算是否在区域内,直接减少
							if len(LabelByte) < 1 {
								detection_num--
								continue
							}
							if IsContain2(LabelByte[0], events.TargetInfos[j].Box) {
								detection_num--
								continue
							}
						}
						continue
					}
					if len(LabelByte) < 1 {
						//空的区域,默认直接添加
						detection_num++
						labels = append(labels, events.TargetInfos[j].Box)
						continue
					}
					//一个区域满足即可
				loopke:
					for k := 0; j < len(LabelByte); k++ {
						if IsContain2(LabelByte[k], events.TargetInfos[j].Box) {
							//添加
							detection_num++
							labels = append(labels, events.TargetInfos[j].Box)
							break loopke
						}
					}
				}
				if detection_num < 0 {
					detection_num = 0
				}
				if ch == nil {
					ch = gmq.ToMqchan(para2)
				}
				var pushmessage MqSend
				pushmessage.CameraID = u.CameraID
				pushmessage.SceneCameraId = u.SceneCameraId
				pushmessage.SceneCode = u.SceneCode
				pushmessage.LineCode = u.LineCode
				pushmessage.StationCode = u.StationCode
				pushmessage.Screenshot = u.Screenshot
				pushmessage.CollectDate = u.CollectDate
				pushmessage.FileDate = u.FileDate
				pushmessage.Path = u.Path
				pushmessage.CreateDate = u.CreateDate

				pushmessage.ModelID = u.CameraSceneLabelList[i].ModelID
				pushmessage.ModelCode = u.CameraSceneLabelList[i].ModelCode
				pushmessage.Labels = string(gall.EncodePack(labels))
				pushmessage.Result = strconv.Itoa(detection_num)
				pushmessage.TimeLocation = object3.T.Unix()
				err = ch.Publish("", rmq2.RmqQueue, false, false, amqp.Publishing{
					Body: []byte(gall.EncodePack(pushmessage)),
				})
			}
		}

		// // image
		// ch := gmq.ToMqchan(para2)
		// err = ch.Publish("", rmq2.RmqQueue, false, false, amqp.Publishing{
		// 	Body: []byte("11223"),
		// })
		// fmt.Printf("err %v\n", err)

		return false
	})
	handler2.Start()

	select {}
}
