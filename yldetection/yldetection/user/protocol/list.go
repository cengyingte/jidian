package protocol

type AiReq struct {
	Image     string        `json:"image"`
	UUID      string        `json:"UUID"` //唯一标识符
	Big       bool          `json:"big"`
	AiControl NodeAiControl `json:"ai_control"`
}
