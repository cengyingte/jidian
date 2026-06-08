package task

import (
	"snpack/gdo/gall"
	"snpack/gdo/gmq"
	"snpack/gdo/gstate"
	"strconv"
	"sync"
	"time"
	"yldetection/user/protocol"

	"gitee.com/wulalade/hwpack/loglog"
	"github.com/streadway/amqp"
)

func xianwangji_do_zh_yhp(u *protocol.MqRec, ch *amqp.Channel, para2 any, queue string, value gstate.Image_Value) {
	object_yhp, ok := value["yhp"]
	if !ok {
		return
	}

	//loglog.Handler.Info("object_yhp.Object %s", object_yhp.Object)
	var setvalue map[string]string = make(map[string]string)
	err := gall.DecodeCmd([]byte(object_yhp.Object), &setvalue)
	if err != nil {
		return
	}

	for i := 0; i < len(u.CameraSceneLabelList); i++ {
		if u.CameraSceneLabelList[i].ModelCode != "YHK" {
			continue
		}
		var LabelByte []protocol.PointT
		if u.CameraSceneLabelList[i].Labels != "" {
			gall.DecodeCmd([]byte(u.CameraSceneLabelList[i].Labels), &LabelByte)
		}
		if len(LabelByte) <= 2 {
			loglog.Handler.Info("len(LabelByte) = %d, %v,LabelByte:%v", len(LabelByte), u.CameraSceneLabelList[i].Labels, LabelByte)
			//理论上只有一个区域
			continue
		}

		//每张图都要找一个结果
		resultsmap := make(map[string]protocol.TargetInfo, 0)
		for key, value := range setvalue {
			events := protocol.TargetRec{}
			err = gall.DecodeCmd([]byte(value), &events)
			if err != nil {
				continue
			}

			//找到图片中最大可能性的那个点
			for j := 0; j < len(events.TargetInfos); j++ {

				//判断是否在区域内
				if !InDuobianxingWPointT(LabelByte, events.TargetInfos[j].Box) {
					continue
				}

				// 模拟 临时调试
				if j == 0 {
					resultsmap[key] = events.TargetInfos[j]
					break
				}
			}
		}

		var selectpath string
		var selectrec protocol.TargetInfo

		resultTypes := make(map[string]float64)

		var percentage float64
		//计算resultsmap最大的值
		for _, value := range resultsmap {
			percentage = 1
			//老年人阈值加高
			if value.Attribute.Age == "older" {
				percentage = 1.3
			}
			//统计所有的数据出现最多的次数
			resultType, ok := resultTypes[value.Attribute.Age]
			if ok {
				resultTypes[value.Attribute.Age] = resultType + percentage
			} else {
				resultTypes[value.Attribute.Age] = percentage
			}
		}

		//确定出现最多的类型
		temp := float64(0)
		realType := ""
		for key := range resultTypes {
			if resultTypes[key] > temp {
				realType = key
				temp = resultTypes[key]
			}
		}
		if realType != "" {
			for key, value := range resultsmap {
				if value.Attribute.Age == realType {
					selectpath = key
					selectrec = value
				}
			}
		}

		//组包发送
		if ch == nil {
			ch = gmq.ToMqchan(para2)
		}
		var pushmessage protocol.MqSend
		pushmessage.CameraID = u.CameraID
		pushmessage.SceneCameraId = u.SceneCameraId
		pushmessage.SceneCode = u.SceneCode
		pushmessage.LineCode = u.LineCode
		pushmessage.StationCode = u.StationCode
		pushmessage.Screenshot = u.Screenshot
		pushmessage.CollectDate = u.CollectDate
		pushmessage.FileDate = u.FileDate
		// pushmessage.Path = u.Path
		pushmessage.CreateDate = u.CreateDate
		pushmessage.Extend = u.Extend

		pushmessage.GateCode = u.CameraSceneLabelList[i].GateCode
		pushmessage.LabelId = u.CameraSceneLabelList[i].LabelId
		pushmessage.ModelID = u.CameraSceneLabelList[i].ModelID
		pushmessage.ModelCode = u.CameraSceneLabelList[i].ModelCode

		//最准的结果
		pushmessage.Path = selectpath                                           //最准那张
		pushmessage.Labels = "[" + string(gall.EncodePack(selectrec.Box)) + "]" //最准的那张的区域
		// pushmessage.Labels = fmt.Sprintf("[]")
		pushmessage.Result = string(gall.EncodePack(selectrec)) //特征值

		//所有结果
		// pushmessage.Results = string(gall.EncodePack(resultsmap))
		pushmessage.TimeLocation = object_yhp.T.Unix()
		if ch != nil {
			err = ch.Publish("", queue, false, false, amqp.Publishing{
				Body: []byte(gall.EncodePack(pushmessage)),
			})
		}
	}
}

func xianwangji_do_zh_xwj(u *protocol.MqRec, ch *amqp.Channel, para2 any, queue string, value gstate.Image_Value) {
	object_xwj, ok := value["xwj"]
	if !ok {
		return
	}
	events := protocol.TargetRec{}
	err := gall.DecodeCmd([]byte(object_xwj.Object), &events)
	if err != nil {
		return
	}
	for i := 0; i < len(u.CameraSceneLabelList); i++ {
		//场景
		if u.CameraSceneLabelList[i].ModelCode == "RYTJ" {
			//人员统计
			detection_num := 0
			labels := [][]float64{}
			var LabelByte [][]protocol.PointT
			if u.CameraSceneLabelList[i].Labels != "" {
				gall.DecodeCmd([]byte(u.CameraSceneLabelList[i].Labels), &LabelByte)
			}
			//遍历
			for j := 0; j < len(events.TargetInfos); j++ {
				if events.TargetInfos[j].Score > 0.35 {
				} else {
					continue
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
				for k := 0; k < len(LabelByte); k++ {
					// if protocol.IsContain(LabelByte[k], events.TargetInfos[j].Box) {
					if InDuobianxingWPointT(LabelByte[k], events.TargetInfos[j].Box) {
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
			var pushmessage protocol.MqSend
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
			pushmessage.Extend = u.Extend

			pushmessage.ModelID = u.CameraSceneLabelList[i].ModelID
			pushmessage.ModelCode = u.CameraSceneLabelList[i].ModelCode
			pushmessage.Labels = string(gall.EncodePack(labels))
			pushmessage.Result = strconv.Itoa(detection_num)
			pushmessage.TimeLocation = object_xwj.T.Unix()
			if ch != nil {
				err = ch.Publish("", queue, false, false, amqp.Publishing{
					Body: []byte(gall.EncodePack(pushmessage)),
				})
			}
		} else if u.CameraSceneLabelList[i].ModelCode == "ANBAO" {
			//安保/安检员
			detection_num := 0
			labels := [][]float64{}
			var LabelByte [][]protocol.PointT
			if u.CameraSceneLabelList[i].Labels != "" {
				gall.DecodeCmd([]byte(u.CameraSceneLabelList[i].Labels), &LabelByte)
			}
			//遍历
			for j := 0; j < len(events.TargetInfos); j++ {
				if events.TargetInfos[j].Score > 0.45 {
				} else {
					continue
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
				for k := 0; k < len(LabelByte); k++ {
					// if protocol.IsContain(LabelByte[k], events.TargetInfos[j].Box) {
					if InDuobianxingWPointT(LabelByte[k], events.TargetInfos[j].Box) {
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
			var pushmessage protocol.MqSend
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
			pushmessage.Extend = u.Extend

			pushmessage.ModelID = u.CameraSceneLabelList[i].ModelID
			pushmessage.ModelCode = u.CameraSceneLabelList[i].ModelCode
			pushmessage.Labels = string(gall.EncodePack(labels))
			pushmessage.Result = strconv.Itoa(detection_num)
			pushmessage.TimeLocation = object_xwj.T.Unix()
			if ch != nil {
				err = ch.Publish("", queue, false, false, amqp.Publishing{
					Body: []byte(gall.EncodePack(pushmessage)),
				})
			}
		} else if u.CameraSceneLabelList[i].ModelCode == "BAOJIE" {
			//保洁
			detection_num := 0
			labels := [][]float64{}
			var LabelByte [][]protocol.PointT
			if u.CameraSceneLabelList[i].Labels != "" {
				gall.DecodeCmd([]byte(u.CameraSceneLabelList[i].Labels), &LabelByte)
			}
			//遍历
			for j := 0; j < len(events.TargetInfos); j++ {
				if events.TargetInfos[j].Score > 0.45 {
				} else {
					continue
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
				for k := 0; k < len(LabelByte); k++ {
					// if protocol.IsContain(LabelByte[k], events.TargetInfos[j].Box) {
					if InDuobianxingWPointT(LabelByte[k], events.TargetInfos[j].Box) {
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
			var pushmessage protocol.MqSend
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
			pushmessage.Extend = u.Extend

			pushmessage.ModelID = u.CameraSceneLabelList[i].ModelID
			pushmessage.ModelCode = u.CameraSceneLabelList[i].ModelCode
			pushmessage.Labels = string(gall.EncodePack(labels))
			pushmessage.Result = strconv.Itoa(detection_num)
			pushmessage.TimeLocation = object_xwj.T.Unix()
			if ch != nil {
				err = ch.Publish("", queue, false, false, amqp.Publishing{
					Body: []byte(gall.EncodePack(pushmessage)),
				})
			}
		} else if u.CameraSceneLabelList[i].ModelCode == "KELIU" {
			//客流
			detection_num := 0
			labels := [][]float64{}
			var LabelByte [][]protocol.PointT
			if u.CameraSceneLabelList[i].Labels != "" {
				gall.DecodeCmd([]byte(u.CameraSceneLabelList[i].Labels), &LabelByte)
				// loglog.Handler.Info("CameraID Labels err: %v", err)
			}
			// loglog.Handler.Info("CameraID :%s, src: %s, Labels: %s", u.CameraID, u.CameraSceneLabelList[i].Labels, gall.EncodePackIndent(LabelByte))
			// loglog.Handler.Info("CameraID :%s, TargetInfos: %s", u.CameraID, gall.EncodePackIndent(events.TargetInfos))
			// //遍历
			// for j := 0; j < len(events.TargetInfos); j++ {
			// 	if events.TargetInfos[j].Score > 0.55 {
			// 	} else {
			// 		continue
			// 	}
			// 	if events.TargetInfos[j].ClassID != 2 {
			// 		if events.TargetInfos[j].ClassID == 0 || events.TargetInfos[j].ClassID == 1 {
			// 			//计算是否在区域内,直接减少
			// 			if len(LabelByte) < 1 {
			// 				detection_num--
			// 				continue
			// 			}
			// 			// if protocol.IsContain(LabelByte[0], events.TargetInfos[j].Box) {
			// 			if InDuobianxingWPointT(LabelByte[0], events.TargetInfos[j].Box) {
			// 				detection_num--
			// 				continue
			// 			}
			// 		}
			// 		continue
			// 	}
			// 	if len(LabelByte) < 1 {
			// 		//空的区域,默认直接添加
			// 		detection_num++
			// 		labels = append(labels, events.TargetInfos[j].Box)
			// 		continue
			// 	}
			// 	//一个区域满足即可
			// loopke:
			// 	for k := 0; k < len(LabelByte); k++ {
			// 		// if protocol.IsContain(LabelByte[k], events.TargetInfos[j].Box) {
			// 		if InDuobianxingWPointT(LabelByte[k], events.TargetInfos[j].Box) {
			// 			//添加
			// 			detection_num++
			// 			labels = append(labels, events.TargetInfos[j].Box)
			// 			break loopke
			// 		}
			// 	}
			// }
			//遍历
			//先统计所有人头
			for j := 0; j < len(events.TargetInfos); j++ {
				if events.TargetInfos[j].Score < 0.35 {
					continue
				}
				if events.TargetInfos[j].ClassID != 2 {
					continue
				}
				if len(LabelByte) < 1 {
					//空的区域,默认直接添加
					if !xianwangji_do_quchong(events.TargetInfos, events.TargetInfos[j].Box) { //去掉可能是安保和保洁的框
						detection_num++
						labels = append(labels, events.TargetInfos[j].Box)
					}
					continue
				}
				//一个区域满足即可
			loopke:
				for k := 0; k < len(LabelByte); k++ {
					// if protocol.IsContain(LabelByte[k], events.TargetInfos[j].Box) {
					if InDuobianxingWPointT(LabelByte[k], events.TargetInfos[j].Box) {
						if !xianwangji_do_quchong(events.TargetInfos, events.TargetInfos[j].Box) { //去掉可能是安保和保洁的框
							//添加
							detection_num++
							labels = append(labels, events.TargetInfos[j].Box)
						}
						break loopke
					}
				}
			}
			// //去扣掉人头
			// for j := 0; j < len(events.TargetInfos); j++ {
			// 	// if events.TargetInfos[j].ClassID != 2 {
			// 	// 	continue
			// 	// }
			// 	// if events.TargetInfos[j].Score < 0.40 {
			// 	// 	continue
			// 	// }
			// 	if events.TargetInfos[j].ClassID == 0 || events.TargetInfos[j].ClassID == 1 {
			// 		//判断人头与该矩形是否有交叉,有就扣掉这部分
			// 	loopke2:
			// 		for k := 0; k < len(labels); k++ {
			// 			if protocol.IsContain([]protocol.PointT{
			// 				protocol.PointT{X: labels[k][0], Y: labels[k][1]},
			// 				protocol.PointT{X: labels[k][2], Y: labels[k][1]},
			// 				protocol.PointT{X: labels[k][2], Y: labels[k][3]},
			// 				protocol.PointT{X: labels[k][0], Y: labels[k][3]},
			// 			}, events.TargetInfos[j].Box) {
			// 				detection_num--

			// 				break loopke2
			// 			}
			// 		}
			// 	}
			// }

			if detection_num < 0 {
				detection_num = 0
			}
			if ch == nil {
				ch = gmq.ToMqchan(para2)
			}
			var pushmessage protocol.MqSend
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
			pushmessage.Extend = u.Extend

			pushmessage.ModelID = u.CameraSceneLabelList[i].ModelID
			pushmessage.ModelCode = u.CameraSceneLabelList[i].ModelCode
			pushmessage.Labels = string(gall.EncodePack(labels))
			pushmessage.Result = strconv.Itoa(detection_num)
			pushmessage.TimeLocation = object_xwj.T.Unix()
			if ch != nil {
				err = ch.Publish("", queue, false, false, amqp.Publishing{
					Body: []byte(gall.EncodePack(pushmessage)),
				})
			}
		}
	}
}

type xwj_ryjq_cache_t struct {
	save  bool
	t     time.Time
	arrys [][]float64
}

type xwj_ryjq_t struct {
	cache    map[int]xwj_ryjq_cache_t //上传过的记录
	bufcache map[int]xwj_ryjq_cache_t //记录轨迹的cache
}

var xwj_ryjq_map map[string]xwj_ryjq_t = make(map[string]xwj_ryjq_t)
var xwj_ryjq_rw sync.RWMutex

func xianwangji_do_zh_ryjg(u *protocol.MqRec, ch *amqp.Channel, para2 any, queue string, value gstate.Image_Value, w, h int, t time.Time) {
	//结构化的数据
	object_ryjg, ok := value["ryjg"]
	if !ok {
		return
	}
	ryjg_events := protocol.TargetRec{}
	err := gall.DecodeCmd([]byte(object_ryjg.Object), &ryjg_events)
	if err != nil {
		return
	}
	//人头追踪的数据
	object_yhpOnly, ok := value["yhp_only"]
	if !ok {
		return
	}
	yhpOnly_events := protocol.TargetRec{}
	err = gall.DecodeCmd([]byte(object_yhpOnly.Object), &yhpOnly_events)
	if err != nil {
		return
	}
	loglog.Handler.Info("file %s object_ryjg.Object %s", u.Path, object_ryjg.Object)
	loglog.Handler.Info("file %s object_yhpOnly.Object %s", u.Path, object_yhpOnly.Object)
	// loglog.Handler.Info("ryjg_events %+v", ryjg_events)
	// loglog.Handler.Info("xwjtrack_events %+v", xwjtrack_events)

	xwj_ryjq_value_flag := false
	xwj_ryjq_rw.RLock()
	xwj_ryjq_value, xwj_ryjq_value_ok := xwj_ryjq_map[queue]
	xwj_ryjq_rw.RUnlock()
	if !xwj_ryjq_value_ok {
		xwj_ryjq_value.cache = make(map[int]xwj_ryjq_cache_t)
		xwj_ryjq_value.bufcache = make(map[int]xwj_ryjq_cache_t)
		xwj_ryjq_value_flag = true
	}
	var keliuByte [][]protocol.PointT
	//客流区域,假设有
	for i := 0; i < len(u.CameraSceneLabelList); i++ {
		if u.CameraSceneLabelList[i].ModelCode == "KLQY" {
			if u.CameraSceneLabelList[i].Labels != "" {
				gall.DecodeCmd([]byte(u.CameraSceneLabelList[i].Labels), &keliuByte)
			}
		}
	}
	//事件
	for i := 0; i < len(u.CameraSceneLabelList); i++ {
		//场景
		if u.CameraSceneLabelList[i].ModelCode == "CZKL" || u.CameraSceneLabelList[i].ModelCode == "JZKL" {
			//进站客流或者出站客流
			var LabelByte [][]protocol.PointT
			if u.CameraSceneLabelList[i].Labels != "" {
				gall.DecodeCmd([]byte(u.CameraSceneLabelList[i].Labels), &LabelByte)
			}
			//判断区域数量
			if len(LabelByte) != 1 {
				continue
			}
			//只需要两个点 起始和结束 指向的方向就是行进方向
			if len(LabelByte[0]) != 2 {
				continue
			}
			bisector := protocol.GetBisector(LabelByte[0], w, h)
			//初始化上报信息
			targetAttrs := protocol.TargetAttr{}
			targetAttrs.TargetInfos = make([]protocol.TargetInfo, 0)
			//判断是否进出
			for k := 0; k < ryjg_events.Num; k++ {
				//查找乘客
				if ryjg_events.TargetInfos[k].Score < 0.35 {
					continue
				}
				//查找是否在已上传过的队列
				_, foud_ok := xwj_ryjq_value.cache[ryjg_events.TargetInfos[k].Id]
				if foud_ok {
					continue
				}
				//查找
				tempbuf, foud_ok := xwj_ryjq_value.bufcache[ryjg_events.TargetInfos[k].Id]
				if foud_ok {
					if tempbuf.arrys[len(tempbuf.arrys)-1][0] != ryjg_events.TargetInfos[k].Box[0] {
						//和上一个值不相等
						//添加队列
						tempbuf.arrys = append(tempbuf.arrys, ryjg_events.TargetInfos[k].Box)
						tempbuf.t = t
						xwj_ryjq_value.bufcache[ryjg_events.TargetInfos[k].Id] = tempbuf
					}
				} else {
					tempbuf.arrys = make([][]float64, 0)
					tempbuf.arrys = append(tempbuf.arrys, ryjg_events.TargetInfos[k].Box)
					tempbuf.t = t
					xwj_ryjq_value.bufcache[ryjg_events.TargetInfos[k].Id] = tempbuf
				}
				tempbuf_arrys_len := len(tempbuf.arrys)
				if tempbuf_arrys_len > 1 {
					//判断和行人走向是否同向
					// if !protocol.IsWithin90Degrees(&protocol.PointT{X: LabelByte[0][1].X - LabelByte[0][0].X, Y: LabelByte[0][1].Y - LabelByte[0][0].Y},
					// 	&protocol.PointT{X: (tempbuf.arrys[tempbuf_arrys_len-1][0]+tempbuf.arrys[tempbuf_arrys_len-1][2])/2 - (tempbuf.arrys[0][0]+tempbuf.arrys[0][2])/2, Y: (tempbuf.arrys[tempbuf_arrys_len-1][1]+tempbuf.arrys[tempbuf_arrys_len-1][3])/2 - (tempbuf.arrys[0][1]+tempbuf.arrys[0][3])/2}) {
					// 	// loglog.Handler.Info()
					// 	continue
					// }
					// if tempbuf.arrys[tempbuf_arrys_len-1][0]-tempbuf.arrys[0][0] < float64(w/50) && tempbuf.arrys[tempbuf_arrys_len-1][1]-tempbuf.arrys[0][1] < float64(h/50) {
					// 	continue
					// }

					if !protocol.IsWithin90Degrees(&protocol.PointT{X: LabelByte[0][1].X - LabelByte[0][0].X, Y: LabelByte[0][1].Y - LabelByte[0][0].Y},
						&protocol.PointT{X: tempbuf.arrys[tempbuf_arrys_len-1][0] - tempbuf.arrys[0][0], Y: tempbuf.arrys[tempbuf_arrys_len-1][1] - tempbuf.arrys[0][1]}) {
						// loglog.Handler.Info()
						continue
					}
					if len(keliuByte) == 1 {
						//判断和客流区域是否有交叉
						if InDuobianxingWPointT(keliuByte[0], ryjg_events.TargetInfos[k].Box) {
							//找到和垂直线有交叉
							attr_info, attr_ok := protocol.FindAttr(&ryjg_events.TargetInfos[k], &yhpOnly_events)
							if attr_ok {
								//先记录下来,防止多次上报
								xwj_ryjq_value.cache[ryjg_events.TargetInfos[k].Id] = xwj_ryjq_cache_t{save: true, t: time.Now()}
								targetAttrs.Num++
								ryjg_events.TargetInfos[k].Attribute.Age = attr_info.Attribute.Age
								//ryjg_events.TargetInfos[k].FaceFeature = attr_info.FaceFeature //临时关闭
								targetAttrs.TargetInfos = append(targetAttrs.TargetInfos, ryjg_events.TargetInfos[k])

								loglog.Handler.Info("pushmessage.Result333 [%s] [%s]: %+v", u.CameraSceneLabelList[i].ModelCode, u.Path, tempbuf.arrys)
							} else {
								//没有符合年龄的参数
								xwj_ryjq_value.cache[ryjg_events.TargetInfos[k].Id] = xwj_ryjq_cache_t{save: true, t: time.Now()}
								targetAttrs.Num++
								targetAttrs.TargetInfos = append(targetAttrs.TargetInfos, ryjg_events.TargetInfos[k])

								loglog.Handler.Info("pushmessage.Result444 [%s] [%s]: %+v", u.CameraSceneLabelList[i].ModelCode, u.Path, tempbuf.arrys)
							}
						}
					} else {
						//判断和垂直线有交叉
						for l := 0; l < tempbuf_arrys_len-1; l++ {
							if areSegmentsIntersecting(
								bisector[0].X, bisector[0].Y,
								bisector[1].X, bisector[1].Y,
								(tempbuf.arrys[l][0]+tempbuf.arrys[l][2])/2, tempbuf.arrys[l][1],
								(tempbuf.arrys[l+1][0]+tempbuf.arrys[l+1][2])/2, tempbuf.arrys[l+1][3],
							) {
								// //先记录下来,防止多次上报  这个到底要什么时候上报呢
								// xwj_ryjq_value.cache[xwjtrack_events.TargetInfos[k].Id] = xwj_ryjq_cache_t{save: true, t: t}

								//找到和垂直线有交叉
								attr_info, attr_ok := protocol.FindAttr(&ryjg_events.TargetInfos[k], &yhpOnly_events)
								if attr_ok {
									//先记录下来,防止多次上报
									xwj_ryjq_value.cache[ryjg_events.TargetInfos[k].Id] = xwj_ryjq_cache_t{save: true, t: time.Now()}
									targetAttrs.Num++
									ryjg_events.TargetInfos[k].Attribute.Age = attr_info.Attribute.Age
									//ryjg_events.TargetInfos[k].FaceFeature = attr_info.FaceFeature //临时关闭
									targetAttrs.TargetInfos = append(targetAttrs.TargetInfos, ryjg_events.TargetInfos[k])

									loglog.Handler.Info("pushmessage.Result111 [%s] [%s]: %+v", u.CameraSceneLabelList[i].ModelCode, u.Path, tempbuf.arrys)
								} else {
									//没有符合年龄的参数
									xwj_ryjq_value.cache[ryjg_events.TargetInfos[k].Id] = xwj_ryjq_cache_t{save: true, t: time.Now()}
									targetAttrs.Num++
									targetAttrs.TargetInfos = append(targetAttrs.TargetInfos, ryjg_events.TargetInfos[k])
									loglog.Handler.Info("pushmessage.Result222 [%s] [%s]: %+v", u.CameraSceneLabelList[i].ModelCode, u.Path, tempbuf.arrys)
								}
								break
							}
						}
					}
				}
			}
			if targetAttrs.Num == 0 {
				continue
			}
			//这里统计上报数据
			if ch == nil {
				ch = gmq.ToMqchan(para2)
			}
			var pushmessage protocol.MqSend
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
			pushmessage.Extend = u.Extend

			pushmessage.ModelID = u.CameraSceneLabelList[i].ModelID
			pushmessage.ModelCode = u.CameraSceneLabelList[i].ModelCode
			// pushmessage.Result = string(gall.EncodePack(targetAttrs))
			pushmessage.Result = string(gall.EncodePack(map[string]any{
				"num":  strconv.Itoa(targetAttrs.Num),
				"list": targetAttrs.TargetInfos,
			}))
			pushmessage.TimeLocation = object_ryjg.T.Unix()
			if ch != nil {
				err = ch.Publish("", queue, false, false, amqp.Publishing{
					Body: []byte(gall.EncodePack(pushmessage)),
				})
			}
			loglog.Handler.Info("pushmessage.Result [%s] [%s]: %s", u.CameraSceneLabelList[i].ModelCode, pushmessage.Path, pushmessage.Result)
		}
	}

	if xwj_ryjq_value_flag {
		xwj_ryjq_rw.Lock()
		for temp_k, temp_v := range xwj_ryjq_value.cache {
			//删除不必要的数据
			if temp_v.t.Add(time.Minute * 3).Before(time.Now()) {
				delete(xwj_ryjq_value.cache, temp_k)
			}
		}
		for temp_k, temp_v := range xwj_ryjq_value.bufcache {
			//删除不必要的数据
			if temp_v.t.Add(time.Minute * 3).Before(time.Now()) {
				delete(xwj_ryjq_value.bufcache, temp_k)
			}
		}
		xwj_ryjq_map[queue] = xwj_ryjq_value
		xwj_ryjq_rw.Unlock()
	}
}
