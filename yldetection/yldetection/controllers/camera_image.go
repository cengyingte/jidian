package controllers

import (
	"encoding/base64"
	"os"
	"strconv"
	"yldetection/models"
	"yldetection/work/task"

	"github.com/astaxie/beego"
)

// type CameraImgCon struct {
// 	beego.Controller
// }

// // /home/xmrbi/project/yldetection/database/back/
// func (c *CameraImgCon) PostCameraImgCon() {

// 	imgID := c.GetString("imgID")
// 	user_id, err := strconv.Atoi(imgID)
// 	if err != nil {
// 		return
// 	}
// 	imgPath := task.GetImagePath(uint(user_id))
// 	f1, err := os.Open(imgPath)
// 	if err != nil {
// 		return
// 	}
// 	defer f1.Close()
// 	bytes, _ := ioutil.ReadAll(f1)
// 	c.Ctx.WriteString(string(bytes))

// }

type CameraImgCon2 struct {
	beego.Controller
}

// /home/xmrbi/project/yldetection/database/back/
func (c *CameraImgCon2) PostCameraImgCon2() {
	code := models.ERROR

	sceneID := c.GetString("scene")
	user_id, err := strconv.Atoi(sceneID)
	var sourcebufferBase64 string
	if err == nil {
		imgPath := task.GetImagePath(uint(user_id))
		f1, err := os.Open(imgPath)
		if err == nil {
			defer f1.Close()
			fi, _ := os.Stat(imgPath)
			sourcebuffer := make([]byte, fi.Size())
			n, err := f1.Read(sourcebuffer)
			if err == nil {
				sourcebufferBase64 = base64.StdEncoding.EncodeToString(sourcebuffer[:n])
				code = models.SUCCSE
			}
		}
	}

	c.Data["json"] = map[string]interface{}{
		"msg":  sourcebufferBase64,
		"code": code,
	}
	c.ServeJSON()
}

// type CameraImgCon3 struct {
// 	beego.Controller
// }

// // 强制rtsp抓图
// // /home/xmrbi/project/yldetection/database/back/
// func (c *CameraImgCon3) PostCameraImgShapCon() {

// 	imgID := c.GetString("imgID")
// 	user_id, err := strconv.Atoi(imgID)
// 	if err != nil {
// 		return
// 	}
// 	imgPath := task.GetImagePath(uint(user_id))
// 	f1, err := os.Open(imgPath)
// 	if err != nil {
// 		return
// 	}
// 	defer f1.Close()
// 	bytes, _ := ioutil.ReadAll(f1)
// 	c.Ctx.WriteString(string(bytes))

// }
