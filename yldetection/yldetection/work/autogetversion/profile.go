package autogetversion

// type FirmwareInfo struct {
// 	Code     string `json:"code"`     //yldetection
// 	Os       string `json:"os"`       //linux
// 	Platform string `json:"platform"` //orinnx
// 	Version  string `json:"version"`  //
// }

type FirmwareInfo struct {
	UpdateDate   string `json:"updateDate"`
	Version      string `json:"version"`
	UpdateRemark string `json:"updateRemark"`
	Os           string `json:"os"`
	Platform     string `json:"platform"`
	Size         int    `json:"size"`
	Code         string `json:"code"`
	AnnexID      string `json:"annexId"`
	FileURL      string `json:"fileUrl"` //这里下载
	FileName     string `json:"fileName"`
	DownloadNum  int    `json:"downloadNum"`
}

type FirmwareRsp struct {
	Msg     string       `json:"msg"`
	Code    int          `json:"code"`
	Data    FirmwareInfo `json:"data"`
	Success bool         `json:"success"`
}
