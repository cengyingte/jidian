package autogetversion

import (
	"crypto/tls"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/astaxie/beego/httplib"
)

func getMapToken(urlAddr string, u map[string]string, rsp interface{}, hander, token string) error {
	req := httplib.Get(urlAddr)
	if hander != "" && token != "" {
		req.Header(hander, token)
	}
	req.SetTimeout(time.Second*20, time.Minute*1)
	req.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
	for k, v := range u {
		req.Param(k, v)
	}

	return req.ToJSON(rsp)
}

func getMapWithHanders(urlAddr string, u map[string]string, rsp interface{}, handers map[string]string) error {
	req := httplib.Get(urlAddr)
	for k, v := range handers {
		req.Header(k, v)
	}
	req.SetTimeout(time.Second*20, time.Minute*1)
	req.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
	for k, v := range u {
		req.Param(k, v)
	}

	return req.ToJSON(rsp)
}

func getMap(urlAddr string, u map[string]string, rsp interface{}) error {
	req := httplib.Get(urlAddr)
	req.SetTimeout(time.Second*20, time.Minute*1)
	req.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
	for k, v := range u {
		req.Param(k, v)
	}
	return req.ToJSON(rsp)
}

// code yldetection
// os linux
// platform orinnx  t4amd64
// version 传空为获取
func GetNewVersion(url string, code string, os string, platform string, version string) (error, FirmwareInfo) {
	req := make(map[string]string)
	req["code"] = code
	req["os"] = os
	req["platform"] = platform
	req["version"] = version
	var rsp FirmwareRsp
	err := getMap(url, req, &rsp)
	// fmt.Printf("rsp %v\n", rsp)
	return err, rsp.Data
}

func getDown(urlAddr string, filename string) error {
	req := httplib.Get(urlAddr)
	req.SetTimeout(time.Second*20, time.Minute*30)
	req.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
	return req.ToFile(filename)
}

func DownNewVersion(url string, path string, name string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		os.MkdirAll(path, 0x666)
	}
	if _, err := os.Stat(path + "/" + name); os.IsNotExist(err) {
		//去拉取
		return getDown(url, path+"/"+name)
	}
	return nil
}

func CompareVersion(nowVersion string, serverVersion string) bool {
	nowVersion_int, _ := strconv.Atoi(strings.ReplaceAll(nowVersion, ".", ""))
	serverVersion_int, _ := strconv.Atoi(strings.ReplaceAll(serverVersion, ".", ""))
	return serverVersion_int > nowVersion_int
}
