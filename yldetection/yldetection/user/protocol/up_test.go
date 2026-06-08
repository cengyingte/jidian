package protocol

import (
	"testing"
	"time"
)

// {"appId":"3502110030003","ts":1616119680393,"sign":"5a093c38719529bc554bb9291973c896","body":{"parkno":"3502110030003","taskDesc":"违章车辆上报","taskType":140003,"doorNumber":15,"levelId":1,"wayNumber":1,"taskClass":140,"taskTitle":"1-蓝-闽DCN308","createDt":1616119679555}}
// {"appId":"3502110030003","ts":1616119680393,"sign":"58c40898dd3da8d71f125bd0e70f7312","body":{"parkno":"3502110030003","taskDesc":"违章车辆上报","taskType":14003,"doorNumber":15,"levelId":1,"wayNumber":1,"taskClass":140,"taskTitle":"1-蓝-闽DCN308","createDt":1616119679555}}
func TestOne(t *testing.T) {
	nowtime := time.Now()
	var alarmBodyMsg AlarmBodyMsg
	alarmBodyMsg.ParkNo = "3502110030003"
	alarmBodyMsg.DoorNumber = 15
	alarmBodyMsg.WayNumber = 2
	alarmBodyMsg.TaskDesc = "消防门状态变化"
	alarmBodyMsg.TaskType = 14003
	alarmBodyMsg.LevelId = 1
	alarmBodyMsg.TaskClass = 140
	alarmBodyMsg.TaskTitle = "xfm_open"
	alarmBodyMsg.CreateDt = nowtime.UnixMicro()
	// alarmBodyMsg.CarPass = string(EncodePackMd5(CarPassMsg{InPicFile: "https://flighth.oss-cn-hangzhou.aliyuncs.com/other/2/2_20241230_191527_008.jpg"}))
	alarmBodyMsg.CarPassMsg.InPicFile = "https://flighth.oss-cn-hangzhou.aliyuncs.com/other/2/2_20241230_191527_008.jpg"
	alarmBodyMsg.CarPassMsg.OutPicFile = ""

	var alarmInfoMsg AlarmInfoMsg
	alarmInfoMsg.AppId = alarmBodyMsg.ParkNo
	alarmInfoMsg.Ts = alarmBodyMsg.CreateDt
	alarmInfoMsg.Body = alarmBodyMsg
	// alarmInfoMsg.Body = string(EncodePackMd5(alarmBodyMsg))

	alarmInfoMsg.UpMd5("7C142B12C0A801380FDADDBCE0869597")

	t.Logf("info %s\n", EncodePackMd5(alarmInfoMsg))
	// t.Logf("info %s\n", EncodePackMd5(string(EncodePackMd5(alarmInfoMsg))))
	//https://demoapp.xmparking.net/cloud-api-task/taskWebService/park/al)arm
	//http://demoapp.xmparking.net:38080/cloud-api-task/taskWebService/message/sendEmergentMessage
	res, err := Upload("https://demoapp.xmparking.net/cloud-api-task/taskWebService/message/sendEmergentMessage", (alarmInfoMsg))
	//res, err := Upload("http://demoapp.xmparking.net:38080/cloud-api-task/taskWebService/message/sendEmergentMessage", (string(EncodePackMd5(alarmInfoMsg))))
	t.Logf("err %v\n", err)
	t.Logf("res %s\n", res)
}

func TestXianwang(t *testing.T) {
	// nowtime := time.Now()
	r := `{
    "cameraId": "28762202651492674",
    "sceneCode": "YHK202542",
    "lineCode": "XMDT03",
    "stationCode": "XMDT03CZ03",
    "path": "[\"http://172.16.186.229:9000/intraday/XMDT03/XMDT03CZ03/20250201/28762202651492674/20250201_1705/20250201_170430_009_7961.jpg\",\"http://172.16.186.229:9000/intraday/XMDT03/XMDT03CZ03/20250201/28762202651492674/20250201_1705/20250201_170030_011_7913.jpg\"]",
    "createDate": 1744102084745,
    "extend": "{\"swipeTimeFile\":[{\"collectDate\":\"20250201_1705\",\"fileDate\":1738400670000,\"path\":\"http://172.16.186.229:9000/intraday/XMDT03/XMDT03CZ03/20250201/28762202651492674/20250201_1705/20250201_170430_009_7961.jpg\"}],\"admcSwipeInfo\":{\"cardId\":\"8012319051456407\",\"cardType\":\"134\",\"delFlag\":\"0\",\"gateCode\":\"03030212\",\"id\":\"1\",\"lineCode\":\"XMDT03\",\"lineName\":\"3号线\",\"stationCode\":\"XMDT03CZ03\",\"stationName\":\"体育中心站\",\"swipeTime\":1738400670000,\"tradeType\":\"8\"},\"supplementDataFlag\":false}",
    "cameraSceneLabelList": [
        {
            "cameraId": "28762202651492674",
            "cameraName": "站厅B端安检机01",
            "sceneCameraId": "1e274c7f05d4474d9cf4f81c126e2326",
            "modelId": "4c3bd75a1e7341daa7e0b177d5b1aca1",
            "modelCode": "YHK",
            "gateCode": "03030212",
            "labelId": "1",
            "labels": "[{\"x\":0,\"y\":0},{\"x\":1920,\"y\":0},{\"x\":1920,\"y\":1080},{\"x\":0,\"y\":1080}]"
        }
    ]
}`
	var u_temp MqRecFile
	err := DecodeCmd([]byte(r), &u_temp)
	t.Logf("err %v\n", err)
	t.Logf("u_temp %v\n", u_temp.Path)

	var u []string
	err = DecodeCmd([]byte(u_temp.Path), &u)

	t.Logf("err %v\n", err)
	t.Logf("u %v\n", u)
}

type Image_Objetc struct {
	T time.Time
	// Object []byte
	Object string
	All    any
}

func TestRec(t *testing.T) {
	// nowtime := time.Now()
	r := `{"dtab":{"T":"2025-04-10T15:49:57.551001092+08:00","Object":"{\"results\":[{\"box\":[1661.125,2001.3250732421875,1774.5250244140625,2124.96240234375],\"class_label\":1,\"score\":0.338134765625,\"track_id\":-1}],\"results_length\":1}","All":null},"test/mubiaosub":{"T":"0001-01-01T00:00:00Z","Object":"258e5387-155a-4fe1-9951-2e57565c93a2","All":null}}`
	var mmm map[string]Image_Objetc = make(map[string]Image_Objetc)
	err := DecodeCmd([]byte(r), &mmm)

	t.Logf("err %v\n", err)
	t.Logf("mmm %v\n", mmm)
	dtab := mmm["dtab"]

	var u_temp TargetRec
	err = DecodeCmd([]byte(dtab.Object), &u_temp)
	t.Logf("err %v\n", err)
	t.Logf("u_temp %+v\n", u_temp)

	// var u_temp MqRecFile
	// err := DecodeCmd([]byte(r), &u_temp)
	// t.Logf("err %v\n", err)
	// t.Logf("u_temp %v\n", u_temp.Path)

	// var u []string
	// err = DecodeCmd([]byte(u_temp.Path), &u)

	// t.Logf("err %v\n", err)
	// t.Logf("u %v\n", u)
}

func TestGetBisector(t *testing.T) {
	// new := GetBisector([]PointT{{X: 50, Y: 50}, {X: 500, Y: 500}}, 1920, 1080)
	//new := GetBisector([]PointT{{X: 0, Y: 0}, {X: 0, Y: -500}}, 1920, 1080)
	// new := GetBisector([]PointT{{X: 0, Y: 0}, {X: 1920, Y: -1080}}, 1920, 1080)
	// new := GetBisector([]PointT{{X: 2, Y: 0}, {X: 0, Y: -2}}, 1920, 1080)
	// new := GetBisector([]PointT{{X: 0, Y: 0}, {X: 0, Y: 500}}, 1920, 1080)
	// //new := GetBisector([]PointT{{X: 1918, Y: 0}, {X: 1920, Y: 2}}, 1920, 1080)
	// t.Logf("new %d,%d\n", int(new[0].X), int(new[0].Y))
	// t.Logf("new %d,%d\n", int(new[1].X), int(new[1].Y))

	// ok := areSegmentsIntersecting(0, 0, 1, 1, 0, 0, 2, 2)
	// ok := areSegmentsIntersecting(0, 0, 1, 1, 2, 2, 0, 0)
	// t.Logf("ok %v\n", ok)
	// ok := IsWithin90Degrees(&PointT{X: 1, Y: 1}, &PointT{X: 2, Y: 2})
	// result := IsWithin90Degrees(&PointT{X: 1, Y: 1}, &PointT{X: -2, Y: -2})
	// result := IsWithin90Degrees(&PointT{X: 0, Y: 1}, &PointT{X: 1.5, Y: 1.5})
	result := IsWithin90Degrees(&PointT{X: 0, Y: 1}, &PointT{X: 1, Y: -1})
	t.Logf("result %v\n", result)
}

func TestNodeAiControl(t *testing.T) {
	var nodeAiControl NodeAiControl
	nodeAiControl.ModelDetail = append(nodeAiControl.ModelDetail, ModelDetail_t{
		ModelCode: "yolo",
		ModelTag: []ModelTag_t{
			{
				Name:       "person",
				Confidence: 0.6,
				WhenReport: []WhenReport_t{
					{
						//Id:                       "1122",
						Name: "ASSOCIATIONCACHE",
						// MainSubMaxDetectTimeDiff: 1000,
						// ReportFailure:            true,
						// MergeReport:              true,
						Items: []AssociationItem{
							{
								Name:      "person",
								Role:      "primary",
								MatchType: "",
							},
							{
								Name:      "aqm",
								Role:      "secondary",
								MatchType: "HEAD",
							},
							{
								Name:      "fgy",
								Role:      "secondary",
								MatchType: "ANY",
							},
						},
					},
					{
						// Id:                       "3344",
						Name: "STOP",
						// MainSubMaxDetectTimeDiff: 8000,
					},
				},
			},
			{
				Name:       "car",
				Confidence: 0.6,
			},
		},
	})
	nodeAiControl.ModelDetail = append(nodeAiControl.ModelDetail, ModelDetail_t{
		ModelCode: "lllf",
		ModelTag: []ModelTag_t{
			{
				Name:       "kc",
				Confidence: 0.3,
			},
			{
				Name:       "dd",
				Confidence: 0.4,
			},
		},
	})
	t.Logf("result %v\n", string(EncodePackIndent(nodeAiControl)))
}
