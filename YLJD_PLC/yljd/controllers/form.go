package controllers

import "encoding/json"

type TableForm struct {
	CmdTpye  string `json:"type"`     //命令类别
	Identify string `json:"identify"` //标识符
	Msg      string `json:"msg"`      //详细信息
}

//根据格式解析传递过来的参数
func ResolutionTableForm(tableForm string) (TableForm, error) {
	u := TableForm{}
	err := json.Unmarshal([]byte(tableForm), &u)
	return u, err
}
