package aipost

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"snpack/gdo/gall"
	"strconv"
	"strings"
	"time"
	"yldetection/models"
	"yldetection/models/mmmm"

	"gitee.com/wulalade/hwpack/loglog"
	"github.com/astaxie/beego/httplib"
)

type UploadPlat_Def struct {
	Base64      string `json:"base64"` //图片信息
	Code        string `json:"code"`   //imei唯一标识符
	EventTime   string `json:"eventTime"`
	Type        string `json:"type"` //
	Track       string `json:"track"`
	Ip          string `json:"ip"`
	CameraIp    string `json:"cameraIp"`
	AlarmState  string `json:"alarmState"`
	Description string `json:"description"`
	Labels      string `json:"labels"`
	BizData     string `json:"bizData"`
	Lnglat      string `json:"lnglat"`
	Timestamp   int64  `json:"timestamp"`

	Extern  string `json:"extern"`
	BigFlag bool   `json:"bigFlag"`

	Width  int `json:"width"`  //宽
	Height int `json:"height"` //高

	Events []Events_Def `json:"events"` //多事件上报接口
}

type BizData_Def struct {
	// EventId  uint   `json:"event_id"`
	EventId   string `json:"event_id"`
	Subevent  string `json:"subevent"`
	LocalName string `json:"localName"`
	Imei      string `json:"imei"` //imei唯一标识符
	EventTime string `json:"eventTime"`
	Timestamp int64  `json:"timestamp"`

	TaskId string `json:"taskId"`

	Points  string `gorm:"column:points;comment:区域点位" json:"points"`        //识别区域
	AllBoxs string `gorm:"column:allBoxs;comment:所有同类的识别点位" json:"allBoxs"` //所有同类点位
}

type Events_Def struct {
	Code       string    `json:"code"`                 //imei唯一标识符
	Box        []float64 `json:"box"`                  //位置信息
	Score      float64   `json:"score"`                //置信度
	PlateNO    string    `json:"plateNO,omitempty"`    //车牌号
	PlateColor string    `json:"plateColor,omitempty"` //车牌颜色
	Direct     int       `json:"direct"`
}

func UploadFile(urlAddr string, u interface{}) (string, error) {
	req := httplib.Post(urlAddr)
	req.SetTimeout(time.Second*10, time.Second*30)
	req.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
	req.JSONBody(u)
	return req.String()
}

func FloatToString(input_num float64) string {
	// to convert a float number to a string
	return strconv.FormatFloat(input_num, 'f', 8, 64)
}

func TimeoutDialer(cTimeout time.Duration, rwTimeout time.Duration) func(net, addr string) (c net.Conn, err error) {
	return func(netw, addr string) (net.Conn, error) {
		conn, err := net.DialTimeout(netw, addr, cTimeout)
		if err != nil {
			return nil, err
		}
		err = conn.SetDeadline(time.Now().Add(rwTimeout))
		return conn, err
	}
}

func upload(url string, paras any, aiPostTypeMapOneToOne []mmmm.AiPostTypeMapOneToOne) ([]byte, error) {

	payload := &bytes.Buffer{}
	payload.WriteString(string(gall.EncodePack(paras)))

	// 创建HTTP请求
	req, err := http.NewRequest(strings.ToUpper("post"), url, payload)
	if err != nil {
		return []byte{}, err
	}

	// for i := 0; i < len(gHttpReqPara.Headers); i++ {
	req.Header.Set("Content-Type", "application/json")
	//req.Header.Set("Authorization", "Bearer eyJhbGciOiJIUzUxMiJ9.eyJ1c2VySWQiOiJiYTc2YWE0OTI1N2I0YWVjYjFkNGZjZDVkYTY1YmJhNSIsImV4cCI6MTc3MjIwODAwMCwiaWF0IjoxNzM2MjQyMTA3fQ.YtFBi99SDjciqsjMV0Dcf1HLhaWXUQoVQO1AwJpyDflfiI_MhQsfQu0-zbY72o1t3NTcMHUtL7G01wYWJTp2bw")
	// req.Header.Set("token", "eyJhbGciOiJIUzUxMiJ9.eyJ1c2VySWQiOiJiYTc2YWE0OTI1N2I0YWVjYjFkNGZjZDVkYTY1YmJhNSIsImV4cCI6MTc3MjIwODAwMCwiaWF0IjoxNzM2MjQyMTA3fQ.YtFBi99SDjciqsjMV0Dcf1HLhaWXUQoVQO1AwJpyDflfiI_MhQsfQu0-zbY72o1t3NTcMHUtL7G01wYWJTp2bw")
	// req.Header.Set("token", "eyJhbGciOiJIUzUxMiJ9.eyJ1c2VySWQiOiJiYTc2YWE0OTI1N2I0YWVjYjFkNGZjZDVkYTY1YmJhNSIsImV4cCI6MTc2NzE5NjgwMCwiaWF0IjoxNzM2MzE3MjQwfQ.AWNBPWWDsY2s3K5wYDUTtMp-u0v-y8YdvXsiz6nQWGblq58Wb6kSn5V5QebB6V4GI10oPnUz0G5iRy1WgGnfTA")
	// req.Header.Set("token", "eyJhbGciOiJIUzUxMiJ9.eyJ1c2VySWQiOiJiYTc2YWE0OTI1N2I0YWVjYjFkNGZjZDVkYTY1YmJhNSIsImV4cCI6MTc2NzE5NjgwMCwiaWF0IjoxNzM2MzIxMDcxfQ.WF2u93O1LFPcWg8zEVIKZUWsUydgoslNMk2woRYuBd_SYWLCocJWTnxw48X7Ba8VeAe8Cv5LQVIlOJqKL0Ng_Q")

	if aiPostTypeMapOneToOne != nil {
		for i := 0; i < len(aiPostTypeMapOneToOne); i++ {
			req.Header.Set(aiPostTypeMapOneToOne[i].Key, aiPostTypeMapOneToOne[i].Value)
		}
	}
	// }

	// loglog.Handler.Info("Body:%v", req.Body)
	// loglog.Handler.Info("Header:%v", req.Header.Clone())

	var client = &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			// Dial:            TimeoutDialer(time.Second*20, time.Minute*2),
			Dial: TimeoutDialer(time.Second*20, time.Minute*3),
		},
	}
	// 执行请求
	resp, err := client.Do(req)
	if err != nil {
		return []byte{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return []byte{}, err
	}

	return body, nil
}

func do(aiPost *mmmm.AiPost, result *models.Result, aiPostTypeMapOneToOne []mmmm.AiPostTypeMapOneToOne) bool {

	var u UploadPlat_Def
	u.Code = handler.Imei
	if result.Imei != "" {
		u.Code = result.Imei
	}
	imgbytes, _ := os.ReadFile(result.ImgPath)
	u.Base64 = base64.StdEncoding.EncodeToString(imgbytes)
	if result.EventUnixMilli != 0 {
		u.EventTime = time.UnixMilli(result.EventUnixMilli).Format("2006-01-02 15:04:05")
		u.Timestamp = result.EventUnixMilli
	} else {
		u.EventTime = result.CreatedAt.Format("2006-01-02 15:04:05")
		u.Timestamp = result.CreatedAt.UnixMilli()
	}
	u.Type = result.Event

	u.Width = result.Width
	u.Height = result.Height

	u.BigFlag = result.BigFlag
	u.Extern = result.ExternMessage

	bizdata := BizData_Def{
		EventId:   result.EventId,
		Subevent:  result.SubEvent,
		LocalName: result.LocalName,
		Imei:      u.Code,
		EventTime: u.EventTime,
		Timestamp: u.Timestamp,
		AllBoxs:   result.AllBoxs,
		Points:    result.Points,
		TaskId:    result.TaskId,
	}
	bizdataBytes, _ := json.Marshal(bizdata)
	u.BizData = string(bizdataBytes)
	// u.BizData = strconv.Itoa(int(result.EventId))
	u.Ip = strconv.Itoa(int(result.UserID))
	u.AlarmState = "1"
	// u.Description = fmt.Sprintf("SCORE:%s-SUBEVENT:%s-", FloatToString(float64(result.Score)), result.SubEvent)
	u.Description = fmt.Sprintf("SCORE:%s_LASTGPS:%s,%s_SPEED/kph:%s_", FloatToString(float64(result.Score)), FloatToString(result.LastLongitude), FloatToString(result.LastLatitude), FloatToString(result.Speed*1.852))
	u.Lnglat = fmt.Sprintf("%s,%s", FloatToString(result.Longitude), FloatToString(result.Latitude))
	// res, err := UploadFile(aiPost.Url, u)

	results, results_len := models.ListResultsEventIdWithImagePath(1, 100, "", "", "", result.Event, result.ImgPath, result.AiSceneID)
	if results_len <= 1 {
		u.Labels = fmt.Sprintf("[[%d,%d,%d,%d]]", int(result.BoxX1), int(result.BoxY1), int(result.BoxX2), int(result.BoxY2))
	} else {
		u.Labels = "["
		for i := 0; i < int(results_len); i++ {
			u.Labels = u.Labels + fmt.Sprintf("[%d,%d,%d,%d]", int(results[i].BoxX1), int(results[i].BoxY1), int(results[i].BoxX2), int(results[i].BoxY2))
			if i+1 != int(results_len) {
				u.Labels = u.Labels + ","
			}
		}
		u.Labels = u.Labels + "]"
	}

	res, err := upload(aiPost.Url, u, aiPostTypeMapOneToOne)
	if err != nil {
		loglog.Handler.Warn("%s up unsuccessful type %v err: %v,%s", aiPost.Url, u.Type, err, res)
		return false
	} else {
		loglog.Handler.Info("%s up successful type %v err: %v,%s", aiPost.Url, u.Type, err, res)
	}
	//标志为成功
	if results_len <= 1 {
		result.ChangeUpFlag()
	} else {
		for i := 0; i < int(results_len); i++ {
			results[i].ChangeUpFlag()
		}
	}
	return true
}

func posttask(index_num uint) {
	aiPost, err := mmmm.GetAiPostByID(index_num)
	if err != nil {
		return
	}
	if aiPost.Used {
		return
	}
	loglog.Handler.Info("aiPost : %s ", aiPost.Url)
	aiPostTypeMapOneToOne := aiPost.Get()
	sendDuration := time.Second * 1
	sendDelay := time.NewTimer(sendDuration)
	defer sendDelay.Stop()
	for {
		select {
		case <-sendDelay.C:
			// one, err := models.GetResultByFlagOne(false)
			// one, err := models.GetResultByFlagOne(true)
			// one, err := models.GetResultByFlagWithPostIDOne(true, index_num)
			//只查询5秒前的数据
			one, err := models.GetResultByFlagWithPostIDWithTimeOne(true, index_num, time.Now().Add(-time.Second*5).Format(time.DateTime))
			if err == nil {
				do(aiPost, one, aiPostTypeMapOneToOne)
				sendDelay.Reset(sendDuration / 3)
				continue
			}
			sendDelay.Reset(sendDuration)
		}
	}
}
