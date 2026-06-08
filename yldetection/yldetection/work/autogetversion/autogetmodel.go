package autogetversion

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"time"
)

func (p *ModelListReq) ToMap() map[string]string {
	var req map[string]string = make(map[string]string)
	req["pageNo"] = strconv.Itoa(p.PageNo)
	req["pageSize"] = strconv.Itoa(p.PageSize)
	req["orderBy"] = p.OrderBy
	req["name"] = p.Name
	req["type"] = p.Reqtype
	req["usedField"] = p.UsedField
	return req
}

func (p *ModelParaReq) ToMap() map[string]string {
	var req map[string]string = make(map[string]string)
	req["pageNo"] = strconv.Itoa(p.PageNo)
	req["pageSize"] = strconv.Itoa(p.PageSize)
	req["orderBy"] = p.OrderBy
	req["algModel.id"] = p.AlgModelId
	return req
}

// func GetModelList(url string, p *ModelListReq, hander, token string) (error, *ModelListPage) {
// 	var res ModelList
// 	var err error
// 	if url == "" {
// 		return err, &res.Page
// 	}
// 	if p == nil {
// 		return err, &res.Page
// 	}
// 	req := p.ToMap()
// 	err = getMapToken(url, req, &res, hander, token)
// 	return err, &res.Page
// }

// func GetOneModelList(url string, p *ModelParaReq, hander, token string) (error, *ModelParaPage) {
// 	var res ModelPara
// 	var err error
// 	if url == "" {
// 		return err, &res.Page
// 	}
// 	if p == nil {
// 		return err, &res.Page
// 	}
// 	req := p.ToMap()
// 	err = getMapToken(url, req, &res, hander, token)
// 	return err, &res.Page
// }

func GetModelList(url string, p *ModelListReq, handers map[string]string) (error, *ModelListPage) {
	var res ModelList
	var err error
	if url == "" {
		return err, &res.Page
	}
	if p == nil {
		return err, &res.Page
	}
	req := p.ToMap()
	err = getMapWithHanders(url, req, &res, handers)
	return err, &res.Page
}

func GetOneModelList(url string, p *ModelParaReq, handers map[string]string) (error, *ModelParaPage) {
	var res ModelPara
	var err error
	if url == "" {
		return err, &res.Page
	}
	if p == nil {
		return err, &res.Page
	}
	req := p.ToMap()
	err = getMapWithHanders(url, req, &res, handers)
	return err, &res.Page
}

func GetTk() string {
	return base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("xmrbi-file-%d", time.Now().UnixMilli())))
}
