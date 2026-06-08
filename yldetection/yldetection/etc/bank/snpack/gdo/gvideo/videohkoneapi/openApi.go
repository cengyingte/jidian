package videohkoneapi

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	uuid "github.com/satori/go.uuid"
)

// 定义请求结构体
type PreviewRequest struct {
	CameraIndexCode string `json:"cameraIndexCode"`
	StreamType      int    `json:"streamType"` //0:主码流 1:子码流 2:第三码流
	Protocol        string `json:"protocol"`
	Transmode       int    `json:"transmode,omitempty"` //0:UDP 1:TCP
	Expand          string `json:"expand,omitempty"`
	Streamform      string `json:"streamform,omitempty"`
}

// 定义响应结构体
type PreviewResponse struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		URL string `json:"url"`
	} `json:"data"`
}

func OpenApiPost(srvAddr, url, appKey, Secret string, data []byte) ([]byte, error) {
	method := "POST"

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	// 创建请求对象
	req, _ := http.NewRequest(method, srvAddr+url, bytes.NewBuffer(data))
	client := &http.Client{
		Transport: tr,
		Timeout:   10 * time.Second,
	}

	nowtime := time.Now()
	timestamp := nowtime.Local().UnixMilli()
	nowdate := nowtime.Local().Format(time.DateTime)
	uuidV4 := uuid.Must(uuid.NewV4()).String()
	/* 	fmt.Printf("appKey: %s\n", appKey)
	   	fmt.Printf("Secret: %s\n", Secret)
	   	fmt.Printf("method: %s\n", method)
	   	fmt.Printf("nowdate: %s\n", nowdate)
	   	fmt.Printf("uuidV4: %s\n", uuidV4)
	   	fmt.Printf("timestamp: %d\n", timestamp)
	   	fmt.Printf("url: %s\n", url) */
	signature := ComputeSignature(appKey, Secret, method, nowdate, uuidV4, timestamp, url)

	/* 	fmt.Printf("signature: %s\n", signature) */
	// 设置Headers
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-ca-key", appKey)
	req.Header.Set("x-ca-signature-headers", "x-ca-key,x-ca-nonce,x-ca-timestamp")
	req.Header.Set("x-ca-signature", signature)
	req.Header.Set("x-ca-timestamp", fmt.Sprintf("%d", timestamp))
	req.Header.Set("Date", nowdate)
	req.Header.Set("x-ca-nonce", uuidV4)

	// 发送请求

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API返回非200状态码: %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应体失败: %v", err)
	}
	return body, nil
}

func GetPreviewURLs(srvAddr, appKey, Secret, cameraIndexCode string, streamType, transMode int) (string, error) {
	url := "/artemis/api/video/v2/cameras/previewURLs"
	requestBody := PreviewRequest{
		CameraIndexCode: cameraIndexCode,
		StreamType:      streamType,
		Protocol:        "rtsp",
		//		Transmode:       transMode,
		//		Expand:          "transcode=0",
		//		Streamform:      "ps",
	}
	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("序列化请求体失败: %v", err)
	}

	body, err := OpenApiPost(srvAddr, url, appKey, Secret, jsonData)
	if err != nil {
		return "", fmt.Errorf("ApiPost err: %v", err)
	}
	var response PreviewResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("解析响应体失败: %v", err)
	}
	if response.Code != "0" {
		return "", fmt.Errorf("API返回错误: %s", response.Msg)
	}
	return response.Data.URL, nil
}
