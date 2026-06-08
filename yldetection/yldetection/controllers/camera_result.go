package controllers

import (
	"strconv"
	"yldetection/work/manage"

	"github.com/astaxie/beego"
)

type CameraResultCon struct {
	beego.Controller
}

type CameraResult_t struct {
	ID         uint   `json:"id"`
	DireName   string `json:"direName"`
	PlateNo    string `json:"plateNo"`
	PlateColor string `json:"plateColor"`
	CarType    string `json:"carType"`
	Time       string `json:"time"`
	FileName   string `json:"fileName"`
	Event      string `json:"event"`
	// EventId    int    `json:"event_id"`
	EventId string `json:"event_id"`
}

func (c *CameraResultCon) GetCameraResultCon() {

	c.ServeJSON()
}

func (c *CameraResultCon) PostCameraResultCon() {

	//fmt.Println("PostCameraResultCon c:", c.Input())
	TableForm := c.GetString("TableForm")
	//fmt.Println("PostCameraResultCon", TableForm)
	res, err := ResolutionTableForm(TableForm)
	if err == nil {
		if res.CmdTpye == "read" {
			userId, err := strconv.Atoi(res.Identify)
			if err != nil {
				c.Data["json"] = map[string]interface{}{
					"msg":  "err",
					"code": 200,
				}
				c.ServeJSON()
				return
			}
			cameraResults := make([]CameraResult_t, 0)

			if uint(userId) == 0xff {
				mangeTs := manage.GetAllMange()
				for _, mange := range mangeTs {
					for _, v := range mange.LastEvents.Events {
						cameraResult := CameraResult_t{
							ID:       uint(userId),
							DireName: v.RegionName,
							// EventId:  v.Id,
							EventId: v.Id_s,
							Event:   v.Event,
							Time:    v.Enterlocaltime,
						}
						cameraResults = append(cameraResults, cameraResult)
					}
				}
			} else {
				mangeT, ok := manage.Get(uint(userId))
				if ok {
					for _, v := range mangeT.LastEvents.Events {
						cameraResult := CameraResult_t{
							ID:       uint(userId),
							DireName: v.RegionName,
							// EventId:  v.Id,
							EventId: v.Id_s,
							Event:   v.Event,
							Time:    v.Enterlocaltime,
						}
						cameraResults = append(cameraResults, cameraResult)
					}
				}

			}

			c.Data["json"] = map[string]interface{}{
				"msg":  cameraResults,
				"code": 200,
			}
		} else if res.CmdTpye == "readdirection" {
			userId, err := strconv.Atoi(res.Identify)
			if err != nil {
				c.Data["json"] = map[string]interface{}{
					"msg":  "err",
					"code": 200,
				}
				c.ServeJSON()
				return
			}
			cameraResults := make([]CameraResult_t, 0)
			mangeT, ok := manage.Get(uint(userId))
			if ok {
				count := mangeT.GetUsedCount()
				for i := 0; i < count; i++ {
					cameraResult := CameraResult_t{
						ID:       uint(userId),
						DireName: mangeT.Quad[i].LocalName,
					}
					cameraResults = append(cameraResults, cameraResult)
				}
			}

			c.Data["json"] = map[string]interface{}{
				"msg":  cameraResults,
				"code": 200,
			}
		}
	}
	c.ServeJSON()
}
