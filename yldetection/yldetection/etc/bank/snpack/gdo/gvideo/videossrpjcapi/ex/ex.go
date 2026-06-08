package main

import (
	"fmt"
	"snpack/gdo/gvideo/videossrpjcapi"
)

func main() {
	url := "https://cloud.rbtmm.com"
	appkey := "zhgd438d7ebf6f9fdc"
	sc := "fc1e8521523c408392962805c6394a2e"
	camid := "bfda2353-e67f-4ef6-8857-a3157e5b8aa5"

	client := videossrpjcapi.NewSSRPCJClient(url, appkey, sc)

	err := client.RefreshToken()
	if err != nil {
		fmt.Printf("get token failed: %v", err)
		return
	}
	fmt.Printf(" token : %v", client.Token)

	// 1. 通过ssrpjcAPI获取RTSP地址
	rtspUrl, err := client.GetPreviewURL(camid, "0", "rtsp")
	if err != nil {
		fmt.Printf("get RTSP URL failed: %v", err)
		return
	}

	//rtspurl, err := videohkoneapi.GetPreviewURLs(addr, AK, SK, camCode, streamType, tsMode)
	fmt.Printf("\nurl: %s\nerr:%v\n", rtspUrl, err)
}
