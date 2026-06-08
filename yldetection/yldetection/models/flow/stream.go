package flow

import (
	"fmt"
	"yldetection/models/mmmm"

	"gitee.com/wulalade/hwpack/loglog"
)

func OneStream(ai_scene_id, ai_model_id, ai_model_label_id uint, saveFlag bool, num int, stream string) {
	code := fmt.Sprintf("%d%02d", ai_scene_id, num)
	aiStream, err := mmmm.GeAiStreamByCode(code)
	if err == nil {
		if saveFlag != aiStream.SaveFlag ||
			aiStream.AiSceneID != ai_scene_id ||
			aiStream.AiModelID != ai_model_id ||
			aiStream.AiModelLabelID != ai_model_label_id ||
			aiStream.Url != stream {
			aiStream.Url = stream
			aiStream.SaveFlag = saveFlag
			aiStream.AiSceneID = ai_scene_id
			aiStream.AiModelID = ai_model_id
			aiStream.AiModelLabelID = ai_model_label_id
			aiStream.UpallAiStream()
		}
	} else {
		aiStream.Url = stream
		aiStream.Code = code
		aiStream.SaveFlag = saveFlag
		aiStream.Num = num
		aiStream.AiSceneID = ai_scene_id
		aiStream.AiModelID = ai_model_id
		aiStream.AiModelLabelID = ai_model_label_id
		//添加
		aiStream.Create()
	}
}

func auto_creat_stream(ai_scene_id, ai_model_id, ai_model_label_id uint, aiModelLabel *mmmm.AiModelLabel) {
	stream := ""
	back_stream := ""
	camera_aiModelLabel, err := mmmm.GetAiModelLabelByAiSceneID2Order(ai_scene_id, 1)
	if err == nil {
		aiModel, err := mmmm.GetAiModelByID(camera_aiModelLabel.AiModelID)
		if err == nil {
			stream = aiModel.Rtsp
			if aiModel.ConnectType == 1 {
				stream = aiModel.Rtmp
			} else if aiModel.ConnectType == 2 {
				stream = aiModel.Hls
			} else if aiModel.ConnectType == 3 {
				stream = ""
			} else if aiModel.ConnectType == 4 {
				stream = aiModel.Usb
			}
			back_stream = aiModel.BackStream
		}
	}
	aiModelLabelPara := aiModelLabel.GetAiModelLabelParaWithStream()
	OneStream(ai_scene_id, ai_model_id, ai_model_label_id, aiModelLabelPara.Stream_1, 1, "")
	OneStream(ai_scene_id, ai_model_id, ai_model_label_id, aiModelLabelPara.Stream_2, 2, "")
	OneStream(ai_scene_id, ai_model_id, ai_model_label_id, aiModelLabelPara.Stream_3, 3, stream)
	OneStream(ai_scene_id, ai_model_id, ai_model_label_id, aiModelLabelPara.Stream_4, 4, back_stream)
}

func one_stream_first(ai_scene_id uint, num int, stream string) {
	code := fmt.Sprintf("%d%02d", ai_scene_id, num)
	aiStream, err := mmmm.GeAiStreamByCode(code)
	if err == nil {
		if aiStream.AiSceneID != ai_scene_id ||
			aiStream.Url != stream {
			aiStream.Url = stream
			aiStream.AiSceneID = ai_scene_id
			aiStream.UpallAiStream()
		}
	} else {
		aiStream.Url = stream
		aiStream.Code = code
		aiStream.SaveFlag = false
		aiStream.Num = num
		aiStream.AiSceneID = ai_scene_id
		//添加
		aiStream.Create()
	}
}

func auto_first_stream(ai_scene_id uint) {
	stream := ""
	back_stream := ""
	camera_aiModelLabel, err := mmmm.GetAiModelLabelByAiSceneID2Order(ai_scene_id, 1)
	if err == nil {
		aiModel, err := mmmm.GetAiModelByID(camera_aiModelLabel.AiModelID)
		if err == nil {
			stream = aiModel.Rtsp
			if aiModel.ConnectType == 1 {
				stream = aiModel.Rtmp
			} else if aiModel.ConnectType == 2 {
				stream = aiModel.Hls
			} else if aiModel.ConnectType == 3 {
				stream = ""
			} else if aiModel.ConnectType == 4 {
				stream = aiModel.Usb
			} else if aiModel.ConnectType == 5 {
				stream = aiModel.OnvifUrl
			}
			back_stream = aiModel.BackStream
		}
	}
	loglog.Handler.Info("ai_scene_id:%d, stream:%s, back_stream:%s", ai_scene_id, stream, back_stream)
	one_stream_first(ai_scene_id, 1, "")
	one_stream_first(ai_scene_id, 2, "")
	one_stream_first(ai_scene_id, 3, stream)
	one_stream_first(ai_scene_id, 4, back_stream)
}
