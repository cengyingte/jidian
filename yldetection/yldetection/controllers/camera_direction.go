package controllers

import (
	"encoding/json"
	"yldetection/models"
	"yldetection/work/manage"
	"yldetection/work/task"

	"github.com/astaxie/beego"
)

type CameraDirectionCon struct {
	beego.Controller
}

type areas struct {
	X uint `json:"x"`
	Y uint `json:"y"`
}
type DireStr struct {
	Id uint `json:"id"`
	//AreaNum   uint    `json:"area_num"`
	Direction string  `json:"name"`
	Area      []areas `json:"direction"`
}

func (c *CameraDirectionCon) PostCameraDirectionCon() {
	TableForm := c.GetString("TableForm")
	res, err := ResolutionTableForm(TableForm)
	beego.Info("PostCameraDirectionCon", res)
	code := models.SUCCSE
	if err == nil {
		if res.CmdTpye == "add" {
			u := DireStr{}
			if json.Unmarshal([]byte(res.Msg), &u) == nil {
				beego.Info("DireStr", u)
				if len(u.Area) == 4 {
					mangeT, ok := manage.Get(u.Id)
					var flag bool
					if ok {
						for _, value := range mangeT.Camera.Area {
							//存在名字相同的修改
							if value.AreaName == u.Direction {
								value.UpAreaParas(map[string]interface{}{
									"enable": true,
									"ax":     u.Area[0].X,
									"ay":     u.Area[0].Y,
									"bx":     u.Area[1].X,
									"by":     u.Area[1].Y,
									"cx":     u.Area[2].X,
									"cy":     u.Area[2].Y,
									"dx":     u.Area[3].X,
									"dy":     u.Area[3].Y,
								})
								flag = true
								task.UpMange(u.Id)
							}
						}
						//不存在则添加
						if !flag {
							areasPara, err := models.GetAreasByUserIdAndAreaNum(u.Id, mangeT.Camera.Num)
							if err == nil {
								areasPara.UpAreaParas(map[string]interface{}{
									"enable":    true,
									"area_name": u.Direction,
									"ax":        u.Area[0].X,
									"ay":        u.Area[0].Y,
									"bx":        u.Area[1].X,
									"by":        u.Area[1].Y,
									"cx":        u.Area[2].X,
									"cy":        u.Area[2].Y,
									"dx":        u.Area[3].X,
									"dy":        u.Area[3].Y,
								})
								task.UpMange(u.Id)
							}
						}
					}
				}

				c.Data["json"] = map[string]interface{}{
					"msg":  "successful",
					"code": code,
				}
			}

		} else if res.CmdTpye == "del" {
			u := DireStr{}
			if json.Unmarshal([]byte(res.Msg), &u) == nil {
				beego.Info("del DireStr", u)
				areasPara, err := models.GetAreasByUserIdAndAreaName(u.Id, u.Direction)
				if err == nil {
					err := areasPara.UpAreaPara("enable", false)
					if err == nil {
						task.UpMange(u.Id)
					}
				}
			}
			c.Data["json"] = map[string]interface{}{
				"msg":  "successful",
				"code": code,
			}

		} else if res.CmdTpye == "read" {
			u := DireStr{}
			if json.Unmarshal([]byte(res.Msg), &u) == nil {
				beego.Info("read DireStr", u)
				var area [4]areas
				areasPara, err := models.GetAreasByUserIdAndAreaName(u.Id, u.Direction)
				if err == nil {
					area[0].X = areasPara.AX
					area[0].Y = areasPara.AY
					area[1].X = areasPara.BX
					area[1].Y = areasPara.BY
					area[2].X = areasPara.CX
					area[2].Y = areasPara.CY
					area[3].X = areasPara.DX
					area[3].Y = areasPara.DY
				}
				c.Data["json"] = map[string]interface{}{
					"msg":  area,
					"code": code,
				}
			}

		}
	}

	c.ServeJSON()
}
