package subcontractupload

import "fmt"

type CreateUploadResourceMsg struct {
	Size   int64  `json:"size"`   //文件大小
	Tk     string `json:"tk"`     //唯一值
	Chunks int64  `json:"chunks"` //分片大小
}

// {"success":true,"uuid":"39e54557-d19a-489b-97e6-fcb6b9a27a32"}
type CreateUploadResourceRsp struct {
	Uuid    string `json:"uuid"` //唯一值
	Success bool   `json:"success"`
}

func (c *CreateUploadResourceMsg) ToMap() map[string]string {
	return map[string]string{
		"size":   fmt.Sprintf("%v", c.Size),
		"tk":     c.Tk,
		"chunks": fmt.Sprintf("%v", c.Chunks),
	}
}

type UpBase64Msg struct {
	ChunkSize        int64  `json:"chunkSize"`        //分片大小 chunkSize
	Id               string `json:"id,omitempty"`     //"图片在数据库的ID",        //非必填，建议不传，若没传则生成UUID
	Name             string `json:"name"`             //文件名
	EncodeName       string `json:"encodeName"`       //文件名
	FileName         string `json:"fileName"`         //文件名
	FileType         string `json:"type"`             //video/mp4
	LastModifiedDate string `json:"lastModifiedDate"` //2024/8/29 15:25:24

	Size   int64  `json:"size"`   //文件总大小
	Chunks int64  `json:"chunks"` //总共几个分片
	Chunk  int64  `json:"chunk"`  //第几个分片
	Uuid   string `json:"uuid"`   //唯一标识符

	Base64 string `json:"base64"` //唯一标识符
}

func (c *UpBase64Msg) ToMap() map[string]string {
	return map[string]string{
		"chunkSize":        fmt.Sprintf("%v", c.ChunkSize),
		"id":               c.Id,
		"name":             c.Name,
		"encodeName":       c.EncodeName,
		"fileName":         c.FileName,
		"type":             c.FileType,
		"lastModifiedDate": c.LastModifiedDate,

		"size":   fmt.Sprintf("%v", c.Size),
		"chunks": fmt.Sprintf("%v", c.Chunks),
		"chunk":  fmt.Sprintf("%v", c.Chunk),
		"uuid":   c.Uuid,
	}
}

type UpBase64Rsp struct {
	Success bool `json:"success"`
}

// const chunkSize = 1 * 1024 * 1024 //1M
const chunkSize = 512 * 1024 //512KB

// const chunkSize = 5 * 1024 * 1024 //5M
// const chunkSize = 2 * 1024 * 1024 //5M
//const chunkSize = 1536 * 1024 //1.5M
