package main

import (
	"fmt"
	"yldetection/user/protocol"
	subcontractupload "yldetection/user/subcontractUpload"
	"yldetection/work/autocreat"

	"gitee.com/wulalade/hwpack/utils"
)

// {"cmdType":11,"deviceId":"","dgpsAge":0.0,"dgpsId":0.0,"end":1725964297,"fixQuality":0.0,"hdop":0.0,"heigh":0.0,"latitude":0.0,"longitude":0.0,"numSatellites":0.0,"separation":0.0,"serial_id":"1833454782324465665","speed":0.0,"start":1725963900,"stream":"2","taskId":"c3ed2819-9464-46ed-bc5b-0d012d0e372d","url":"https://doss.xmrbi.com/file/annex"}
func main() {
	var nodeGetMp4 protocol.NodeGetMp4
	nodeGetMp4.TaskId = "task1231Id12312312312"
	nodeGetMp4.Start = 1726038808
	// nodeGetMp4.End = 1724222725 + 5
	nodeGetMp4.End = 1726038818
	// nodeGetMp4.Stream = "subStream"
	nodeGetMp4.Url = "https://doss.xmrbi.com/file/annex"
	// nodeGetMp4.Stream = "1"
	nodeGetMp4.Stream = "1"
	err, out_fullname, out_name := autocreat.CreatMp4(nodeGetMp4, utils.GetWorkPath()+"/etc/temp/")
	fmt.Println("CreatMp4 : ", err)
	if err == nil {
		// err = subcontractupload.Push2Fujian(p_mp4.Url, out_fullname, "", out_name, out_name, out_name, "")
		err = subcontractupload.Push2Fujian(nodeGetMp4.Url, out_fullname, nodeGetMp4.TaskId, out_name, out_name, out_name, "")
		fmt.Println("subcontractupload : ", err)
	}
}
