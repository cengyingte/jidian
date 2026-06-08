package protocol

import (
	"bytes"
	"crypto/md5"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"snpack/gdo/gall"
	"strings"
	"time"
)

type AlarmBodyMsg struct {
	ParkNo     string `json:"parkno"`   //车场编号
	TaskDesc   string `json:"taskDesc"` //任务说明 违章车辆上报,消防门状态变化
	TaskType   int    `json:"taskType"` //默认140003
	DoorNumber int    `json:"doorNumber"`
	LevelId    int    `json:"levelId"` //任务等级 int 默认1
	WayNumber  int    `json:"wayNumber"`
	TaskClass  int    `json:"taskClass"` //消息大类 int 默认140
	TaskTitle  string `json:"taskTitle"` //任务标题说明 string   消防门打开,消防门关闭
	CreateDt   int64  `json:"createDt"`  //时间戳 long
	// CarPass    struct {
	// 	InPicFile  string `json:"inPicFile"`
	// 	OutPicFile string `json:"outPicFile"`
	// } `json:"carPass"`
	// CarPass string `json:"carPass"`
	// CarPassMsg CarPassMsg `json:"carPass"`
	CarPassMsg CarPassMsg `json:"carPass"`
}

type CarPassMsg struct {
	OutPicFile string `json:"outPicFile"`
	InPicFile  string `json:"inPicFile"`
}

type AlarmInfoMsg struct {
	AppId string `json:"appId"` //车场编号
	Ts    int64  `json:"ts"`    //时间戳
	Sign  string `json:"sign"`  //签名 md5加密 {appId}{ts}{secret}{body(JsonString)}
	// Body  string `json:"body"`  //body
	Body AlarmBodyMsg `json:"body"` //body
}

func Md5String(v string) string {
	d := []byte(v)
	m := md5.New()
	m.Write(d)
	return hex.EncodeToString(m.Sum(nil))
}

func EncodePackMd5(m interface{}) []byte {
	// d, _ := json.MarshalIndent(m, "", "")
	d, _ := json.Marshal(m)
	return d
}

func (m *AlarmInfoMsg) UpMd5(secret string) {

	// dataStr := fmt.Sprintf("{\"parkno\":\"%s\",\"taskDesc\":\"%s\",\"taskType\":%d,\"doorNumber\":%d,\"levelId\":%d,\"wayNumber\":%d,\"taskClass\":%d,\"taskTitle\":\"%s\",\"createDt\":%d}",
	// 	m.Body.ParkNo, m.Body.TaskDesc, m.Body.TaskType, m.Body.DoorNumber, m.Body.LevelId, m.Body.WayNumber, m.Body.TaskClass, m.Body.TaskTitle, m.Body.CreateDt)
	//dataStr := EncodePackMd5(string(EncodePackMd5(m.Body)))
	dataStr := EncodePackMd5(m.Body)
	fmt.Printf("dataStr: %s", dataStr)
	m.Sign = Md5String(fmt.Sprintf("%s%d%s%s", m.AppId, m.Ts, secret, string(dataStr)))
}

func EncodePackIndent(m interface{}) []byte {
	d, _ := json.MarshalIndent(m, "", "\t")
	return d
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

func Upload(url string, paras any) ([]byte, error) {

	payload := &bytes.Buffer{}
	payload.WriteString(string(gall.EncodePack(paras)))

	// 创建HTTP请求
	req, err := http.NewRequest(strings.ToUpper("post"), url, payload)
	if err != nil {
		return []byte{}, err
	}

	// for i := 0; i < len(gHttpReqPara.Headers); i++ {
	req.Header.Set("Content-Type", "application/json;charset=UTF-8")
	// }

	// loglog.Handler.Info("Body:%v", req.Body)
	// loglog.Handler.Info("Header:%v", req.Header.Clone())

	var client = &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			Dial:            TimeoutDialer(time.Second*20, time.Minute*2),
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
