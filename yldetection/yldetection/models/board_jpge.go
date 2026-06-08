package models

import "encoding/json"

type JpgeInfo struct {
	File          string `json:"File"`          // 文件位置
	Maxcache      int    `json:"maxcache"`      // 最大缓存 jpge
	MaxMediaCache int    `json:"maxMediaCache"` // 最大缓存 mp4 /home/xmrbi/zlm
	MaxFps        int    `json:"maxfps"`        // 最大可推理的帧数

	MaxGpu     int `json:"maxGpu"`     // 最大可推理的gpu个数
	MaxHandler int `json:"MaxHandler"` // 最大句柄
}

const (
	jpg_name_key = "jpg_name_key"

	// jpg_file_key     = "jpg_file_key"
	// jpg_maxcache_key = "jpg_maxcache_key"
)
const (
	// default_jpg_file     = "/home/xmrbi/zlm/www/record/live/"
	default_jpg_file = "/home/xmrbi/data/image/"
	// default_jpg_maxcache = (128 * 1024) //1024m*128  128g的空间
	// default_jpg_maxcache = (256 * 1024) //1024m*256 256G的空间  图片的空间  视频空间在x5
	default_jpg_maxcache = (15 * 1024) //1024m*256 256G的空间  图片的空间  视频空间在x5
)

const (
	default_jpg_info = "0"
)

// 读取数据
func (j *JpgeInfo) Read() error {
	jpgeInfoStr := ReadTable(jpg_name_key, default_jpg_info)
	return json.Unmarshal([]byte(jpgeInfoStr), j)
}

func (j *JpgeInfo) compare() bool {

	var last JpgeInfo
	last.Read()

	return last != *j
}

func (j *JpgeInfo) Change() {

	if j.compare() {
		cByte, err := json.Marshal(j)
		if err == nil {
			WriteTable(jpg_name_key, default_jpg_info, string(cByte))
			SaveTableToFile()
		}
	}
}

func addDefaultJpge() {
	jpgeInfo := JpgeInfo{
		File:          default_jpg_file,
		Maxcache:      default_jpg_maxcache,
		MaxMediaCache: default_jpg_maxcache * 5,
		MaxFps:        300,
		MaxGpu:        1,
		MaxHandler:    1,
	}
	jpgeInfo.Change()

}
