package main

import (
	"fmt"
	"math"
	"snpack/gdo/gall"
	"snpack/gdo/gimage"
	"snpack/gdo/gimage/imagenormal"
	"snpack/gdo/gmq"
	"snpack/gdo/gstate"
	"strconv"
	"time"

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
	// var rmq gmq.Rmq_t
	// rmq.RmqUrl = "amqp://%s:%s@172.16.186.101:5672/ai-server"
	// rmq.RmqUser = "xmrbi"
	// rmq.RmqPass = "xmrbi.rmq@123"
	// rmq.RmqQueue = "ai-app-file-callback.6141e18510bc4884a6314364967a5d06"
	// // rmq2.RmqQueue = "test5"
	// handler := gmq.NewHandler("2", false, string(gall.EncodePack(rmq)), nil, nil, false, func(id string, image gimage.Gimage, para, para2 any, queue string) bool {
	// 	delivery := gmq.ToMqDelivery(para2)
	// 	if delivery != nil {
	// 		//fmt.Printf("body %s\n", string(delivery.Body))
	// 		// loglog.Handler.Info("rec body %s\n", string(delivery.Body))
	// 		fmt.Printf("rec2 %v\n", string(delivery.Body))
	// 	} else {
	// 		fmt.Printf("delivery ==nil\n")
	// 	}

	// 	return true
	// })
	// handler.Start()

	inputch := make(chan gimage.Gimage, 5)

	go func() {
		for i := 0; i < 1000; i++ {
			istr := strconv.Itoa(i)
			// for j := 0; j < 10; j++ {
			// 	istr = istr + istr
			// }
			var value gstate.Image_Value = make(gstate.Image_Value)
			value["1"] = gstate.Image_Objetc{
				T:      time.Now(),
				Object: istr,
			}
			fmt.Printf("value %v\n", value)
			var send gimage.Gimage
			send = imagenormal.NewImageNoPoint(0, 0, -1)
			send.SetValue(value)
			inputch <- send
		}
		close(inputch)
	}()

	var rmq2 gmq.Rmq_t
	rmq2.RmqUrl = "amqp://%s:%s@172.16.186.101:5672/ai-server"
	rmq2.RmqUser = "xmrbi"
	rmq2.RmqPass = "xmrbi.rmq@123"
	rmq2.RmqQueue = "ai-app-file.5c40bb70e8a8493c8dc00ff9dbce1b2d"
	// rmq2.RmqQueue = "test5"
	handler2 := gmq.NewHandler("4", true, string(gall.EncodePack(rmq2)), inputch, nil, false, func(id string, image gimage.Gimage, para any, para2 any, queue string) bool {
		//fmt.Printf("4444\n")
		value := image.GetValue()
		object, ok := value["1"]
		if !ok {
			// fmt.Printf("4444  1 : %v\n", ok)
			return true
		}
		fmt.Printf("rec %v\n", object)
		ch := gmq.ToMqchan(para2)
		if ch == nil {
			return true
		}
		// err := ch.Publish("", rmq2.RmqQueue, false, false, amqp.Publishing{
		// 	Body: []byte(object.Object),
		// })
		err := ch.Publish("", rmq2.RmqQueue, true, false, amqp.Publishing{
			Body: []byte(object.Object),
		})
		if err != nil {
			fmt.Printf("h.Publish err:%v", err)
		}

		return false
	})
	handler2.Start()

	select {}
}
