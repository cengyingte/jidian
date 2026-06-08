package doai

import (
	"archive/zip"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"yldetection/models/mmmm"

	"gitee.com/wulalade/hwpack/loglog"
	"gitee.com/wulalade/hwpack/utils"
	"github.com/astaxie/beego/httplib"
	"github.com/mozillazg/go-pinyin"
	uuid "github.com/satori/go.uuid"
)

type ModelInfo struct {
	TaskName     string `json:"task_name"`
	ModelType    string `json:"model_type"`
	ModelName    string `json:"model_name"`
	ModelSize    string `json:"model_size"`
	ModelVersion string `json:"model_version"`
	// Labels       Labels `json:"labels"
	Labels    map[string]string `json:"labels"`
	InputSize int               `json:"input_size"`
}

// type Labels struct {
// 	Num0  string `json:"0"`
// 	Num1  string `json:"1"`
// 	Num2  string `json:"2"`
// 	Num3  string `json:"3"`
// 	Num4  string `json:"4"`
// 	Num5  string `json:"5"`
// 	Num6  string `json:"6"`
// 	Num7  string `json:"7"`
// 	Num8  string `json:"8"`
// 	Num9  string `json:"9"`
// 	Num10 string `json:"10"`
// 	Num11 string `json:"11"`
// 	Num12 string `json:"12"`
// 	Num13 string `json:"13"`
// 	Num14 string `json:"14"`
// 	Num15 string `json:"15"`
// 	Num16 string `json:"16"`
// 	Num17 string `json:"17"`
// 	Num18 string `json:"18"`
// 	Num19 string `json:"19"`
// 	Num20 string `json:"20"`
// }

func unzip(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.Reader.File {
		rc, err := f.Open()
		if err != nil {
			return err
		}
		defer rc.Close()

		path := dest + f.Name

		if f.FileInfo().IsDir() {
			err = os.MkdirAll(path, f.Mode())
			if err != nil {
				return err
			}
		} else {
			err = os.MkdirAll(filepath.Dir(path), f.Mode())
			if err != nil {
				return err
			}
			f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
			if err != nil {
				return err
			}
			defer f.Close()

			_, err = io.Copy(f, rc)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func find_with_key(path string, fileType string) (ret int, outputs []string) {
	var fileList []fs.DirEntry
	//判断目录是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		ret = -1
		return
	}
	//读取目录下的文件列表
	pwdList, err := os.ReadDir(path)
	if err != nil || len(pwdList) == 0 {
		ret = -2
		return
	}
	//查找符合文件类型的文件列表
	for i := 0; i < len(pwdList); i++ {
		if strings.HasSuffix(pwdList[i].Name(), fileType) {
			fileList = append(fileList, pwdList[i])
		}
	}
	//如果没有查找到直接退出
	ret = len(fileList)
	if ret == 0 {
		ret = 0
		return
	}
	//删除所有指定类型的文件
	for i := 0; i < ret; i++ {
		outputs = append(outputs, path+fileList[i].Name())
	}
	return
}
func toPinyin(input string) string {
	p_new := pinyin.NewArgs()
	p_new.Style = pinyin.FirstLetter
	// pinyin.LazyPinyin(input,p_new)
	return strings.Join(pinyin.LazyPinyin(input, p_new), "")
}

func AutoCreatFile(detail *mmmm.AiModel) error {

	if detail.Base64 == "" || detail.BaseName == "" {
		return nil
	}

	path := utils.GetWorkPath() + "/etc/bank/mubiao/" + uuid.Must(uuid.NewV4()).String() + "/"
	if _, err := os.Stat(path); os.IsNotExist(err) {
		//创建目录
		os.MkdirAll(path, os.ModePerm)
	}
	name := fmt.Sprintf("%s/%s", path, detail.BaseName)

	//转存
	base64byte, err := base64.StdEncoding.DecodeString(detail.Base64)
	if err == nil {
		file, err := os.Create(name)
		if err == nil {
			_, err = file.Write(base64byte)
			// if err != nil {
			loglog.Handler.Info("detail %+v write to %s err : %v", detail.BaseName, name, err)
			// }
			file.Close()
		}
	}
	//解压
	unzip(name, path)

	ret, outputs := find_with_key(path, ".onnx")
	if ret > 0 {
		detail.Path = outputs[0]
	}

	var old_aiModelTypeMapOneToOne []mmmm.AiModelTypeMapOneToOne
	//假设有存在设置内容,直接复用原先的对应关系
	last, err := mmmm.GetAiModelByCodeLast(detail.Code)
	if err == nil {
		// detail.MapOneToOne = last.MapOneToOne
		old_aiModelTypeMapOneToOne = last.Get()
	}

	// if detail.MapOneToOne == "" || strings.HasPrefix(detail.MapOneToOne, "[]") {
	ret2, outputs2 := find_with_key(path, "model_info.json")
	if ret2 > 0 {
		fileBody, err := os.ReadFile(outputs2[0])
		if err == nil {
			var u ModelInfo
			err = json.Unmarshal(fileBody, &u)
			if err == nil {
				var aiModelTypeMapOneToOne []mmmm.AiModelTypeMapOneToOne
				for k, v := range u.Labels {
					k_int, _ := strconv.Atoi(k)
					if k_int == 0 {
						if k != "0" {
							continue
						}
					}
					newMapOneToOne := mmmm.AiModelTypeMapOneToOne{
						Key: k_int,
						// Value:      toPinyin(v),
						Value:      (v),
						Remarks:    v,
						Score:      0.6,
						Draw:       true,
						WhenReport: mmmm.WHENREPORTTYPE_FIRST,
						PostId:     1,
					}
					for i := 0; i < len(old_aiModelTypeMapOneToOne); i++ {
						if newMapOneToOne.Value == old_aiModelTypeMapOneToOne[i].Value {
							newMapOneToOne.Remarks = old_aiModelTypeMapOneToOne[i].Remarks
							newMapOneToOne.Score = old_aiModelTypeMapOneToOne[i].Score
							newMapOneToOne.Draw = old_aiModelTypeMapOneToOne[i].Draw
							newMapOneToOne.WhenReport = old_aiModelTypeMapOneToOne[i].WhenReport
							newMapOneToOne.PostId = old_aiModelTypeMapOneToOne[i].PostId
						}
					}
					aiModelTypeMapOneToOne = append(aiModelTypeMapOneToOne, newMapOneToOne)
				}
				detail.Set(aiModelTypeMapOneToOne)
			}
		}
	}
	// }

	//去除赋值
	detail.Base64 = ""
	detail.BaseName = ""
	return nil
}

func AutoCreatFileWithUrl(url string, detail *mmmm.AiModel) error {

	uuid := uuid.Must(uuid.NewV4()).String()
	baseName := uuid + ".zip"
	path := utils.GetWorkPath() + "/etc/bank/mubiao/" + uuid + "/"
	if _, err := os.Stat(path); os.IsNotExist(err) {
		//创建目录
		os.MkdirAll(path, os.ModePerm)
	}
	name := fmt.Sprintf("%s/%s", path, baseName)

	//转存
	req := httplib.Get(url)
	req.SetTimeout(time.Second*20, time.Minute*20)
	req.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
	err := req.ToFile(name)
	if err != nil {
		loglog.Handler.Error("get file err %v", err)
		return err
	}
	//解压
	unzip(name, path)

	ret, outputs := find_with_key(path, ".onnx")
	if ret > 0 {
		detail.Path = outputs[0]
	}
	var old_aiModelTypeMapOneToOne []mmmm.AiModelTypeMapOneToOne
	//假设有存在设置内容,直接复用原先的对应关系
	last, err := mmmm.GetAiModelByCodeLast(detail.Code)
	if err == nil {
		// detail.MapOneToOne = last.MapOneToOne
		old_aiModelTypeMapOneToOne = last.Get()
	}
	// if detail.MapOneToOne == "" || strings.HasPrefix(detail.MapOneToOne, "[]") {
	ret2, outputs2 := find_with_key(path, "model_info.json")
	if ret2 > 0 {
		fileBody, err := os.ReadFile(outputs2[0])
		if err == nil {
			var u ModelInfo
			err = json.Unmarshal(fileBody, &u)
			if err == nil {
				var aiModelTypeMapOneToOne []mmmm.AiModelTypeMapOneToOne
				for k, v := range u.Labels {
					k_int, _ := strconv.Atoi(k)
					if k_int == 0 {
						if k != "0" {
							continue
						}
					}
					newMapOneToOne := mmmm.AiModelTypeMapOneToOne{
						Key: k_int,
						// Value:      toPinyin(v),
						Value:      (v),
						Remarks:    v,
						Score:      0.6,
						Draw:       true,
						WhenReport: mmmm.WHENREPORTTYPE_FIRST,
						PostId:     1,
					}
					for i := 0; i < len(old_aiModelTypeMapOneToOne); i++ {
						if newMapOneToOne.Value == old_aiModelTypeMapOneToOne[i].Value {
							newMapOneToOne.Remarks = old_aiModelTypeMapOneToOne[i].Remarks
							newMapOneToOne.Score = old_aiModelTypeMapOneToOne[i].Score
							newMapOneToOne.Draw = old_aiModelTypeMapOneToOne[i].Draw
							newMapOneToOne.WhenReport = old_aiModelTypeMapOneToOne[i].WhenReport
							newMapOneToOne.PostId = old_aiModelTypeMapOneToOne[i].PostId
						}
					}
					aiModelTypeMapOneToOne = append(aiModelTypeMapOneToOne, newMapOneToOne)
				}
				detail.Set(aiModelTypeMapOneToOne)
			}
		}
	}
	// }

	//去除赋值
	detail.Base64 = ""
	detail.BaseName = ""
	return nil
}
