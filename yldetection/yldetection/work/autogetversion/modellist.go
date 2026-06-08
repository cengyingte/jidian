package autogetversion

type ModelListReq struct {
	PageNo    int    `json:"pageNo"`   //第几页
	PageSize  int    `json:"pageSize"` //一页几个
	OrderBy   string `json:"orderBy"`
	Name      string `json:"name"`
	Reqtype   string `json:"type"`
	UsedField string `json:"usedField"`
}

type ModelList struct {
	Msg     string        `json:"msg"`
	Code    int           `json:"code"`
	Success bool          `json:"success"`
	Page    ModelListPage `json:"page"`
}

type ModelListList struct {
	ID         string `json:"id"`
	Remarks    string `json:"remarks"`
	CreateDate string `json:"createDate"`
	UpdateDate string `json:"updateDate"`
	Name       string `json:"name"`
	Code       string `json:"code"`
	Version    string `json:"version"`
	Type       string `json:"type"`
	UsedField  string `json:"usedField"`
	AnnexID    string `json:"annexId"`
	TenantID   string `json:"tenantId,omitempty"`

	PlatformType string `json:"platformType"` //orinnx
}
type ModelListPage struct {
	Count int             `json:"count"`
	List  []ModelListList `json:"list"`
}
