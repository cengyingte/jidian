package task

import (
	"snpack/gdo/gall"
	"yldetection/models/mmmm"
)

func getPointReal(real_width, real_height int, aiModelLabelPara_one *mmmm.AiModelLabelPara) string {

	if aiModelLabelPara_one.PointsCala != "" && real_height == aiModelLabelPara_one.RealHeight && real_width == aiModelLabelPara_one.RealWidth {
		return aiModelLabelPara_one.PointsCala
	} else {
		//参考宽和高,转换长宽的比例
		refer_width := aiModelLabelPara_one.Width
		refer_height := aiModelLabelPara_one.Height
		ws := float64(real_width) / float64(refer_width)
		hs := float64(real_height) / float64(refer_height)
		areas := aiModelLabelPara_one.Areas
		areas_len := aiModelLabelPara_one.AreasMax
		for i := 0; i < areas_len; i++ {
			areas[i].X = areas[i].X * ws
			areas[i].Y = areas[i].Y * hs
		}
		aiModelLabelPara_one.PointsCala = string(gall.EncodePack(areas[:areas_len]))
		aiModelLabelPara_one.RealHeight = refer_height
		aiModelLabelPara_one.RealWidth = real_width
		if aiModelLabelPara_one.PointsCala != "" {
			return aiModelLabelPara_one.PointsCala
		}
	}

	return aiModelLabelPara_one.Points
}

func getRealAiArea(v *AiTask, ClassID int) *AiArea {
	var aiArea *AiArea
	for i := 0; i < len(v.aiAreas); i++ {
		if ClassID == v.aiAreas[i].aiModelTypeMapOneToOne.Key {
			aiArea = &v.aiAreas[i]
			break
		}
	}
	return aiArea
}
