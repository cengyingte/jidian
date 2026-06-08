package modedef

import "testing"

func Test_Fengji(t *testing.T) {
	// // {\"content\":\"你好\,\"size\":3}
	// r := "{\"ledType\":8013,\"surplusDay\":0,\"lineNum\":2,\"lineData\":[{\"alignStyle\":\"flex-start\",\"lineNo\":1,\"size\":2,\"color\":\"red\",\"sizeDisabled\":false,\"scroll\":0,\"align\":0,\"contentType\":0,\"content\":\"车位\"},{\"alignStyle\":\"flex-start\",\"lineNo\":2,\"size\":2,\"color\":\"red\",\"sizeDisabled\":false,\"scroll\":0,\"align\":0,\"contentType\":0,\"content\":\"已满\"}]}"
	// //r := "{\"lineDate\":[{\"lineNo\":1,\"size\":1,\"color\":\"red\",\"scroll\":1,\"align\":0,\"content\":\"闽QQQ888\"},{\"lineNo\":2,\"size\":1,\"color\":\"red\",\"scroll\":1,\"align\":0,\"content\":\"临时车\"},{\"lineNo\":3,\"size\":1,\"color\":\"red\",\"scroll\":1,\"align\":0,\"content\":\"\"},{\"lineNo\":4,\"size\":1,\"color\":\"red\",\"scroll\":1,\"align\":0,\"content\":\"请缴105.0元\"}],\"ledType\":\"8013\",\"lineNum\":4}"
	// //r := "{\"ledType\":\"8013\",\"lineNum\":4,\"lineData\":[{\"lineNo\":1,\"size\":1,\"align\":0,\"color\":\"red\",\"scroll\":0,\"content\":闽DNK221},{\"lineNo\":2,\"size\":1,\"align\":0,\"color\":\"red\",\"scroll\":0,\"content\":临时车},{\"lineNo\":3,\"size\":1,\"align\":0,\"color\":\"red\",\"scroll\":0,\"content\":\"\"},{\"lineNo\":4,\"size\":1,\"align\":0,\"color\":\"red\",\"scroll\":0,\"content\":请缴费：20元    }]}"
	// //r := "{\"lineDate\":[{\"lineNo\":1,\"size\":1,\"align\":0,\"color\":\"red\",\"scroll\":0,\"content\":\"京A12345\"}],\"ledType\":\"8013\",\"lineNum\":4}"
	// data, err := LedFormAnalyse(r)
	// t.Logf("LedForm : %+v", data)
	// t.Logf("err : %+v", err)

	// //p, _ := data.Pack()
	// p, _ := data.PackSelect(1)
	// t.Logf("LedForm[%d] : %02x", len(p[0].Buf), p)

	// var f_reg FENGJI_REG
	// f_reg.Feedback_status_zheng_REG = 4
	// f_reg.Feedback_status_FAN_REG = 3
	// f_reg.Control_zheng_REG = 2
	// f_reg.Control_fan_REG = 1
	// enc, err := EncodeCmd(f_reg)
	// t.Logf("EncodeCmd[%v] : %s", err, string(enc))

	// var f_def FENGJI_DEF
	// f_def.Control_status = FENGJI_STATUS_ALL
	// f_def.Feedback_status = FENGJI_STATUS_ZHENG
	// enc, err = EncodeCmd(f_def)
	// t.Logf("EncodeCmd[%v] : %s", err, string(enc))
}
