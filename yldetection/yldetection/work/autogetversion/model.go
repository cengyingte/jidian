package autogetversion

type ModelParaReq struct {
	PageNo     int    `json:"pageNo"`   //第几页
	PageSize   int    `json:"pageSize"` //一页几个
	OrderBy    string `json:"orderBy"`
	AlgModelId string `json:"algModel.id"`
}

type ModelPara struct {
	Msg     string        `json:"msg"`
	Code    int           `json:"code"`
	Success bool          `json:"success"`
	Page    ModelParaPage `json:"page"`
}

// type CreateBy struct {
// 	ID           string        `json:"id"`
// 	PlainFlag    bool          `json:"plainFlag"`
// 	CipherFlag   bool          `json:"cipherFlag"`
// 	RoleNames    string        `json:"roleNames"`
// 	Admin        bool          `json:"admin"`
// 	RoleNameList []interface{} `json:"roleNameList"`
// 	RoleIDList   []interface{} `json:"roleIdList"`
// 	RoleIds      string        `json:"roleIds"`
// }

//	type UpdateBy struct {
//		ID           string        `json:"id"`
//		PlainFlag    bool          `json:"plainFlag"`
//		CipherFlag   bool          `json:"cipherFlag"`
//		RoleNames    string        `json:"roleNames"`
//		Admin        bool          `json:"admin"`
//		RoleNameList []interface{} `json:"roleNameList"`
//		RoleIDList   []interface{} `json:"roleIdList"`
//		RoleIds      string        `json:"roleIds"`
//	}
type AlgModel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ModelParaList struct {
	ID      string `json:"id"`
	Remarks string `json:"remarks"` //说明
	// CreateBy   CreateBy `json:"createBy"`
	CreateDate string `json:"createDate"` //创建日期
	// UpdateBy   UpdateBy `json:"updateBy"`
	UpdateDate string   `json:"updateDate"` //更新日期
	AlgModel   AlgModel `json:"algModel"`   //意义不明
	Version    string   `json:"version"`    //版本
	AnnexID    string   `json:"annexId"`
	FileUrl    string   `json:"fileUrl"` //文件下载地址 ?tk={tk}
}

type ModelParaPage struct {
	Count int             `json:"count"`
	List  []ModelParaList `json:"list"`
}
