package routers

import (
	"crypto/tls"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

type handle struct {
}

func (this *handle) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	// fmt.Println("ServeHTTP : ", r.Referer())
	// fmt.Println("ServeHTTP : ", r.RequestURI)
	var proUrl string
	// var wsflag bool = false
	referer := r.Referer()
	if strings.HasPrefix(referer, "https://") {
		//proUrl = "https://127.0.0.1:40443/live/"
		proUrl = "http://127.0.0.1:40080/live/"
	} else if strings.HasPrefix(referer, "http://") {
		proUrl = "http://127.0.0.1:40080/live/"
	} else {
		// proUrl = "ws://127.0.0.1:40443/live/"
		proUrl = "ws://127.0.0.1:40080/live/"
		// wsflag = true
	}
	// else if strings.HasPrefix(referer, "wss://") {
	// 	proUrl = "wss://127.0.0.1:40080/live/"
	// 	wsflag = true
	// } else if strings.HasPrefix(referer, "ws://") {
	// 	proUrl = "ws://127.0.0.1:40443/live/"
	// 	wsflag = true
	// }
	//"https://127.0.0.1:40443/live/"
	// remote, err := url.Parse("http://localhost:40080/live/")
	remote, err := url.Parse(proUrl)

	if err != nil {
		return
	}

	// fmt.Println("proxy : http :", wsflag)
	proxy := httputil.NewSingleHostReverseProxy(remote)

	var pTransport http.RoundTripper = &http.Transport{

		Proxy: http.ProxyFromEnvironment,

		Dial: (&net.Dialer{

			Timeout: 30 * time.Second,

			KeepAlive: 30 * time.Second,
		}).Dial,

		MaxIdleConns: 1000,

		IdleConnTimeout: 10 * time.Second,

		TLSHandshakeTimeout: 10 * time.Second,

		ExpectContinueTimeout: 1 * time.Second,

		// DisableKeepAlives: false,

		TLSClientConfig:    &tls.Config{InsecureSkipVerify: true},
		DisableCompression: true,
	}

	proxy.Transport = pTransport
	proxy.ModifyResponse = func(r *http.Response) error {
		r.Header.Del("X-Frame-Options") // 重点：代理时移除 X-Frame-Options 头
		return nil
	}
	proxy.ServeHTTP(w, r)

}

var s = &handle{}
