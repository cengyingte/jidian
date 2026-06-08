package uplatform

import (
	"snpack/gdo/gall/gmubiaojiance"
	"sync"
	"time"
	"yldetection/internal/noqM"
	"yldetection/models/mmmm"
	"yldetection/user/globe"
	"yldetection/user/protocol"
	"yldetection/work/doai"
	"yldetection/work/manage"

	"gitee.com/wulalade/hwpack/loglog"
	uuid "github.com/satori/go.uuid"
)

var aimodelmux sync.Mutex

func AiModelDown(p_aicontrol protocol.NodeAiModel) {
	var u mmmm.AiModel
	u.Name = p_aicontrol.ModelCode
	u.Code = p_aicontrol.ModelCode
	u.BaseType = mmmm.BASETYPE_MODEL
	u.Version = time.Now().Format(time.DateTime)
	u.Remarks = p_aicontrol.ModelCode
	err := doai.AutoCreatFileWithUrl(p_aicontrol.ModelUrl, &u)
	if err == nil {
		u.Create()

		go func() {
			aimodelmux.Lock()
			//加载转换模型
			newModel := gmubiaojiance.OneHandler("9999999", u.Path, 9999999, 0, 0)
			newModel.Close()
			aimodelmux.Unlock()
		}()
	}

	var p protocol.NodeAiModelRsp
	p.SerialId = uuid.Must(uuid.NewV4()).String()
	p.CmdType = protocol.D_Node_AI_MODEL_RSP
	p.ClientId = globe.GetMqttClientId()
	p.ProductId = globe.GetProductId()
	p.Live = "on"

	p.DeviceId = p_aicontrol.DeviceId
	p.CommandId = p_aicontrol.CommandId
	if err == nil {
		p.Success = true
	} else {
		p.Success = false
		p.ErrMessage = err.Error()
	}
	data, err := protocol.EncodeCmd(p)
	if err == nil {
		noqM.PubMsg(noqM.PLATFORM_SEND, data)
	}
}

func AiModelCloud(p_aicontrol protocol.NodeAiControl) {

	if p_aicontrol.DeviceId != "" {
		// aiscene, err := mmmm.GetAiSceneByCode(p_aicontrol.DeviceId, false)
		// if err == nil {

		// }
	} else {
		aiscene, err := mmmm.GetAiSceneByID(1, false)
		if err == nil {
			//修改模型
			manage.SendIndexCmd(aiscene.Code, "edit", string(protocol.EncodeCmdStr(p_aicontrol)))
		} else {
			loglog.Handler.Warn("not found 1 err %v", err)
		}
	}
}
