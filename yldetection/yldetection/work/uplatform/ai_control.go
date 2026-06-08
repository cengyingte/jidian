package uplatform

import (
	"yldetection/models/mmmm"
	"yldetection/user/protocol"
	"yldetection/work/manage"

	"gitee.com/wulalade/hwpack/loglog"
)

func AiStart(p_aicontrol protocol.NodeAiControl) {

	if p_aicontrol.DeviceId != "" {
		// aiscene, err := mmmm.GetAiSceneByCode(p_aicontrol.DeviceId, false)
		// if err == nil {

		// }
	} else {
		aiscene, err := mmmm.GetAiSceneByID(1, false)
		if err == nil {
			//下发模型
			// manage.SendIndexCmd(aiscene.Code, "start", "")
			manage.SendIndexCmd(aiscene.Code, "start", string(protocol.EncodeCmdStr(p_aicontrol)))
		} else {
			loglog.Handler.Warn("not found 1 err %v", err)
		}
	}
}

func AiStop(p_aicontrol protocol.NodeAiControl) {
	if p_aicontrol.DeviceId != "" {
		// aiscene, err := mmmm.GetAiSceneByCode(p_aicontrol.DeviceId, false)
		// if err == nil {

		// }
	} else {
		aiscene, err := mmmm.GetAiSceneByID(1, false)
		if err == nil {
			//下发模型
			// manage.SendIndexCmd(aiscene.Code, "stop", "")
			manage.SendIndexCmd(aiscene.Code, "stop", string(protocol.EncodeCmdStr(p_aicontrol)))
		} else {
			loglog.Handler.Warn("not found 1 err %v", err)
		}
	}
}
