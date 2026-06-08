package main

import (
	"fmt"
	"snpack/gdo/gutil"
)

func main() {
	// 测试带域名的 URL
	rtspURL := "https://zhgd438d7ebf6f9fdc:fc1e8521523c408392962805c6394a2e@cloud.rbtmm.com/bfda2353-e67f-4ef6-8857-a3157e5b8aa5/0"

	appKey, secret, addr, cameraID, streamType, err := gutil.ParseHikAndSsrpjcURL(rtspURL)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("AppKey: %s\n", appKey)          // 输出: admin
	fmt.Printf("Secret: %s\n", secret)          // 输出: 123456
	fmt.Printf("Domain:Port: %s\n", addr)       // 输出: camera.example.com:554
	fmt.Printf("Camera ID: %s\n", cameraID)     // 输出: camera1
	fmt.Printf("Stream Type: %s\n", streamType) // 输出: main
}
