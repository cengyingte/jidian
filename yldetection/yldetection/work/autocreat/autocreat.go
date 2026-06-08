package autocreat

import (
	"fmt"
	"os"
	"strings"
	"yldetection/models"
	"yldetection/user/protocol"

	"gitee.com/wulalade/hwpack/utils"
)

// 假设最长5分钟
const one_slice_len = 360

// var gprocManger = gproc.NewManager()

func find_start_index(records []models.Record, start int64) (index int, time_index int) {
	index = -1
	for i := 0; i < len(records); i++ {
		//loglog.Handler.Info("i[%d],records[i].StartTime %d,records[i].TimeLen %d,start %d", i, records[i].StartTime, records[i].TimeLen, start)
		// if records[i].StartTime <= start && records[i].StartTime+int64(records[i].TimeLen) > start {
		if records[i].StartTime+int64(records[i].TimeLen) > start {
			index = i
			// time_index = int(records[i].StartTime + int64(records[i].TimeLen) - start)
			if records[i].StartTime >= start {
				time_index = 0
			} else {
				time_index = int(start - records[i].StartTime)
				if time_index > records[i].TimeLen {
					time_index = records[i].TimeLen
				}
			}
			return
		}
	}
	return
}

func find_end_index(records []models.Record, end int64) (index int, time_index int) {
	index = -1
	for i := 0; i < len(records); i++ {
		//loglog.Handler.Info("i[%d],records[i].StartTime %d,records[i].TimeLen %d,end %d", i, records[i].StartTime, records[i].TimeLen, end)
		if records[i].StartTime <= end && records[i].StartTime+int64(records[i].TimeLen) > end {
			index = i
			// time_index = int(records[i].StartTime + int64(records[i].TimeLen) - end)
			time_index = int(end - records[i].StartTime)
			if time_index > records[i].TimeLen {
				time_index = records[i].TimeLen
			}
			return
		}
	}
	index = len(records) - 1
	time_index = records[index].TimeLen
	return
}

// err out_fullname out_name
func CreatMp4(nodeGetMp4 protocol.NodeGetMp4, outPath string) (error, string, string) {

	stream := "101"
	//默认主码流
	if nodeGetMp4.Stream == "2" {
		stream = "102"
	} else if nodeGetMp4.Stream == "3" {
		stream = "103"
	} else if nodeGetMp4.Stream == "4" {
		stream = "104"
	}
	if nodeGetMp4.DeviceId != "" {
		//取对应的code
	}
	percentage := nodeGetMp4.Percentage

	// stream = "stream1_"

	out_fullname := ""
	out_name := ""
	// dir := utils.GetWorkPath() + "/etc/mp4/" + nodeGetMp4.TaskId + "/"
	dir := utils.GetWorkPath() + "/etc/mp4/" + nodeGetMp4.TaskId + "_" + stream + "/"
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		err = os.MkdirAll(dir, 0x666)
		if err != nil {
			return err, out_fullname, out_name
		}
	}
	fullname := ""
	//取前面一段数值
	//start_time := time.Unix(nodeGetMp4.Start-one_slice_len, 0)
	//end_time := time.Unix(nodeGetMp4.End, 0)
	// records, _ := models.ListRecords(stream, start_time.Format(time.DateTime), end_time.Format(time.DateTime))
	records, _ := models.ListStartlenRecords(stream, nodeGetMp4.Start-one_slice_len, nodeGetMp4.End)
	//records, _ := models.ListStartlenRecords(stream, start_time.Format(time.DateTime), end_time.Format(time.DateTime))
	start_index, start_index_len := find_start_index(records, nodeGetMp4.Start)
	if start_index == -1 {
		return fmt.Errorf("not found start_index"), out_fullname, out_name
	}
	end_index, end_index_len := find_end_index(records, nodeGetMp4.End)
	// fmt.Printf("start[%d] %+v\n", start_index, records[start_index])
	// fmt.Printf("end[%d] %+v\n", end_index, records[end_index])

	if start_index == end_index {
		//如果起始和结束是同一个
		chixu := int(nodeGetMp4.End - records[start_index].StartTime - int64(start_index_len))
		out_name = fmt.Sprintf("%s_%d_%d.mp4", nodeGetMp4.TaskId, records[start_index].StartTime+int64(start_index_len), nodeGetMp4.End)
		fullname = fmt.Sprintf("%s%s", dir, out_name)
		err := sliceMP4withTT("", records[start_index].FilePath, fullname, start_index_len, chixu, one_slice_len*10)
		if err != nil {
			return err, out_fullname, out_name
		}
		//loglog.Handler.Info("start_index == end_index")
	} else {
		var paras []string = make([]string, 0)
		//多个文件
		for i := start_index; i < int(end_index+1); i++ {
			if i == start_index {
				err := sliceMP4("", records[i].FilePath, dir+records[i].FileName, start_index_len, one_slice_len*2)
				if err != nil {
					return err, out_fullname, out_name
				}
				paras = append(paras, dir+records[i].FileName)
			} else if i == int(end_index) {
				// err := sliceMP4("", records[i].FilePath, dir+records[i].FileName, end_index_len, one_slice_len*2)
				err := sliceMP4withTT("", records[i].FilePath, dir+records[i].FileName, 0, end_index_len, one_slice_len*10)
				if err != nil {
					return err, out_fullname, out_name
				}
				paras = append(paras, dir+records[i].FileName)
			} else {
				// loglog.Handler.Info("add %s", records[i].FilePath)
				// paras = append(paras, records[i].FilePath)
				err := copyMP4("", records[i].FilePath, dir+records[i].FileName, one_slice_len*2)
				if err != nil {
					return err, out_fullname, out_name
				}
				paras = append(paras, dir+records[i].FileName)
			}
		}
		saveParaToFile(paras, dir, "filelist.txt")
		out_name = fmt.Sprintf("%s_%d_%d.mp4", nodeGetMp4.TaskId, records[start_index].StartTime+int64(start_index_len), records[end_index].StartTime+int64(end_index_len))
		fullname = fmt.Sprintf("%s%s", dir, out_name)
		err := concatMP4("", dir+"filelist.txt", fullname, one_slice_len*2)
		if err != nil {
			return err, out_fullname, out_name
		}
		//loglog.Handler.Info("start_index != end_index")
	}

	if _, err := os.Stat(fullname); !os.IsNotExist(err) {

		//loglog.Handler.Info("fullname %s", fullname)

		if _, err := os.Stat(outPath + "/" + stream); os.IsNotExist(err) {
			err = os.MkdirAll(outPath+"/"+stream, 0x666)
			if err != nil {
				//fmt.Printf("MkdirAll err!!!!!!!!!!!!!!!\n")
				return err, out_fullname, out_name
			}
		}
		//生成文件重新拷贝
		out_fullname = fmt.Sprintf("%s/%s", outPath+"/"+stream, out_name)
		err = os.Rename(fullname, out_fullname)
		if err != nil {
			return err, out_fullname, out_name
		}
		//loglog.Handler.Info("fullname [%s] to out_fullname [%s]", fullname, out_fullname)
		os.RemoveAll(dir)

		//满足特定比例才需要压缩
		if percentage > 0 && percentage < 100 {
			temp_out_fullname := strings.ReplaceAll(out_fullname, ".mp4", "_bk.mp4")
			smallMP4("", out_fullname, temp_out_fullname, one_slice_len*10, percentage)
			if _, err := os.Stat(temp_out_fullname); !os.IsNotExist(err) {
				os.Remove(out_fullname)
				os.Rename(temp_out_fullname, out_fullname)
			}
		}
	} else {
		return fmt.Errorf("%s not found", fullname), out_fullname, out_name
	}

	return nil, out_fullname, out_name
}
