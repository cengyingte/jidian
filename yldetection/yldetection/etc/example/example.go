package main

import (
	"fmt"
	"yldetection/models"
)

func main() {
	// // all, _ := mmmm.ListAiShows("", "", "", 1, 100, "", "", "")
	// // fmt.Printf("all %v\n", all)
	// // return
	// // one, _ := mmmm.ListAiShows("", "XMRBI_AQM", "", 1, 100, "", "", "")
	// // fmt.Printf("!!!!!!! one %v\n", one)

	// // modelupload.SetDevicePlatform("orinnx")
	// // modelupload.Run()
	// // return
	// // modelupload.AutoDown(36, "b2127c5f51e54dfda82c4f8e427752cd||6714f341ea54443fada40899b61fd2ca")
	// // nowtime := time.Now() starttime:2025-04-06 17:28:40,endtime:2025-04-07 16:28:40
	// // starttime := "2025-04-07 09:40:56.823515107+08:00"
	// // endtime := "2025-04-07 14:50:13.018186652+08:00"

	// nowtime := time.Now()
	// // // starttime := nowtime.Add(-24 * time.Hour).Add(time.Hour * 8).UTC()
	// // // endtime := nowtime.Add(-1 * time.Hour).Add(time.Hour * 8).UTC()
	// starttime := nowtime.Add(-24 * time.Hour).Local().UTC()
	// endtime := nowtime.Add(-1 * time.Hour).Local().UTC()

	// result, count := models.ListResultsByAiSceneID2NoBig2NoAiSeneFlag(1, 1, 100, "", starttime, endtime)

	// // nowtime := time.Now()
	// // starttime := nowtime.Add(-24 * time.Hour).UnixMilli()
	// // endtime := nowtime.Add(-1 * time.Hour).UnixMilli()

	// // result, count := models.ListResultsByAiSceneID2NoBig2NoAiSeneFlag(1, 1, 100, "", starttime, endtime)

	// // result, count := models.ListResultsByAiSceneID2NoBig2NoAiSeneFlag(1, 1, 100, "", "", "")
	// fmt.Printf("task5_do count %d,starttime:%s,endtime:%s\n", count, starttime, endtime)
	// fmt.Printf("result %v\n", result)

	// err, name := subcontractupload.PutOss("5", "", "./d7cd90b0af2f437ebec59235c9b889d3_1746157114_1746157680.mp4", "", "d7cd90b0af2f437ebec59235c9b889d3_1746157114_1746157680.mp4", "", "", "")
	// fmt.Printf("err %v\n", err)
	// fmt.Printf("name %v\n", name)
	index_num := uint(1)
	unixMilli := int64(1751093136739 + 100)
	event_task, err := models.GetTask(index_num, unixMilli)
	fmt.Printf("err %v\n", err)
	fmt.Printf("event_task %v\n", event_task)
}
