package ghttpreq

type GHttpReqArry_t struct {
	Name  string `json:"name"`  //%xx% 作为其他参数的输入 %cc->dd% 映射为cc的dd
	Value string `json:"value"` //%yy% 取其他参数的输出  %aa->bb% 取aa内部的bb
}

type GHttpReqPara_t struct {
	Url       string           `json:"url"`
	Method    string           `json:"method"`
	Params    []GHttpReqArry_t `json:"params"`
	Headers   []GHttpReqArry_t `json:"headers"`
	Bodys     []GHttpReqArry_t `json:"bodys"`
	Responses []GHttpReqArry_t `json:"responses"`
}

// type GHttpReqHandler struct {
// 	GHttpReqPara GHttpReqPara_t
// }

type TargetInfo struct {
	Id      int       `json:"track_id"`    //识别id
	ClassID int       `json:"class_label"` //种类
	Box     []float32 `json:"box"`         //位置信息
	Score   float32   `json:"score"`       //置信度
	// Attribute Attribute `json:"attribute,omitempty"` //结构化的一些属性
}

type TargetRec struct {
	Num         int          `json:"results_length"`
	TargetInfos []TargetInfo `json:"results"`
	Time        string       `json:"time,omitempty"`
}

// func FloatToString(input_num float64) string {
// 	// to convert a float number to a string
// 	return strconv.FormatFloat(input_num, 'f', 8, 64)
// }

type ImageURL struct {
	URL string `json:"url"`
}
type MessagesContent struct {
	ContentType string   `json:"type"`
	Text        string   `json:"text,omitempty"`
	ImageURL    ImageURL `json:"image_url,omitempty"`
}
type Messages struct {
	Role            string            `json:"role"`
	MessagesContent []MessagesContent `json:"content"`
}

type MessagesRespond struct {
	ID    string `json:"id"`
	Model string `json:"model"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
	Choices []struct {
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
		Index        int    `json:"index"`
	} `json:"choices"`
}
