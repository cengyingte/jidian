package gselect

import (
	"fmt"
	"snpack/gdo/gimage"
	"strings"

	"gitee.com/wulalade/hwpack/loglog"
)

// func TimeoutDialer(cTimeout time.Duration, rwTimeout time.Duration) func(net, addr string) (c net.Conn, err error) {
// 	return func(netw, addr string) (net.Conn, error) {
// 		conn, err := net.DialTimeout(netw, addr, cTimeout)
// 		if err != nil {
// 			return nil, err
// 		}
// 		err = conn.SetDeadline(time.Now().Add(rwTimeout))
// 		return conn, err
// 	}
// }

// // 公用一个连接
// var client = &http.Client{
// 	Transport: &http.Transport{
// 		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
// 		Dial:            TimeoutDialer(time.Second*20, time.Minute*2),
// 	},
// }

// func getAutoBuffer(gHttpReqPara *GHttpReqPara_t, image gimage.Gimage) *bytes.Buffer {
// 	payload := &bytes.Buffer{}
// 	var tempString = []byte{}
// 	var img_value gstate.Image_Value = nil

// 	if len(gHttpReqPara.Params) != 0 {
// 		writer := multipart.NewWriter(payload)
// 		for i := 0; i < len(gHttpReqPara.Params); i++ {
// 			if strings.HasPrefix(gHttpReqPara.Params[i].Value, "{{") && strings.HasSuffix(gHttpReqPara.Params[i].Value, "}}") {
// 				wantValue := gHttpReqPara.Bodys[i].Value[2 : len(gHttpReqPara.Bodys[i].Value)-2]
// 				if wantValue == "base64" {
// 					jpgebyte, err := image.GetJpge()
// 					if err == nil {
// 						writer.WriteField(gHttpReqPara.Params[i].Name, base64.RawStdEncoding.EncodeToString(jpgebyte))
// 					}
// 				}
// 			} else {
// 				writer.WriteField(gHttpReqPara.Params[i].Name, gHttpReqPara.Params[i].Value)
// 			}
// 		}
// 		writer.Close()
// 	} else {
// 		var paras = make(map[string]any)
// 		for i := 0; i < len(gHttpReqPara.Bodys); i++ {
// 			if strings.HasPrefix(gHttpReqPara.Bodys[i].Value, "{{") && strings.HasSuffix(gHttpReqPara.Bodys[i].Value, "}}") {
// 				wantValue := gHttpReqPara.Bodys[i].Value[2 : len(gHttpReqPara.Bodys[i].Value)-2]
// 				if strings.Contains(wantValue, "->") {
// 					if len(tempString) == 0 || img_value == nil {
// 						img_value = image.GetValue()
// 						tempString = gall.EncodePackIndent(img_value)
// 					}
// 					//映射层
// 					set_value, err := gdata.FindValueByPath(tempString, wantValue)
// 					if err == nil {
// 						paras[gHttpReqPara.Bodys[i].Name] = set_value
// 					} else {
// 						paras[gHttpReqPara.Bodys[i].Name] = gHttpReqPara.Bodys[i].Value
// 					}
// 				} else if wantValue == `base64` {
// 					jpgebyte, err := image.GetJpge()
// 					if err == nil {
// 						paras[gHttpReqPara.Bodys[i].Name] = base64.StdEncoding.EncodeToString(jpgebyte)
// 					} else {
// 						paras[gHttpReqPara.Bodys[i].Name] = gHttpReqPara.Bodys[i].Value
// 					}
// 				} else if wantValue == `listbase64` {
// 					jpgebyte, err := image.GetJpge()
// 					if err == nil {
// 						paras[gHttpReqPara.Bodys[i].Name] = []string{base64.StdEncoding.EncodeToString(jpgebyte)}
// 					} else {
// 						paras[gHttpReqPara.Bodys[i].Name] = gHttpReqPara.Bodys[i].Value
// 					}
// 				} else if wantValue == `width` {
// 					paras[gHttpReqPara.Bodys[i].Name] = image.GetWidth()
// 				} else if wantValue == `height` {
// 					paras[gHttpReqPara.Bodys[i].Name] = image.GetHeight()
// 				} else if wantValue == `time` {
// 					paras[gHttpReqPara.Bodys[i].Name] = image.GetTime().Format(time.DateTime)
// 				} else if wantValue == `eventTime` {
// 					paras[gHttpReqPara.Bodys[i].Name] = image.GetTime().Format(time.DateTime)
// 				} else {
// 					if len(tempString) == 0 || img_value == nil {
// 						img_value = image.GetValue()
// 						tempString = gall.EncodePackIndent(img_value)
// 					}
// 					if img_value != nil {
// 						set_value, res := img_value[gHttpReqPara.Bodys[i].Value[2:len(gHttpReqPara.Bodys[i].Value)-2]]
// 						if res {
// 							paras[gHttpReqPara.Bodys[i].Name] = set_value
// 						} else {
// 							paras[gHttpReqPara.Bodys[i].Name] = gHttpReqPara.Bodys[i].Value
// 						}
// 					} else {
// 						paras[gHttpReqPara.Bodys[i].Name] = gHttpReqPara.Bodys[i].Value
// 					}
// 				}
// 			} else if strings.HasPrefix(gHttpReqPara.Bodys[i].Value, "#") && strings.HasSuffix(gHttpReqPara.Bodys[i].Value, "#") {
// 				main_str := gHttpReqPara.Bodys[i].Value[1 : len(gHttpReqPara.Bodys[i].Value)-1]
// 				arry := strings.Split(main_str, "#")
// 				if len(arry) == 2 {
// 					if arry[0] == "bool" {
// 						set_value, _ := strconv.ParseBool(arry[1])
// 						paras[gHttpReqPara.Bodys[i].Name] = set_value
// 					} else if arry[0] == "int" {
// 						set_value, _ := strconv.Atoi(arry[1])
// 						paras[gHttpReqPara.Bodys[i].Name] = set_value
// 					} else if arry[0] == "float" {
// 						set_value, _ := strconv.ParseFloat(arry[1], 64)
// 						paras[gHttpReqPara.Bodys[i].Name] = set_value
// 					} else {
// 						paras[gHttpReqPara.Bodys[i].Name] = gHttpReqPara.Bodys[i].Value
// 					}
// 				} else {
// 					paras[gHttpReqPara.Bodys[i].Name] = gHttpReqPara.Bodys[i].Value
// 				}
// 			} else {
// 				paras[gHttpReqPara.Bodys[i].Name] = gHttpReqPara.Bodys[i].Value
// 			}
// 		}
// 		// parasbyte, _ := json.Marshal(paras)
// 		// payload.WriteString(string(parasbyte))
// 		payload.WriteString(string(gall.EncodePack(paras)))
// 	}
// 	return payload
// }

func do_do(value string, image gimage.Gimage) bool {
	arrys := strings.Split(value, " ")
	if len(arrys) != 3 {
		fmt.Printf("arrys %v\n", arrys)
		return false
	}
	one := getValue(arrys[0], image)
	two := arrys[1]
	three := getValue(arrys[2], image)

	fmt.Printf("one %v\n", one)
	fmt.Printf("two %v\n", two)
	fmt.Printf("three %v\n", three)

	if two == "contains" {
		if strings.HasPrefix(arrys[2], "#int#") {
			one_change, ok1 := one.(float64)
			three_change, ok2 := three.(int)
			if !ok1 || !ok2 {
				return false
			}
			return int(one_change) == three_change
		} else if strings.HasPrefix(arrys[2], "#float#") {
			one_change, ok1 := one.(float64)
			three_change, ok2 := three.(float64)
			if !ok1 || !ok2 {
				return false
			}
			return one_change == three_change
		} else if strings.HasPrefix(arrys[2], "#bool#") {
			one_change, ok1 := one.(bool)
			three_change, ok2 := three.(bool)
			if !ok1 || !ok2 {
				return false
			}
			return one_change == three_change
		}
		one_change, ok1 := one.(string)
		three_change, ok2 := three.(string)
		if !ok1 || !ok2 {
			return false
		}
		return strings.Contains(strings.ToUpper(one_change), strings.ToUpper(three_change))
	} else if two == "==" {
		if strings.HasPrefix(arrys[2], "#int#") {
			one_change, ok1 := one.(float64)
			three_change, ok2 := three.(int)
			if !ok1 || !ok2 {
				return false
			}
			return int(one_change) == three_change
		} else if strings.HasPrefix(arrys[2], "#float#") {
			one_change, ok1 := one.(float64)
			three_change, ok2 := three.(float64)
			if !ok1 || !ok2 {
				return false
			}
			return one_change == three_change
		} else if strings.HasPrefix(arrys[2], "#bool#") {
			one_change, ok1 := one.(bool)
			three_change, ok2 := three.(bool)
			if !ok1 || !ok2 {
				return false
			}
			return one_change == three_change
		}
		one_change, ok1 := one.(string)
		three_change, ok2 := three.(string)
		if !ok1 || !ok2 {
			return false
		}
		return strings.EqualFold(one_change, three_change)
	} else if two == ">=" {
		if strings.HasPrefix(arrys[2], "#int#") {
			one_change, ok1 := one.(float64)
			three_change, ok2 := three.(int)
			if !ok1 || !ok2 {
				// loglog.Handler.Info("ok1 %v,ok2 %v", ok1, ok2)
				// loglog.Handler.Info("one %v,three %v", reflect.TypeOf(one), reflect.TypeOf(three))
				return false
			}
			return int(one_change) >= three_change
		} else if strings.HasPrefix(arrys[2], "#float#") {
			one_change, ok1 := one.(float64)
			three_change, ok2 := three.(float64)
			if !ok1 || !ok2 {
				return false
			}
			return one_change >= three_change
		}
	} else if two == ">" {
		if strings.HasPrefix(arrys[2], "#int#") {
			one_change, ok1 := one.(float64)
			three_change, ok2 := three.(int)
			if !ok1 || !ok2 {
				return false
			}
			return int(one_change) > three_change
		} else if strings.HasPrefix(arrys[2], "#float#") {
			one_change, ok1 := one.(float64)
			three_change, ok2 := three.(float64)
			if !ok1 || !ok2 {
				return false
			}
			return one_change > three_change
		}
	} else if two == "<=" {
		if strings.HasPrefix(arrys[2], "#int#") {
			one_change, ok1 := one.(float64)
			three_change, ok2 := three.(int)
			if !ok1 || !ok2 {
				return false
			}
			return int(one_change) <= three_change
		} else if strings.HasPrefix(arrys[2], "#float#") {
			one_change, ok1 := one.(float64)
			three_change, ok2 := three.(float64)
			if !ok1 || !ok2 {
				return false
			}
			return one_change <= three_change
		}
	} else if two == "<" {
		if strings.HasPrefix(arrys[2], "#int#") {
			one_change, ok1 := one.(float64)
			three_change, ok2 := three.(int)
			if !ok1 || !ok2 {
				return false
			}
			return int(one_change) < three_change
		} else if strings.HasPrefix(arrys[2], "#float#") {
			one_change, ok1 := one.(float64)
			three_change, ok2 := three.(float64)
			if !ok1 || !ok2 {
				return false
			}
			return one_change < three_change
		}
	} else if two == "!=" {
		if strings.HasPrefix(arrys[2], "#int#") {
			one_change, ok1 := one.(float64)
			three_change, ok2 := three.(int)
			if !ok1 || !ok2 {
				return false
			}
			return !(int(one_change) == three_change)
		} else if strings.HasPrefix(arrys[2], "#float#") {
			one_change, ok1 := one.(float64)
			three_change, ok2 := three.(float64)
			if !ok1 || !ok2 {
				return false
			}
			return !(one_change == three_change)
		} else if strings.HasPrefix(arrys[2], "#bool#") {
			one_change, ok1 := one.(bool)
			three_change, ok2 := three.(bool)
			if !ok1 || !ok2 {
				return false
			}
			return !(one_change == three_change)
		}
		one_change, ok1 := one.(string)
		three_change, ok2 := three.(string)
		if !ok1 || !ok2 {
			return false
		}
		return !strings.Contains(strings.ToUpper(one_change), strings.ToUpper(three_change))
	}

	return false
}

// AND
// OR
/*
{{yolo->Object-}} contains 12312412
{{yolo->Object-}} >= #int#2#
{{yolo->Object-}} > #int#2#
{{yolo->Object-}} < #int#2#
{{yolo->Object-}} == #int#2#
{{yolo->Object-}} != #int#2#
{{2->Object->results_length}} >= #int#1#
*/
//false 不丢弃  true 丢弃
func do_select(gSelectList *GSelectList_t, image gimage.Gimage) bool {
	lost := true
	if strings.Contains(gSelectList.Value, "OR") && strings.Contains(gSelectList.Value, "AND") {
		//输入有异常,直接丢弃
	} else if strings.Contains(gSelectList.Value, "OR") {
		lost = true
		arrys := strings.Split(gSelectList.Value, "OR")
		for i := 0; i < len(arrys); i++ {
			ok := do_do(arrys[i], image)

			loglog.Handler.Info("do_select[%d] %s, lost:%v", i, arrys[i], !ok)

			if ok {
				lost = false
				break
			}
		}
	} else if strings.Contains(gSelectList.Value, "AND") {
		lost = false
		arrys := strings.Split(gSelectList.Value, "AND")
		for i := 0; i < len(arrys); i++ {
			ok := do_do(arrys[i], image)
			if !ok {
				lost = true
				break
			}
		}
	} else {
		ok := do_do(gSelectList.Value, image)
		if ok {
			// loglog.Handler.Info("!!!不丢弃")
			lost = false
		}
	}
	loglog.Handler.Info("do_select %s, lost:%v", gSelectList.Value, lost)
	return lost
}
