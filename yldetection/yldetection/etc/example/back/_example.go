package main

import (
	"fmt"
	"image"
	"os"
	"snpack/gcv"
	"snpack/gdo/gall"
	"snpack/gdo/gall/gmubiaojiance"
	"snpack/gdo/gdata"
	"snpack/gdo/gfilterate"
	"snpack/gdo/gimage"
	"snpack/gdo/gimage/imagenormal"
	"snpack/gdo/gvideo/videonormal"
	"strconv"
	"strings"
	"time"
	"yldetection/models"
	"yldetection/user/protocol"
	subcontractupload "yldetection/user/subcontractUpload"
	"yldetection/work/aipost"
	"yldetection/work/zlm"

	"gitee.com/wulalade/hwpack/loglog"
	"gitee.com/wulalade/hwpack/utils"
)

var classes []string = []string{
	"person", "bicycle", "car", "motorcycle", "airplane",
	"bus", "train", "truck", "boat", "traffic light",
	"fire hydrant", "stop sign", "parking meter",
	"bench", "bird", "cat", "dog", "horse",
	"sheep", "cow", "elephant", "bear", "zebra",
	"giraffe", "backpack", "umbrella", "handbag", "tie",
	"suitcase", "frisbee", "skis", "snowboard", "sports ball",
	"kite", "baseball bat", "baseball glove", "skateboard", "surfboard",
	"tennis racket", "bottle", "wine glass", "cup", "fork",
	"knife", "spoon", "bowl", "banana", "apple",
	"sandwich", "orange", "broccoli", "carrot", "hot dog",
	"pizza", "donut", "cake", "chair", "couch",
	"potted plant", "bed", "dining table", "toilet", "tv",
	"laptop", "mouse", "remote", "keyboard", "cell phone",
	"microwave", "oven", "toaster", "sink", "refrigerator",
	"book", "clock", "vase", "scissors", "teddy bear",
	"hair drier", "toothbrush"}

// func AutoDo(url string, versionInfo *models.VersionInfo) {

//		err, firmwareVersion := autogetversion.GetNewVersion(
//			url,
//			versionInfo.AppName,
//			"linux",
//			versionInfo.Hardware,
//			"",
//		)
//		if err != nil {
//			loglog.Handler.Warn("err : %v", err)
//			return
//		}
//		if firmwareVersion.FileURL == "" {
//			loglog.Handler.Warn("FileURL 为空")
//			return
//		}
//		if autogetversion.CompareVersion(versionInfo.Software, firmwareVersion.Version) {
//			err = autogetversion.DownNewVersion(firmwareVersion.FileURL, utils.GetWorkPath()+"/etc/shell/", firmwareVersion.FileName)
//			if err != nil {
//				loglog.Handler.Info("%s DownNewVersion err %v", firmwareVersion.FileURL, err)
//				return
//			}
//			//执行安装脚本
//			loglog.Handler.Info("%s upto %s, err %v", versionInfo.Software, firmwareVersion.Version, err)
//			// exe := exec.Command(utils.GetWorkPath() + "/etc/shell/" + "upload.sh")
//			// exe.Start()
//		} else {
//			loglog.Handler.Info("%s >= %s,不需要更新", versionInfo.Software, firmwareVersion.Version)
//		}
//	}
func GetImagePath(user_id uint) string {

	path := utils.GetWorkPath()
	path2 := fmt.Sprintf("/%s/", "cache")
	if _, err := os.Stat(path + path2); os.IsNotExist(err) {
		//创建目录
		os.MkdirAll(path+path2, os.ModePerm)
	}

	return fmt.Sprintf("%s/%d.jpg", path+path2, user_id)
	// return ""
}
func GetImageAlarePath(nowtime time.Time, user_id uint) string {

	path := utils.GetWorkPath()
	path2 := fmt.Sprintf("/%s/%d/", "opensave", user_id)
	if _, err := os.Stat(path + path2); os.IsNotExist(err) {
		//创建目录
		os.MkdirAll(path+path2, os.ModePerm)
	}

	return fmt.Sprintf("%s/%s.jpg", path+path2, strings.Replace(nowtime.Format("20060102_150405.000"), ".", "_", -1))
	// return ""
}
func GetImageNoAlarePath(nowtime time.Time, user_id uint) string {

	path := utils.GetWorkPath()
	path2 := fmt.Sprintf("/%s/%d/", "closesave", user_id)
	if _, err := os.Stat(path + path2); os.IsNotExist(err) {
		//创建目录
		os.MkdirAll(path+path2, os.ModePerm)
	}

	return fmt.Sprintf("%s/%s.jpg", path+path2, strings.Replace(nowtime.Format("20060102_150405.000"), ".", "_", -1))
	// return ""
}

func GetImagePersonPath(nowtime time.Time, user_id uint) string {

	path := utils.GetWorkPath()
	path2 := fmt.Sprintf("/%s/%d/", "person", user_id)
	if _, err := os.Stat(path + path2); os.IsNotExist(err) {
		//创建目录
		os.MkdirAll(path+path2, os.ModePerm)
	}

	return fmt.Sprintf("%s/%s.jpg", path+path2, strings.Replace(nowtime.Format("20060102_150405.000"), ".", "_", -1))
	// return ""
}

type CameraInfo struct {
	ID         uint       `json:"id"`         //num
	Url        string     `json:"url"`        //地址
	Points     [4]float64 `json:"points"`     //0,0,100,100
	Imei       string     `json:"imei"`       //唯一标识符
	ParkNo     string     `json:"parkNo"`     //车场编号
	DoorNo     int        `json:"doorNo"`     //门号
	LaneNo     int        `json:"laneNo"`     //道号
	Compare    string     `json:"compare"`    //格式 00:00-etc/compare/{id}/1.jpg,18:00-etc/compare/{id}/2.jpg
	Score      float64    `json:"score"`      //对比的分数
	UsedStream bool       `json:"usedStream"` //使用视频流

	Secret  string `json:"secret"`  //密钥
	PostUrl string `json:"postUrl"` //上传地址
}

func postMessage(cameraInfo CameraInfo, timenow time.Time, message string, path string) {
	if cameraInfo.PostUrl == "" || cameraInfo.Secret == "" {
		return
	}

	var alarmBodyMsg protocol.AlarmBodyMsg
	alarmBodyMsg.ParkNo = cameraInfo.ParkNo
	alarmBodyMsg.DoorNumber = cameraInfo.DoorNo
	alarmBodyMsg.WayNumber = cameraInfo.LaneNo
	alarmBodyMsg.TaskDesc = "消防门状态变化"
	alarmBodyMsg.TaskType = 14003
	alarmBodyMsg.LevelId = 1
	alarmBodyMsg.TaskClass = 140
	alarmBodyMsg.TaskTitle = message
	alarmBodyMsg.CreateDt = timenow.UnixMicro()
	alarmBodyMsg.CarPassMsg.InPicFile = path

	var alarmInfoMsg protocol.AlarmInfoMsg
	alarmInfoMsg.AppId = alarmBodyMsg.ParkNo
	alarmInfoMsg.Ts = alarmBodyMsg.CreateDt
	alarmInfoMsg.Body = alarmBodyMsg

	alarmInfoMsg.UpMd5(cameraInfo.Secret)

	res, err := protocol.Upload(cameraInfo.PostUrl, (alarmInfoMsg))
	loglog.Handler.Info("post[%s], message [%s],err %v,res %s", cameraInfo.PostUrl, protocol.EncodePackIndent(alarmInfoMsg), err, string(res))
}

func findjpg(compare string) []string {
	if strings.Contains(compare, ",") {
		return strings.Split(compare, ",")
	}
	return []string{compare}
}

func getavg(all []float64) float64 {
	total := float64(0)
	for i := 0; i < len(all); i++ {
		total = all[i] + total
	}
	if len(all) == 0 {
		return total
	}
	return total / float64(len((all)))
}

func task(url string, cameraInfo CameraInfo) {
	loglog.Handler.Info("id[%d],url[%s] 启动", cameraInfo.ID, cameraInfo.Url)
	last_alarm := false
	first_alarm := true
	err_num := 0
	mats := []gcv.Mat{}
	files := findjpg(cameraInfo.Compare)
	for i := 0; i < len(files); i++ {
		mat := gcv.IMRead(files[i], gcv.IMReadUnchanged)
		mats = append(mats, mat)
	}
	push_chan := make(chan gimage.Gimage, gimage.Gimage_Cache)
	var points []protocol.PointT = []protocol.PointT{{X: cameraInfo.Points[0], Y: cameraInfo.Points[1]}, {X: cameraInfo.Points[2], Y: cameraInfo.Points[3]}, {X: cameraInfo.Points[2], Y: cameraInfo.Points[3]}, {X: cameraInfo.Points[2], Y: cameraInfo.Points[1]}}
	newModel := gmubiaojiance.NewHandler("2", "/home/xmrbi/data/yldetection/etc/bank/mubiao/yolov8m.transd.onnx", int(cameraInfo.ID), 0, push_chan, nil, 0, 0)
	//          gmubiaojiance.NewHandler(aiTask.aiModel.Code, aiTask.aiModel.AiModelType.Path, int(aiTask.aiModelLabel.ID), 0, last.dst, nil, 0, aiTask.aiModelLabel.ImageType)
	gdata.NewHandler("3", newModel.GetChan(), nil, false, nil, func(id string, img gimage.Gimage, para any) bool {
		value := img.GetValue()
		//这里做比较
		object2, ok := value["2"]
		if !ok {
			return true
		}
		exit := false
		events := protocol.TargetRec{}
		gall.DecodeCmd([]byte(object2.Object), &events)
		for j := 0; j < len(events.TargetInfos); j++ {
			if events.TargetInfos[j].ClassID != 0 {
				continue
			}
			if events.TargetInfos[j].Score < 0.55 {
				continue
			}
			if protocol.IsContain(points, events.TargetInfos[j].Box) {
				exit = true
				break
			}
		}
		if exit {
			loglog.Handler.Info("id[%d],url[%s] 有人经过,过滤", cameraInfo.ID, cameraInfo.Url)
			// path := GetImagePersonPath(img.GetTime(), cameraInfo.ID)
			// img.SaveImage(path)
			return false
		}
		//这里进行多张图的对比,需要全部图片都比指定的图片要小
		alarm := true
		scores := []float64{}
		p := img.GetP().(*gcv.Mat)
		if p.Empty() {
			loglog.Handler.Info("id[%d],url[%s] 获取图片失败", cameraInfo.ID, cameraInfo.Url)
			return false
		}
		rows := p.Rows()
		cols := p.Cols()
		if rows < int(cameraInfo.Points[1]) || rows < int(cameraInfo.Points[3]) || cols < int(cameraInfo.Points[0]) || cols < int(cameraInfo.Points[2]) {
			loglog.Handler.Info("id[%d],url[%s] 获取图片尺寸异常", cameraInfo.ID, cameraInfo.Url)
			return false
		}
		for i := 0; i < len(mats); i++ {
			roi := image.Rect(int(cameraInfo.Points[0]), int(cameraInfo.Points[1]), int(cameraInfo.Points[2]), int(cameraInfo.Points[3]))
			image1 := p.Region(roi)
			defer image1.Close()
			image2 := mats[i].Region(roi)
			defer image2.Close()
			// score := gcv.ComputeSsim(p, &mats[i])
			score := gcv.ComputeSsim(&image1, &image2)
			loglog.Handler.Info("id[%d],url[%s] score %v", cameraInfo.ID, cameraInfo.Url, score)
			scores = append(scores, score)
		}
		avg := getavg(scores)
		if avg > cameraInfo.Score {
			alarm = false
		}
		loglog.Handler.Info("id[%d],url[%s] avg score %v", cameraInfo.ID, cameraInfo.Url, avg)

		maxmats := len(mats)
		if maxmats != 0 && alarm {
			//异常报警累计
			err_num++
			loglog.Handler.Info("id[%d],url[%s] err_num %d", cameraInfo.ID, cameraInfo.Url, err_num)
			if err_num > 10 && !last_alarm {
				// if err_num > 10*5 && !last_alarm {
				path := GetImageAlarePath(img.GetTime(), cameraInfo.ID)
				//确定被打开,记录
				loglog.Handler.Info("id[%d],url[%s] 超过10次,门被打开 saveto %s", cameraInfo.ID, cameraInfo.Url, path)
				img.SaveImage(path)
				last_alarm = true

				//推送到后台
				result := models.Result{
					PostID:  1,
					EventId: "", //这里和有追踪的不同
					Event:   "xfm_open",
					BoxX1:   cameraInfo.Points[0],
					BoxY1:   cameraInfo.Points[1],
					BoxX2:   cameraInfo.Points[2],
					BoxY2:   cameraInfo.Points[3],
					Score:   avg,
					ImgPath: path,
					Imei:    cameraInfo.Imei,
				}
				output := ""
				if path != "" {
					out_name := strconv.Itoa(int(cameraInfo.ID)) + "_" + strings.Replace(img.GetTime().Format("20060102_150405.000"), ".", "_", -1) + ".jpg"
					_, output = subcontractupload.PutOssOther(strconv.Itoa(int(cameraInfo.ID)), "", path, "", out_name, out_name, out_name, ".jpg")
					loglog.Handler.Info("id[%d],url[%s] 超过10次,门被打开 saveto %s", cameraInfo.ID, cameraInfo.Url, output)
				}
				go result.Create()
				go postMessage(cameraInfo, img.GetTime(), "消防门打开", output)
			}
		} else {
			if last_alarm || first_alarm {
				path := GetImageNoAlarePath(img.GetTime(), cameraInfo.ID)
				loglog.Handler.Info("id[%d],url[%s] 门关闭 saveto %s", cameraInfo.ID, cameraInfo.Url, path)
				img.SaveImage(path)
				last_alarm = false
				//置为否,已上传了一次了
				first_alarm = false

				//推送到后台
				result := models.Result{
					PostID:  1,
					EventId: "", //这里和有追踪的不同
					Event:   "xfm_close",
					BoxX1:   cameraInfo.Points[0],
					BoxY1:   cameraInfo.Points[1],
					BoxX2:   cameraInfo.Points[2],
					BoxY2:   cameraInfo.Points[3],
					Score:   avg,
					ImgPath: path,
					Imei:    cameraInfo.Imei,
				}
				if path != "" {
					out_name := strconv.Itoa(int(cameraInfo.ID)) + "_" + strings.Replace(img.GetTime().Format("20060102_150405.000"), ".", "_", -1) + ".jpg"
					_, output := subcontractupload.PutOssOther(strconv.Itoa(int(cameraInfo.ID)), "", path, "", out_name, out_name, out_name, ".jpg")
					loglog.Handler.Info("id[%d],url[%s] 门关闭 saveto %s", cameraInfo.ID, cameraInfo.Url, output)
				}
				go result.Create()
				// go postMessage(cameraInfo, img.GetTime(), "消防门关闭")
			}
			err_num = 0
		}

		return false
	})

	if cameraInfo.UsedStream {
		gtask := videonormal.NewVideo(url, nil)
		gfilterate.NewHandler("0", gtask.GetChan(), push_chan, false, nil, 25*5, "")
		gtask.Start()
	} else {
		lastCacheSave := time.Now().Add(-time.Minute * 5)
		for {
			ok, res := zlm.ZlmSnap(url, 30, 0)
			if ok && len(res) > 0 {
				img, _ := gcv.IMDecode(res, gcv.IMReadUnchanged)
				var send gimage.Gimage
				send = imagenormal.NewImageFromGcv(&img, -1)
				if lastCacheSave.Add(time.Minute * 3).Before(send.GetTime()) {
					//删除图片
					os.Remove(GetImagePath(cameraInfo.ID))
					send.SaveImage(GetImagePath(cameraInfo.ID))
					lastCacheSave = send.GetTime()
				}
				push_chan <- send
			} else {
				loglog.Handler.Info("get [%s] err : %s", url, string(res))
			}
			time.Sleep(time.Second * 5)
		}
	}

}

func main() {
	filepath := utils.GetWorkPath() + "/file.txt"
	filebyte, err := os.ReadFile(filepath)
	if err != nil {
		loglog.Handler.Info("open %s is err %v", filepath, err)
		return
	}
	var u []CameraInfo
	err = protocol.DecodeCmd(filebyte, &u)
	if err != nil {
		loglog.Handler.Info("des %s is err %v", filepath, err)
		return
	}
	for i := 0; i < len(u); i++ {
		go task(u[i].Url, u[i])
	}

	aipost.Run()

	select {}
	// for i := 0; i < len(classes); i++ {
	// 	fmt.Printf("key[%d] %s\n", i, classes[i])
	// }
	// err, firmwareVersion := autogetversion.GetNewVersion(
	// 	"http://172.16.186.54:3000/xmrbi-jee-vue/dmms/firmwareVersion/queryFirmwareVersion",
	// 	"yldetection",
	// 	"linux",
	// 	"t4amd64",
	// 	//"orinnx",
	// 	"",
	// )
	// if err != nil {
	// 	return
	// }
	// fmt.Printf("firmwareVersion %+v\n", firmwareVersion)
	// nowVersion := "00.01.08"
	// if autogetversion.CompareVersion(nowVersion, firmwareVersion.Version) {
	// 	fmt.Printf("%s < %s\n", nowVersion, firmwareVersion.Version)
	// 	if firmwareVersion.FileURL != "" {
	// 		autogetversion.DownNewVersion(firmwareVersion.FileURL, "./", firmwareVersion.FileName)
	// 	}
	// } else {
	// 	fmt.Printf("%s >= %s\n", nowVersion, firmwareVersion.Version)
	// }
	// var versionInfo models.VersionInfo
	// versionInfo.Read()
	// versionInfo.AppName = "yldetection"
	// versionInfo.Hardware = "t4amd64"
	// versionInfo.Software = "00.01.08"
	// AutoDo("http://172.16.186.54:3000/xmrbi-jee-vue/dmms/firmwareVersion/queryFirmwareVersion", &versionInfo)
	return
	// aiScenes, err := mmmm.GetAiSceneAll(true)
	// if err == nil {
	// 	loglog.Handler.Info("aiScenes %+v", len(aiScenes))
	// }
	// var aiPost mmmm.AiPost
	// aiPost.Url = "http://172.16.180.64:8084/xmrbi-jee-vue/open/api/terminal-event"
	// aiPost.PostType = ""
	// // aiPost.WhenReport = (mmmm.WHENREPORTTYPE_FIRST)
	// aiPost.Create()

	// var aiModel mmmm.AiModel
	// aiModel.BaseType = (mmmm.BASETYPE_MODEL)
	// // aiModel.AiModelType.Path = "/home/xmrbi/data/infers/workspace/yolov8m_pothole_crack.transd.onnx"
	// aiModel.AiModelType.Path = "/home/xmrbi/data/yldetection/etc/bank/snpack/yolov8m_pothole_crack.transd.onnx"
	// aiModel.Code = "lmbh"
	// aiModel.Name = "路面病害"
	// aiModel.Set([]mmmm.AiModelTypeMapOneToOne{
	// 	{Key: 0, Value: "pothole", Remarks: "坑洼", Score: 0.6, PostId: 1, WhenReport: mmmm.WHENREPORTTYPE_FIRST},
	// 	{Key: 1, Value: "crack", Remarks: "裂纹", Score: 0.6, PostId: 1, WhenReport: mmmm.WHENREPORTTYPE_FIRST},
	// })
	// aiModel.Version = "00.00.00"
	// aiModel.Create()

	// var aiModel2 mmmm.AiModel
	// aiModel2.BaseType = (mmmm.BASETYPE_MODEL)
	// aiModel2.AiModelType.Path = "/home/xmrbi/data/yldetection/etc/bank/snpack/yolov8s_water.onnx"
	// aiModel2.Code = "hblj"
	// aiModel2.Name = "海边垃圾"
	// aiModel2.Set([]mmmm.AiModelTypeMapOneToOne{
	// 	{Key: 0, Value: "bottles", Remarks: "瓶子", Score: 0.6, PostId: 1, WhenReport: mmmm.WHENREPORTTYPE_FIRST},
	// 	{Key: 1, Value: "hardplastic", Remarks: "硬塑料", Score: 0.6, PostId: 1, WhenReport: mmmm.WHENREPORTTYPE_FIRST},
	// 	{Key: 2, Value: "masks", Remarks: "面具", Score: 0.6, PostId: 1, WhenReport: mmmm.WHENREPORTTYPE_FIRST},
	// 	{Key: 3, Value: "polystyrene", Remarks: "聚苯乙烯", Score: 0.6, PostId: 1, WhenReport: mmmm.WHENREPORTTYPE_FIRST},
	// 	{Key: 4, Value: "softplastic", Remarks: "软塑料", Score: 0.6, PostId: 1, WhenReport: mmmm.WHENREPORTTYPE_FIRST},
	// })
	// aiModel2.Version = "00.00.00"
	// aiModel2.Create()

	// var aiModel3 mmmm.AiModel
	// aiModel3.BaseType = (mmmm.BASETYPE_CAMERA)
	// aiModel3.AiCameraType.ConnectType = 0
	// aiModel3.AiCameraType.Rtsp = "rtsp://testuser2:xmrbi-123@192.168.175.43:554/Streaming/Channels/101"
	// aiModel3.Code = "camera1"
	// aiModel3.Name = "摄像头1"
	// aiModel3.Create()

	// var aiModel4 mmmm.AiModel
	// aiModel4.BaseType = (mmmm.BASETYPE_DATA)
	// aiModel4.Code = "data"
	// aiModel4.Name = "数据后处理"
	// aiModel4.Create()

	// // read, err := mmmm.GetAiModelByID(1)
	// // if err == nil {
	// // 	fmt.Printf("%+v", read)
	// // }
	// var aiScene mmmm.AiScene
	// aiScene.Create()

	// var aiModelLabel mmmm.AiModelLabel
	// aiModelLabel.AiModelID = 1
	// aiModelLabel.Num = 2
	// aiModelLabel.AiSceneID = 1
	// aiModelLabel.Create()

	// var aiModelLabel2 mmmm.AiModelLabel
	// aiModelLabel2.AiModelID = 2
	// aiModelLabel2.Num = 3
	// aiModelLabel2.AiSceneID = 1
	// aiModelLabel2.Create()

	// var aiModelLabel3 mmmm.AiModelLabel
	// aiModelLabel3.AiModelID = 3
	// aiModelLabel3.Num = 1
	// aiModelLabel3.AiSceneID = 1
	// aiModelLabel3.Create()

	// var aiModelLabel4 mmmm.AiModelLabel
	// aiModelLabel4.AiModelID = 4
	// aiModelLabel4.Num = 4
	// aiModelLabel4.AiSceneID = 1
	// aiModelLabel4.Create()

	// // var aiSceneAiModelLabels mmmm.AiSceneAiModelLabels
	// // aiSceneAiModelLabels.AiModelLabelID = 2
	// // aiSceneAiModelLabels.AiSceneID = 1
	// // aiSceneAiModelLabels.Order = 1
	// // aiSceneAiModelLabels.Create()

	// // var aiSceneAiModelLabels2 mmmm.AiSceneAiModelLabels
	// // aiSceneAiModelLabels2.AiModelLabelID = 1
	// // aiSceneAiModelLabels2.AiSceneID = 1
	// // aiSceneAiModelLabels2.Order = 2
	// // aiSceneAiModelLabels2.Create()

	// aiScenes2, err := mmmm.GetAiSceneAll(true)
	// if err == nil {
	// 	loglog.Handler.Info("aiScenes2 : %+v,aiScenes2 : %+v", len(aiScenes2), aiScenes2)
	// }

}
