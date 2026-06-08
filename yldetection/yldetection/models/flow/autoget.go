package flow

import (
	"fmt"
	"yldetection/models/mmmm"
)

// func (d *DataDetectionNode) get_real_id() uint {
// 	if d.AiModelId != 0 {
// 		return uint(d.AiModelId)
// 	}
// 	//查找最大的那个
// 	aiModel, err := mmmm.GetAiModelByCodeLast(d.Code)
// 	if err == nil {
// 		return aiModel.ID
// 	}
// 	return 0
// }

// 获取自动过滤的接口
func getAutoFilterate(index int) uint {
	code := fmt.Sprintf("auto_filterate_%d", index)
	aiModel, err := mmmm.GetAiModelByCodeLast(code)
	if err == nil {
		return aiModel.ID
	}
	var new_aiModel mmmm.AiModel
	new_aiModel.Name = code
	new_aiModel.Code = code
	new_aiModel.BaseType = mmmm.BASETYPE_FILTERATE
	new_aiModel.Create()
	return new_aiModel.ID
}

func GetAutoFoundAiModel(index int, code string) (*mmmm.AiModel, error) {
	//先查找最新的库
	aiModel, err := mmmm.GetAiModelByCodeLast(code)
	if err == nil {
		return aiModel, err
	}

	//找不到任何算法,返回自动跳过功能
	filterate := getAutoFilterate(index)
	aiModel, err = mmmm.GetAiModelByID(filterate)
	if err != nil {
		return nil, err
	}

	return aiModel, nil
}
