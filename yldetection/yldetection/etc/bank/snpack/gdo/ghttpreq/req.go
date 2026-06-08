package ghttpreq

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"snpack/gdo/gall"
	"snpack/gdo/gdata"
	"snpack/gdo/gimage"
	"snpack/gdo/gstate"
	"strconv"
	"strings"
	"sync"
	"time"
	"yldetection/user/protocol"
)

var dowaitmut sync.Mutex

func dowait() {
	dowaitmut.Lock()

	go func() {
		time.Sleep(time.Second)
		dowaitmut.Unlock()
	}()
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

// // 公用一个连接
// var client = &http.Client{
// 	Transport: &http.Transport{
// 		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
// 		Dial:            TimeoutDialer(time.Second*20, time.Minute*2),
// 	},
// }

func getAutoBuffer(gHttpReqPara *GHttpReqPara_t, image gimage.Gimage) *bytes.Buffer {
	payload := &bytes.Buffer{}
	var tempString = []byte{}
	var img_value gstate.Image_Value = nil

	if len(gHttpReqPara.Params) != 0 {
		writer := multipart.NewWriter(payload)
		for i := 0; i < len(gHttpReqPara.Params); i++ {
			if strings.HasPrefix(gHttpReqPara.Params[i].Value, "{{") && strings.HasSuffix(gHttpReqPara.Params[i].Value, "}}") {
				wantValue := gHttpReqPara.Params[i].Value[2 : len(gHttpReqPara.Params[i].Value)-2]
				if wantValue == "base64" {
					jpgebyte, err := image.GetJpge()
					if err == nil {
						writer.WriteField(gHttpReqPara.Params[i].Name, base64.RawStdEncoding.EncodeToString(jpgebyte))
					}
				}
			} else {
				writer.WriteField(gHttpReqPara.Params[i].Name, gHttpReqPara.Params[i].Value)
			}
		}
		writer.Close()
	} else {
		var paras = make(map[string]any)
		for i := 0; i < len(gHttpReqPara.Bodys); i++ {
			if strings.HasPrefix(gHttpReqPara.Bodys[i].Value, "{{") && strings.HasSuffix(gHttpReqPara.Bodys[i].Value, "}}") {
				wantValue := gHttpReqPara.Bodys[i].Value[2 : len(gHttpReqPara.Bodys[i].Value)-2]
				if strings.Contains(wantValue, "->") {
					if len(tempString) == 0 || img_value == nil {
						img_value = image.GetValue()
						tempString = gall.EncodePackIndent(img_value)
					}
					//映射层
					set_value, err := gdata.FindValueByPath(tempString, wantValue)
					if err == nil {
						paras[gHttpReqPara.Bodys[i].Name] = set_value

						// if gHttpReqPara.Bodys[i].Name == "description" {
						// 	if todo, ok := set_value.(string); ok && !strings.HasSuffix(todo, "SCORE:") {
						// 		paras[gHttpReqPara.Bodys[i].Name] = "SCORE:0.6_" + todo
						// 	}
						// }
					} else {
						paras[gHttpReqPara.Bodys[i].Name] = gHttpReqPara.Bodys[i].Value
					}
				} else if wantValue == `base64` {
					jpgebyte, err := image.GetJpge()
					if err == nil {
						paras[gHttpReqPara.Bodys[i].Name] = base64.StdEncoding.EncodeToString(jpgebyte)
					} else {
						paras[gHttpReqPara.Bodys[i].Name] = gHttpReqPara.Bodys[i].Value
					}
				} else if wantValue == `listbase64` {
					jpgebyte, err := image.GetJpge()
					if err == nil {
						paras[gHttpReqPara.Bodys[i].Name] = []string{base64.StdEncoding.EncodeToString(jpgebyte)}
					} else {
						paras[gHttpReqPara.Bodys[i].Name] = gHttpReqPara.Bodys[i].Value
					}
				} else if wantValue == `width` {
					paras[gHttpReqPara.Bodys[i].Name] = image.GetWidth()
				} else if wantValue == `height` {
					paras[gHttpReqPara.Bodys[i].Name] = image.GetHeight()
				} else if wantValue == `time` {
					paras[gHttpReqPara.Bodys[i].Name] = image.GetTime().Format(time.DateTime)
				} else if wantValue == `eventTime` {
					paras[gHttpReqPara.Bodys[i].Name] = image.GetTime().Format(time.DateTime)
				} else if wantValue == `timestamp` {
					paras[gHttpReqPara.Bodys[i].Name] = image.GetTime().UnixMilli()
				} else if strings.Contains(wantValue, "labels") {
					// paras[gHttpReqPara.Bodys[i].Name] = image.GetTime().Format(time.DateTime)
					if len(tempString) == 0 || img_value == nil {
						img_value = image.GetValue()
						tempString = gall.EncodePackIndent(img_value)
					}
					if strings.Contains(wantValue, ",") {
						labels := "["
						arry := strings.Split(wantValue, ",")
						for i := 0; i < len(arry); i++ {
							send_arry := strings.Split(arry[i], ".")
							if len(send_arry) == 2 {
								allbyte, ok := img_value[send_arry[1]]
								if ok {
									u := protocol.TargetRec{}
									err := json.Unmarshal([]byte(allbyte.Object), &u)
									if err == nil {
										for j := 0; j < len(u.TargetInfos); j++ {
											if strings.HasSuffix(labels, "]") {
												labels = labels + ","
											}
											labels = labels + fmt.Sprintf("[%.6f,%.6f,%.6f,%.6f]",
												u.TargetInfos[j].Box[0],
												u.TargetInfos[j].Box[1],
												u.TargetInfos[j].Box[2],
												u.TargetInfos[j].Box[3])
										}
									}
								}
							}
						}
						labels = labels + "]"
						paras[gHttpReqPara.Bodys[i].Name] = labels
					} else {
						labels := "["
						send_arry := strings.Split(wantValue, ".")
						if len(send_arry) == 2 {
							allbyte, ok := img_value[send_arry[1]]
							if ok {
								u := protocol.TargetRec{}
								err := json.Unmarshal([]byte(allbyte.Object), &u)
								if err == nil {
									for j := 0; j < len(u.TargetInfos); j++ {
										if strings.HasSuffix(labels, "]") {
											labels = labels + ","
										}
										labels = labels + fmt.Sprintf("[%.6f,%.6f,%.6f,%.6f]",
											u.TargetInfos[j].Box[0],
											u.TargetInfos[j].Box[1],
											u.TargetInfos[j].Box[2],
											u.TargetInfos[j].Box[3])
									}
								}
							}
						}
						labels = labels + "]"
						paras[gHttpReqPara.Bodys[i].Name] = labels
					}
				} else {
					if len(tempString) == 0 || img_value == nil {
						img_value = image.GetValue()
						tempString = gall.EncodePackIndent(img_value)
					}
					if img_value != nil {
						set_value, res := img_value[gHttpReqPara.Bodys[i].Value[2:len(gHttpReqPara.Bodys[i].Value)-2]]
						if res {
							paras[gHttpReqPara.Bodys[i].Name] = set_value
						} else {
							paras[gHttpReqPara.Bodys[i].Name] = gHttpReqPara.Bodys[i].Value
						}
					} else {
						paras[gHttpReqPara.Bodys[i].Name] = gHttpReqPara.Bodys[i].Value
					}
				}
			} else if strings.HasPrefix(gHttpReqPara.Bodys[i].Value, "#") && strings.HasSuffix(gHttpReqPara.Bodys[i].Value, "#") {
				main_str := gHttpReqPara.Bodys[i].Value[1 : len(gHttpReqPara.Bodys[i].Value)-1]
				arry := strings.Split(main_str, "#")
				if len(arry) == 2 {
					if arry[0] == "bool" {
						set_value, _ := strconv.ParseBool(arry[1])
						paras[gHttpReqPara.Bodys[i].Name] = set_value
					} else if arry[0] == "int" {
						set_value, _ := strconv.Atoi(arry[1])
						paras[gHttpReqPara.Bodys[i].Name] = set_value
					} else if arry[0] == "float" {
						set_value, _ := strconv.ParseFloat(arry[1], 64)
						paras[gHttpReqPara.Bodys[i].Name] = set_value
					} else {
						paras[gHttpReqPara.Bodys[i].Name] = gHttpReqPara.Bodys[i].Value
					}
				} else {
					paras[gHttpReqPara.Bodys[i].Name] = gHttpReqPara.Bodys[i].Value
				}
			} else {
				if gHttpReqPara.Bodys[i].Name == `openai_content_text` {
					//特殊处理
					jpgebytebyte64 := ""
					jpgebyte, err := image.GetJpgeSize(900, 900)
					if err == nil {
						jpgebytebyte64 = base64.StdEncoding.EncodeToString(jpgebyte)
						// os.WriteFile("/home/xmrbi/data/1.jpg", jpgebyte, 0x666)
					}
					var message []Messages
					message = append(message, Messages{
						Role: "user",
						MessagesContent: []MessagesContent{
							{ContentType: "text", Text: gHttpReqPara.Bodys[i].Value},
							{ContentType: "image_url", ImageURL: ImageURL{URL: fmt.Sprintf("data:image/jpeg;base64,%s", jpgebytebyte64)}},
						},
					})
					paras["messages"] = message
					//每秒只能执行一次这个请求
					dowait()
					// loglog.Handler.Info("paras %v", paras)
				} else {
					paras[gHttpReqPara.Bodys[i].Name] = gHttpReqPara.Bodys[i].Value
				}
			}
		}
		// parasbyte, _ := json.Marshal(paras)
		// payload.WriteString(string(parasbyte))

		// for k, v := range paras {
		// 	if k != "base64" && k != "listbase64" {
		// 		loglog.Handler.Info("k:%v,v:%v", k, v)
		// 	}
		// }
		payload.WriteString(string(gall.EncodePack(paras)))

		// loglog.Handler.Info("payload:%v", payload)
	}
	return payload
}

func upload(gHttpReqPara *GHttpReqPara_t, image gimage.Gimage) ([]byte, error) {

	payload := getAutoBuffer(gHttpReqPara, image)

	// 创建HTTP请求
	req, err := http.NewRequest(strings.ToUpper(gHttpReqPara.Method), gHttpReqPara.Url, payload)
	if err != nil {
		return []byte{}, err
	}

	for i := 0; i < len(gHttpReqPara.Headers); i++ {
		req.Header.Set(gHttpReqPara.Headers[i].Name, gHttpReqPara.Headers[i].Value)
	}

	// loglog.Handler.Info("Body:%v", req.Body)
	// loglog.Handler.Info("Url:%v", gHttpReqPara.Url)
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
