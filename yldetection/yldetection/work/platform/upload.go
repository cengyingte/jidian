package platform

import (
	"crypto/tls"
	"strconv"
	"time"

	"github.com/astaxie/beego/httplib"
)

func UploadFile(urlAddr string, u interface{}) (string, error) {
	req := httplib.Post(urlAddr)
	req.SetTimeout(time.Second*5, time.Second*20)
	req.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
	req.JSONBody(u)
	return req.String()
}

func FloatToString(input_num float64) string {
	// to convert a float number to a string
	return strconv.FormatFloat(input_num, 'f', 8, 64)
}
