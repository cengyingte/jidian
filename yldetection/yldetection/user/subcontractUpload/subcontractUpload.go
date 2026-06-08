package subcontractupload

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"time"

	"gitee.com/wulalade/hwpack/loglog"
	"github.com/astaxie/beego/httplib"
	uuid "github.com/satori/go.uuid"
)

// func Upload(urlAddr string, u interface{}) (string, error) {
// 	req := httplib.Post(urlAddr)
// 	req.SetTimeout(time.Second*5, time.Second*30)
// 	req.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})

// 	req.JSONBody(u)
// 	return req.String()
// }

//	func UploadV2(urlAddr string, u interface{}, rsp interface{}) error {
//		req := httplib.Post(urlAddr)
//		req.SetTimeout(time.Second*5, time.Second*30)
//		req.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
//		req.JSONBody(u)
//		return req.ToJSON(rsp)
//	}
func getTk() string {
	return base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("xmrbi-file-%d", time.Now().UnixMilli())))
}

func UploadMapV2(urlAddr string, u map[string]string, rsp interface{}) error {
	req := httplib.Post(urlAddr)
	req.SetTimeout(time.Second*20, time.Minute*1)
	req.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
	for k, v := range u {
		req.Param(k, v)
	}
	return req.ToJSON(rsp)
}

func UploadV3(urlAddr string, u interface{}, rsp interface{}, tk string) error {
	req := httplib.Post(urlAddr)
	req.SetTimeout(time.Second*20, time.Minute*1)
	req.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
	req.JSONBody(u)
	if tk != "" {
		req.Header("tk", tk)
	}
	return req.ToJSON(rsp)
}

// func UploadV4(urlAddr string, u map[string]string, buff []byte, rsp interface{}, tk string) error {
// 	// 创建请求
// 	req, err := http.NewRequest("POST", urlAddr, bytes.NewReader(buff))
// 	if err != nil {
// 		return err
// 	}
// 	// 设置请求头
// 	req.Header.Set("Content-Type", "application/octet-stream")
// 	if tk != "" {
// 		req.Header.Set("tk", tk)
// 	}
// 	client := &http.Client{
// 		Transport: &http.Transport{
// 			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
// 			Dial:            httplib.TimeoutDialer(time.Second*5, time.Second*30),
// 		},
// 	}
// 	// 执行请求
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		return err
// 	}
// 	defer resp.Body.Close()

// 	body, err := ioutil.ReadAll(resp.Body)
// 	if err != nil {
// 		return err
// 	}
// 	fmt.Printf("body %s\n", body)
// 	err = json.Unmarshal(body, rsp)
// 	if err != nil {
// 		return err
// 	}

// 	return nil
// }

func UploadV4(urlAddr string, platname string, u map[string]string, reader io.Reader, rsp interface{}, tk string) error {
	// 创建请求
	var b bytes.Buffer
	newWriter := multipart.NewWriter(&b)

	// 添加表单字段
	for k, v := range u {
		_ = newWriter.WriteField(k, v)
	}
	// 创建一个表单文件字段，需要知道文件的ContentType和文件名
	part, err := newWriter.CreateFormFile("file", platname)
	if err != nil {
		return err
	}
	_, err = io.Copy(part, reader)
	if err != nil {
		return err
	}
	// 结束multipart/form-data的Writer
	err = newWriter.Close()
	if err != nil {
		return err
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", urlAddr, &b)
	if err != nil {
		return err
	}

	// 设置Content-Type为multipart/form-data，并设置boundary
	req.Header.Set("Content-Type", newWriter.FormDataContentType())

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			Dial:            httplib.TimeoutDialer(time.Second*20, time.Minute*1),
		},
	}
	// 执行请求
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	// fmt.Printf("body %s\n", body)
	err = json.Unmarshal(body, rsp)
	if err != nil {
		return err
	}

	return nil
}

// URL http://172.16.180.94:9003/file/annex
// fileName 可以访问到文件 本地路径
// id "图片在数据库的ID",        //非必填，建议不传，若没传则生成UUID
// platname 在后台显示的名字 必须
// name 上传的名字 //非必填
// encodeName 上传的名字 //非必填
// fileType 类型 "video/mp4" 不传默认这个
func Push2Fujian(url string, fileName string, id string, platname string, name string, encodeName string, fileType string) error {
	fileInfo, err := os.Stat(fileName)
	if err != nil {
		return err
	}

	size := fileInfo.Size()
	//fmt.Printf("fileInfo size : %v\n", size)
	howmany := size / chunkSize
	if size%chunkSize != 0 {
		howmany++
	}
	//fmt.Printf("fileInfo howmany : %v\n", howmany)

	if howmany > 1 {
		//分包流程
		var createUploadResourceMsg CreateUploadResourceMsg
		createUploadResourceMsg.Chunks = howmany
		createUploadResourceMsg.Tk = uuid.Must(uuid.NewV4()).String()
		// createUploadResourceMsg.Tk = getTk()
		createUploadResourceMsg.Size = size
		var createUploadResourceRsp CreateUploadResourceRsp
		err = UploadMapV2(url+"/createUploadResource", createUploadResourceMsg.ToMap(), &createUploadResourceRsp)
		if err != nil {
			return err
		}
		//fmt.Printf("createUploadResourceRsp %v\n", createUploadResourceRsp)
		if !createUploadResourceRsp.Success {
			return fmt.Errorf("createUploadResource err")
		}
		file, err := os.Open(fileName)
		if err != nil {
			return err
		}
		defer file.Close()
		var upBase64Msg UpBase64Msg
		buf := make([]byte, chunkSize)
		for i := 0; i < int(howmany); i++ {
			bytesRead, err := file.Read(buf)
			if err != nil && err != io.EOF {
				return err
			}
			if bytesRead == 0 {
				break // 文件结束
			}
			for j := 0; j < 4; j++ {
				upBase64Msg.ChunkSize = chunkSize
				upBase64Msg.Id = id
				upBase64Msg.FileName = platname
				upBase64Msg.Name = name
				if upBase64Msg.Name == "" {
					upBase64Msg.Name = fileName
				}
				upBase64Msg.EncodeName = encodeName
				if upBase64Msg.EncodeName == "" {
					upBase64Msg.EncodeName = fileName
				}
				upBase64Msg.FileType = fileType
				if upBase64Msg.FileType == "" {
					upBase64Msg.FileType = "video/mp4"
				}
				upBase64Msg.LastModifiedDate = fileInfo.ModTime().Format(time.DateTime)
				upBase64Msg.Size = size
				upBase64Msg.Chunks = howmany
				upBase64Msg.Chunk = int64(i)
				upBase64Msg.Uuid = createUploadResourceRsp.Uuid
				var upBase64Rsp UpBase64Rsp
				err = UploadV4(url+"/upload", platname, upBase64Msg.ToMap(), bytes.NewReader(buf[:bytesRead]), &upBase64Rsp, createUploadResourceMsg.Tk)
				if err != nil {
					if j >= 3 {
						return err
					}
					loglog.Handler.Info("UploadV4 : %v", err)
					time.Sleep(time.Millisecond * 300)
					continue
				}
				//fmt.Printf("upBase64Rsp[%d][%d] %v ,err :%v,nowtime:%s\n", i, howmany, upBase64Rsp, err, time.Now().Format(time.DateTime))
				if upBase64Rsp.Success {
					break
				}
				if j >= 3 {
					return fmt.Errorf("push err")
				}
				time.Sleep(time.Millisecond * 300)
			}
		}
	} else {
		//单包上传即可
		var upBase64Msg UpBase64Msg
		upBase64Msg.Id = id
		upBase64Msg.FileName = platname
		upBase64Msg.Name = name
		if upBase64Msg.Name == "" {
			upBase64Msg.Name = fileName
		}
		upBase64Msg.EncodeName = encodeName
		if upBase64Msg.EncodeName == "" {
			upBase64Msg.EncodeName = fileName
		}
		upBase64Msg.FileType = fileType
		if upBase64Msg.FileType == "" {
			upBase64Msg.FileType = "video/mp4"
		}
		upBase64Msg.LastModifiedDate = fileInfo.ModTime().Format(time.DateTime)
		upBase64Msg.Size = size
		buf, err := os.ReadFile(fileName)
		if err != nil {
			return err
		}
		// upBase64Msg.Base64 = base64.StdEncoding.EncodeToString(buf)
		var upBase64Rsp UpBase64Rsp
		for j := 0; j < 4; j++ {
			// err = UploadV3(url+"/uploadBase64", upBase64Msg, &upBase64Rsp, "")
			// err = UploadV4(url+"/upload", platname, upBase64Msg.ToMap(), bytes.NewReader(buf[:]), &upBase64Rsp, "")
			err = UploadV4(url+"/upload", platname, upBase64Msg.ToMap(), bytes.NewReader(buf[:]), &upBase64Rsp, getTk())
			if err != nil {
				if j >= 3 {
					return err
				}
				time.Sleep(time.Millisecond * 300)
				continue
			}
			//fmt.Printf("upBase64Rsp[%d][%d] %v\n", i, howmany, upBase64Rsp)
			if upBase64Rsp.Success {
				break
			}
			if j >= 3 {
				return fmt.Errorf("push err")
			}
			time.Sleep(time.Millisecond * 300)
		}
	}

	return nil
}
