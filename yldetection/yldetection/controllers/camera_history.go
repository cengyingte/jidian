package controllers

import (
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"os"
	"snpack/gcv"
	"strconv"
	"yldetection/models"

	"github.com/astaxie/beego"
)

type HistoryReqForm struct {
	UserId    uint   `json:"userId"`    //对应ipCamer的id
	LogicNum  uint   `json:"logicNum"`  //区域逻辑编号
	Page      int    `json:"page"`      //第几页
	PageSize  int    `json:"pageSize"`  //页面大小
	Order     string `json:"order"`     //排序规则
	StartTime string `json:"startTime"` //起始时间
	EndTime   string `json:"endTime"`   //结束时间
	EventId   int    `json:"event_id"`  //事件标签 0为不选定
}

type HistoryResults struct {
	ID         uint   `json:"id"`
	LogicNum   uint   `json:"logicNum"`
	LocalName  string `json:"direName"`
	Time       string `json:"time"`
	Whether    bool   `json:"whether"`
	PlateNo    string `json:"plateNo"`
	PlateColor string `json:"plateColor"`
	CarType    string `json:"carType"`
	Path       string `json:"path"`
	// EventId    int     `json:"event_id"` //事件类型
	EventId  string  `json:"event_id"` //事件类型
	Event    string  `json:"event"`    //事件类型
	SubEvent string  `json:"subevent"` //事件类型
	BoxX1    float64 `json:"box_x1"`   //点位信息x1
	BoxY1    float64 `json:"box_y1"`   //点位信息Y1
	BoxX2    float64 `json:"box_x2"`   //点位信息x2
	BoxY2    float64 `json:"box_y2"`   //点位信息Y2
	Score    float64 `json:"score"`    //置信度
	ResultId uint    `json:"resultId"`
}

type HistoryRspForm struct {
	Count   int              `json:"count"`
	Results []HistoryResults `json:"results"`
}

type HistoryResult struct {
	beego.Controller
}

func (c *HistoryResult) PostHistoryReuslt() {
	historyReqForm := c.GetString("HistoryReqForm")
	//fmt.Println("HistoryReqForm", historyReqForm)
	u := HistoryReqForm{}
	err := json.Unmarshal([]byte(historyReqForm), &u)
	if err == nil {
		//fmt.Println("HistoryReqForm", u)
		// res, count := models.ListResults(u.UserId, u.LogicNum, u.Page, u.PageSize, u.Order, u.StartTime, u.EndTime)
		res, count := models.ListResultsEventId(u.UserId, u.LogicNum, u.Page, u.PageSize, u.Order, u.StartTime, u.EndTime, u.EventId)
		historyResults := make([]HistoryResults, 0)
		var history HistoryResults
		// fmt.Printf("HistoryReqForm %+v\n", res)
		for _, value := range res {
			history.ID = value.UserID
			history.LogicNum = value.LogicNum
			history.LocalName = value.LocalName
			history.Time = value.CreatedAt.Format("2006-01-02 15:04:05.000")
			history.Whether = value.Whether
			history.PlateNo = value.PlateNo
			history.PlateColor = value.PlateColor
			history.CarType = value.CarType
			history.Path = value.ImgPath
			// history.EventId = int(value.EventId)
			history.EventId = value.EventId
			history.Event = value.Event
			history.SubEvent = value.SubEvent
			history.BoxX1 = value.BoxX1
			history.BoxY1 = value.BoxY1
			history.BoxX2 = value.BoxX2
			history.BoxY2 = value.BoxY2
			history.Score = value.Score
			history.ResultId = value.ID

			historyResults = append(historyResults, history)
		}
		rsp := HistoryRspForm{
			Results: historyResults,
			Count:   int(count),
		}
		c.Data["json"] = map[string]interface{}{
			"msg":  rsp,
			"code": models.SUCCSE,
		}

	}
	c.ServeJSON()
}

type HistoryImg struct {
	beego.Controller
}

func (c *HistoryImg) PostHistoryImg() {
	path := c.GetString("HistoryImgPath")
	beego.Info("PostHistoryImg", path)
	resultId, err := strconv.Atoi(path)
	if err == nil {
		result, err := models.GetResultByIdOne(uint(resultId))
		if err == nil {
			// sourcebufferBase64, err := base64.StdEncoding.DecodeString(result.ImgBase64)
			// if err == nil {
			// 	c.Ctx.WriteString(string(sourcebufferBase64))
			// 	return
			// }
			if _, err := os.Stat(result.ImgPath); os.IsNotExist(err) {
				return
			}
			mat := gcv.IMRead(result.ImgPath, gcv.IMReadUnchanged)
			defer mat.Close()
			red := color.RGBA{255, 0, 0, 0}
			rectangle := image.Rectangle{
				Min: image.Point{X: int(result.BoxX1), Y: int(result.BoxY1)},
				Max: image.Point{X: int(result.BoxX2), Y: int(result.BoxY2)},
			}
			gcv.Rectangle(&mat, rectangle, red, 2)
			jpgdate, _ := gcv.IMEncode(gcv.JPEGFileExt, mat)
			c.Ctx.WriteString(string(jpgdate))
			// f1, err := os.Open(result.ImgPath)
			// if err != nil {
			// 	return
			// }
			// defer f1.Close()
			// bytes, _ := ioutil.ReadAll(f1)
			// c.Ctx.WriteString(string(bytes))
		}
	}
	c.ServeJSON()

}

type HistoryImg2 struct {
	beego.Controller
}

func (c *HistoryImg2) PostHistoryImg2() {
	code := models.ERROR
	var sourcebufferBase64 string
	path := c.GetString("HistoryImgPath")
	beego.Info("PostHistoryImg2", path)
	resultId, err := strconv.Atoi(path)
	if err == nil {
		result, err := models.GetResultByIdOne(uint(resultId))
		if err == nil {
			// sourcebufferBase64, err := base64.StdEncoding.DecodeString(result.ImgBase64)
			// if err == nil {
			// 	c.Ctx.WriteString(string(sourcebufferBase64))
			// 	return
			// }
			if _, err := os.Stat(result.ImgPath); os.IsNotExist(err) {
				beego.Info("PostHistoryImg2", err)
				return
			}
			mat := gcv.IMRead(result.ImgPath, gcv.IMReadUnchanged)
			defer mat.Close()
			red := color.RGBA{255, 0, 0, 0}
			rectangle := image.Rectangle{
				Min: image.Point{X: int(result.BoxX1), Y: int(result.BoxY1)},
				Max: image.Point{X: int(result.BoxX2), Y: int(result.BoxY2)},
			}
			gcv.Rectangle(&mat, rectangle, red, 2)
			jpgdate, _ := gcv.IMEncode(gcv.JPEGFileExt, mat)
			// c.Ctx.WriteString(string(jpgdate))
			sourcebufferBase64 = base64.StdEncoding.EncodeToString(jpgdate)
			code = models.SUCCSE
			// f1, err := os.Open(result.ImgPath)
			// if err != nil {
			// 	return
			// }
			// defer f1.Close()
			// bytes, _ := ioutil.ReadAll(f1)
			// c.Ctx.WriteString(string(bytes))
		} else {
			beego.Info("PostHistoryImg2", err)
		}
	}
	c.Data["json"] = map[string]interface{}{
		"msg":  sourcebufferBase64,
		"code": code,
	}
	c.ServeJSON()

}
