package gselect

import (
	"encoding/base64"
	"snpack/gdo/gall"
	"snpack/gdo/gdata"
	"snpack/gdo/gimage"
	"snpack/gdo/gstate"
	"strconv"
	"strings"
	"time"
)

// type ConditionList_t struct {
// 	Name  string `json:"name"`
// }

type GSelectList_t struct {
	Expression string `json:"expression"`
	ID         string `json:"id"`
	Name       string `json:"name"`
	Source     string `json:"source"`
	Target     string `json:"target"`
	Value      string `json:"value"`
}
type GSelectLists_t []GSelectList_t

// type GSelectPara_t struct {
// 	GSelectPara []GSelectList_t
// }

// type GHttpReqHandler struct {
// 	GHttpReqPara GHttpReqPara_t
// }

func getValue(value string, image gimage.Gimage) any {
	var tempString = []byte{}
	var img_value gstate.Image_Value = nil
	var res any
	if strings.HasPrefix(value, "{{") && strings.HasSuffix(value, "}}") {
		wantValue := value[2 : len(value)-2]
		if strings.Contains(wantValue, "->") {
			// if strings.Contains(wantValue, "@@") {
			if len(tempString) == 0 || img_value == nil {
				img_value = image.GetValue()
				tempString = gall.EncodePackIndent(img_value)
			}
			//映射层
			set_value, err := gdata.FindValueByPath(tempString, wantValue)
			if err == nil {
				res = set_value
			} else {
				res = value
			}
		} else if wantValue == `base64` {
			jpgebyte, err := image.GetJpge()
			if err == nil {
				res = base64.StdEncoding.EncodeToString(jpgebyte)
			} else {
				res = value
			}
		} else if wantValue == `listbase64` {
			jpgebyte, err := image.GetJpge()
			if err == nil {
				res = []string{base64.StdEncoding.EncodeToString(jpgebyte)}
			} else {
				res = value
			}
		} else if wantValue == `width` {
			res = image.GetWidth()
		} else if wantValue == `height` {
			res = image.GetHeight()
		} else if wantValue == `time` {
			res = image.GetTime().Format(time.DateTime)
		} else if wantValue == `eventTime` {
			res = image.GetTime().Format(time.DateTime)
		} else {
			if len(tempString) == 0 || img_value == nil {
				img_value = image.GetValue()
				// tempString = gall.EncodePackIndent(img_value)
			}
			if img_value != nil {
				set_value, ok := img_value[value[2:len(value)-2]]
				if ok {
					res = set_value
				} else {
					res = value
				}
			} else {
				res = value
			}
		}
	} else if strings.HasPrefix(value, "#") && strings.HasSuffix(value, "#") {
		main_str := value[1 : len(value)-1]
		arry := strings.Split(main_str, "#")

		// fmt.Printf("11 getValue %v\n", arry)
		if len(arry) == 2 {
			if arry[0] == "bool" {
				set_value, _ := strconv.ParseBool(arry[1])
				res = set_value
			} else if arry[0] == "int" {
				set_value, _ := strconv.Atoi(arry[1])
				res = set_value
			} else if arry[0] == "float" {
				set_value, _ := strconv.ParseFloat(arry[1], 64)
				res = set_value
			} else {
				res = value
			}
		} else {
			res = value
		}
	} else {
		// fmt.Printf("22 getValue %v\n", value)
		res = value
	}
	return res
}
