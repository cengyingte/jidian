package gb28181

import (
	"fmt"
	"os"
	"time"

	"gitee.com/wulalade/hwpack/loglog"
)

func getFileName(t time.Time) string {
	//2022-06-24
	return fmt.Sprintf("%d-%02d-%02d", t.Year(), t.Month(), t.Day())
}

func getLastName(filename string) string {
	//2022-06-24
	return fmt.Sprintf("%s 23:59:59", filename)
}

func firstClear() {
	fs, err := os.ReadDir(record_index)
	if err == nil {
		devices := srv.GetConfig().GB28181.Devices
		for _, v := range fs {
			name := v.Name()
			removeflag := true
			for i := 0; i < len(devices); i++ {
				if devices[i].Model == name {
					removeflag = false
				}
			}
			if removeflag {
				os.RemoveAll(record_index + "/" + name)
			}
		}
	}
}

// func rmTimeout() {
// 	firstClear()
// 	for {
// 		now_time := time.Now()
// 		f1 := getFileName(now_time)
// 		f2 := getFileName(now_time.Add(-24 * time.Hour))
// 		f3 := getFileName(now_time.Add(-24 * time.Hour * 2))
// 		models.RecordsRemove(models.Sub_stream, now_time.Add(-24*time.Hour*3).Format("2006-01-02 15:04:05"), 100)
// 		fs, err := os.ReadDir(sub_record)
// 		if err == nil {
// 			for _, v := range fs {
// 				name := v.Name()
// 				if name == f1 || name == f2 || name == f3 {
// 					//不处理
// 				} else {
// 					os.RemoveAll(sub_record + "/" + name)
// 				}
// 			}
// 		}
// 		time.Sleep(time.Hour * 24)
// 	}
// }

// func rmTimeout() {
// 	var platInfo models.PlatInfo
// 	platInfo.Read()
// 	max_save_size = float32(platInfo.MaxSaveSize)
// 	if max_save_size < (1 * 1024) {
// 		max_save_size = (1 * 1024)
// 	}
// 	if platInfo.RtpType == "TCP" {
// 		rtp_udp = 0
// 	}

// 	firstStart()
// 	for {
// 		//保持数据大小不超过限制
// 		if used, err := GetPathDiskUsed(record_index); err == nil && float32(used) > (0.8*max_save_size) {
// 			if float32(used) > (0.95 * max_save_size) {
// 				//删除最后4天的数据
// 				err = RemovePathUsed(main_record, models.Main_stream, 4)
// 				err = RemovePathUsed(sub_record, models.Sub_stream, 4)
// 				err = RemovePathUsed(push_record, models.Push_stream, 4)
// 			} else if float32(used) > (0.9 * max_save_size) {
// 				//删除最后3天的数据
// 				err = RemovePathUsed(main_record, models.Main_stream, 3)
// 				err = RemovePathUsed(sub_record, models.Sub_stream, 3)
// 				err = RemovePathUsed(push_record, models.Push_stream, 3)
// 			} else if float32(used) > (0.85 * max_save_size) {
// 				//删除最后2天的数据
// 				err = RemovePathUsed(main_record, models.Main_stream, 2)
// 				err = RemovePathUsed(sub_record, models.Sub_stream, 2)
// 				err = RemovePathUsed(push_record, models.Push_stream, 2)
// 			} else {
// 				//删除最后1天的数据
// 				err = RemovePathUsed(main_record, models.Main_stream, 1)
// 				err = RemovePathUsed(sub_record, models.Sub_stream, 1)
// 				err = RemovePathUsed(push_record, models.Push_stream, 1)
// 			}
// 			loglog.Handler.Info("每5分钟运行一次(%v) (使用:%dMB,最大:%fMB): %v", time.Now(), used, max_save_size, err)
// 		}
// 		time.Sleep(time.Minute * 5)
// 	}
// }

func rmTimeout() {

	if len(srv.GetConfig().GB28181.Devices) == 0 {
		loglog.Handler.Warn("rmTimeout srv.GetConfig().GB28181.Devices is nil")
		return
	}
	firstClear()
	devices := srv.GetConfig().GB28181.Devices
	for {
		//保持数据大小不超过限制
		if used, err := GetPathDiskUsed(record_index); err == nil {
			if float32(used) > (0.8 * max_save_size) {
				if float32(used) > (0.95 * max_save_size) {
					//删除最后4天的数据
					for i := 0; i < len(devices); i++ {
						err = RemovePathUsed(record_index+"/"+devices[i].Model+"/", 4)
					}
				} else if float32(used) > (0.9 * max_save_size) {
					//删除最后3天的数据
					for i := 0; i < len(devices); i++ {
						err = RemovePathUsed(record_index+"/"+devices[i].Model+"/", 3)
					}
				} else if float32(used) > (0.85 * max_save_size) {
					//删除最后2天的数据
					for i := 0; i < len(devices); i++ {
						err = RemovePathUsed(record_index+"/"+devices[i].Model+"/", 2)
					}
				} else {
					//删除最后1天的数据
					for i := 0; i < len(devices); i++ {
						err = RemovePathUsed(record_index+"/"+devices[i].Model+"/", 1)
					}
				}
			}
			loglog.Handler.Info("每5分钟运行一次(%v) (使用:%dMB,最大:%fMB): %v", time.Now(), used, max_save_size, err)
		}

		time.Sleep(time.Minute * 5)
	}
}
