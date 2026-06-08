package manage

import (
	"encoding/json"
	"strconv"
)

/*
"cameraID": "0", // 必须
"uri":"rtsp://192.168.128.12",  // 必须
"events":[  // 必须。可为空

	{
	    "eventName":"违停", // 必须。属于已经支持的事件类型
	    "enable": true,    // 必须。是否启用。true或false
	    "roi":[     // 非必须。感兴趣区域。可多个区域
	        {
	            "roiName":"roi_1", // 必须。区域名字
	            "pointsNum": 4,  // 坐标点数，2为line,>=3为polygon
	            "points":{
	                "x1": x1, "y1": y1,
	                "x2": x2, "y2": y2,
	                "x3": x3, "y3": y3,
	                "x4": x4, "y4": y4,
	                ...
	            }
	        },
	        {
	            "roiName":"roi_random",
	            "pointsNum":2,
	            "points":{...}
	        }
	    ]
	},

	{
	    "eventName":"变道",
	    "enable":false
	}

]
*/
type ViewPoint struct {
	X1 int `json:"x1"`
	Y1 int `json:"y1"`
	X2 int `json:"x2"`
	Y2 int `json:"y2"`
	X3 int `json:"x3"`
	Y3 int `json:"y3"`
	X4 int `json:"x4"`
	Y4 int `json:"y4"`
	X5 int `json:"x5"`
	Y5 int `json:"y5"`
	X6 int `json:"x6"`
	Y6 int `json:"y6"`
	X7 int `json:"x7"`
	Y7 int `json:"y7"`
	X8 int `json:"x8"`
	Y8 int `json:"y8"`
}

type ViewRoi struct {
	RoiName    string    `json:"roiName"`   //事件类型
	PointsNum  uint      `json:"pointsNum"` //是否启用
	ViewPoints ViewPoint `json:"points"`
}

type ViewEvent struct {
	EventName string    `json:"eventName"` //事件类型
	Enable    bool      `json:"enable"`    //是否启用
	Rois      []ViewRoi `json:"rois"`      //点位信息
}

type ViewInfos struct {
	CameraID string      `json:"cameraID"` //摄像头名称
	Uri      string      `json:"uri"`      //url地址
	Events   []ViewEvent `json:"events"`   //事件类型数组
}

func (m *MangeT) GetViewInfos() ViewInfos {
	var viewInfos ViewInfos
	viewInfos.CameraID = strconv.Itoa(int(m.Camera.ID))
	viewInfos.Uri = m.Camera.StreamUrl
	viewEvents := make(map[string]ViewEvent)
	//遍历m的数据到viewEvents
	// for i := 0; i < int(m.Camera.Num); i++ {

	// 	if v, ok := viewEvents[m.Quad[i].ValidType]; ok {
	// 		//直接添加到roi
	// 		tempRos := ViewRoi{
	// 			RoiName:   m.Quad[i].LocalName,
	// 			PointsNum: m.Quad[i].ValidNum,
	// 			ViewPoints: ViewPoint{
	// 				X1: int(m.Quad[i].A.X),
	// 				Y1: int(m.Quad[i].A.Y),
	// 				X2: int(m.Quad[i].B.X),
	// 				Y2: int(m.Quad[i].B.Y),
	// 				X3: int(m.Quad[i].C.X),
	// 				Y3: int(m.Quad[i].C.Y),
	// 				X4: int(m.Quad[i].D.X),
	// 				Y4: int(m.Quad[i].D.Y),
	// 				X5: int(m.Quad[i].E.X),
	// 				Y5: int(m.Quad[i].E.Y),
	// 				X6: int(m.Quad[i].F.X),
	// 				Y6: int(m.Quad[i].F.Y),
	// 				X7: int(m.Quad[i].G.X),
	// 				Y7: int(m.Quad[i].G.Y),
	// 				X8: int(m.Quad[i].H.X),
	// 				Y8: int(m.Quad[i].H.Y),
	// 			},
	// 		}
	// 		v.Rois = append(v.Rois, tempRos)
	// 		viewEvents[m.Quad[i].ValidType] = v
	// 	} else {
	// 		//新建
	// 		tempViewEvent := ViewEvent{
	// 			EventName: m.Quad[i].ValidType,
	// 			Enable:    m.Quad[i].Enable,
	// 			Rois: []ViewRoi{{
	// 				RoiName:   m.Quad[i].LocalName,
	// 				PointsNum: m.Quad[i].ValidNum,
	// 				ViewPoints: ViewPoint{
	// 					X1: int(m.Quad[i].A.X),
	// 					Y1: int(m.Quad[i].A.Y),
	// 					X2: int(m.Quad[i].B.X),
	// 					Y2: int(m.Quad[i].B.Y),
	// 					X3: int(m.Quad[i].C.X),
	// 					Y3: int(m.Quad[i].C.Y),
	// 					X4: int(m.Quad[i].D.X),
	// 					Y4: int(m.Quad[i].D.Y),
	// 					X5: int(m.Quad[i].E.X),
	// 					Y5: int(m.Quad[i].E.Y),
	// 					X6: int(m.Quad[i].F.X),
	// 					Y6: int(m.Quad[i].F.Y),
	// 					X7: int(m.Quad[i].G.X),
	// 					Y7: int(m.Quad[i].G.Y),
	// 					X8: int(m.Quad[i].H.X),
	// 					Y8: int(m.Quad[i].H.Y),
	// 				},
	// 			}},
	// 		}
	// 		viewEvents[m.Quad[i].ValidType] = tempViewEvent
	// 	}
	// }

	// //如果是违停和拥堵没配置,默认全局
	// if m.Camera.Width != 0 && m.Camera.Height != 0 {
	// 	//拥堵和违停区域如果未赋值，默认全图
	// 	if _, ok := viewEvents[string(protocol.WeitingEventType)]; !ok {
	// 		tempViewEvent := ViewEvent{
	// 			EventName: string(protocol.WeitingEventType),
	// 			Enable:    true,
	// 			Rois: []ViewRoi{{
	// 				RoiName:   "default " + string(protocol.WeitingEventType),
	// 				PointsNum: 4,
	// 				ViewPoints: ViewPoint{
	// 					X1: 0,
	// 					// Y1: 0,
	// 					Y1: m.Camera.Height / 3,
	// 					X2: m.Camera.Width,
	// 					// Y2: 0,
	// 					Y2: m.Camera.Height / 3,
	// 					X3: m.Camera.Width,
	// 					Y3: m.Camera.Height,
	// 					X4: 0,
	// 					Y4: m.Camera.Height,
	// 				},
	// 			}},
	// 		}
	// 		viewEvents[string(protocol.WeitingEventType)] = tempViewEvent
	// 	}
	// 	if _, ok := viewEvents[string(protocol.YongduEventType)]; !ok {
	// 		tempViewEvent := ViewEvent{
	// 			EventName: string(protocol.YongduEventType),
	// 			Enable:    true,
	// 			Rois: []ViewRoi{{
	// 				RoiName:   "default " + string(protocol.YongduEventType),
	// 				PointsNum: 4,
	// 				ViewPoints: ViewPoint{
	// 					X1: 0,
	// 					// Y1: 0,
	// 					Y1: m.Camera.Height / 3,
	// 					X2: m.Camera.Width,
	// 					// Y2: 0,
	// 					Y2: m.Camera.Height / 3,
	// 					X3: m.Camera.Width,
	// 					Y3: m.Camera.Height,
	// 					X4: 0,
	// 					Y4: m.Camera.Height,
	// 				},
	// 			}},
	// 		}
	// 		viewEvents[string(protocol.YongduEventType)] = tempViewEvent
	// 	}
	// 	if _, ok := viewEvents[string(protocol.NixingEventType)]; !ok {
	// 		tempViewEvent := ViewEvent{
	// 			EventName: string(protocol.NixingEventType),
	// 			Enable:    true,
	// 			Rois: []ViewRoi{{
	// 				RoiName:   "default " + string(protocol.NixingEventType),
	// 				PointsNum: 4,
	// 				ViewPoints: ViewPoint{
	// 					X1: 0,
	// 					Y1: 0,
	// 					X2: m.Camera.Width,
	// 					Y2: 0,
	// 					X3: m.Camera.Width,
	// 					Y3: m.Camera.Height,
	// 					X4: 0,
	// 					Y4: m.Camera.Height,
	// 				},
	// 			}},
	// 		}
	// 		viewEvents[string(protocol.NixingEventType)] = tempViewEvent
	// 	}
	// 	//行人闯入
	// 	if _, ok := viewEvents[string(protocol.XingrenchuangruEventType)]; !ok {
	// 		tempViewEvent := ViewEvent{
	// 			EventName: string(protocol.XingrenchuangruEventType),
	// 			Enable:    true,
	// 			Rois: []ViewRoi{{
	// 				RoiName:   "default " + string(protocol.XingrenchuangruEventType),
	// 				PointsNum: 4,
	// 				ViewPoints: ViewPoint{
	// 					X1: 0,
	// 					Y1: 0,
	// 					X2: m.Camera.Width,
	// 					Y2: 0,
	// 					X3: m.Camera.Width,
	// 					Y3: m.Camera.Height,
	// 					X4: 0,
	// 					Y4: m.Camera.Height,
	// 				},
	// 			}},
	// 		}
	// 		viewEvents[string(protocol.XingrenchuangruEventType)] = tempViewEvent
	// 	}
	// 	//非机动车
	// 	if _, ok := viewEvents[string(protocol.FeijidongcheEventType)]; !ok {
	// 		tempViewEvent := ViewEvent{
	// 			EventName: string(protocol.FeijidongcheEventType),
	// 			Enable:    true,
	// 			Rois: []ViewRoi{{
	// 				RoiName:   "default " + string(protocol.FeijidongcheEventType),
	// 				PointsNum: 4,
	// 				ViewPoints: ViewPoint{
	// 					X1: 0,
	// 					Y1: 0,
	// 					X2: m.Camera.Width,
	// 					Y2: 0,
	// 					X3: m.Camera.Width,
	// 					Y3: m.Camera.Height,
	// 					X4: 0,
	// 					Y4: m.Camera.Height,
	// 				},
	// 			}},
	// 		}
	// 		viewEvents[string(protocol.FeijidongcheEventType)] = tempViewEvent
	// 	}
	// }
	// //添加到数据
	// for _, v := range viewEvents {
	// 	viewInfos.Events = append(viewInfos.Events, v)
	// }
	// //保存到m里面
	m.ViewEvents = make(map[string]ViewEvent)
	m.ViewEvents = viewEvents

	return viewInfos
}

func (v *ViewInfos) ToString() string {
	b, _ := json.Marshal(v)
	return string(b)
}
