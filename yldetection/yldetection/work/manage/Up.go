package manage

import "yldetection/models"

func GetMangeFromDb(user_id uint) (MangeT, bool) {
	var mangeT MangeT
	camera, err := models.GetCameraByID(user_id, true)
	if err == nil {
		mangeT.Camera = camera
		mangeT.Camera.Num = 0
		for k, v := range mangeT.Camera.Area {
			//只允许8个,且得启用
			if k > models.MaxArea || !v.Enable {
				break
			}
			mangeT.Camera.Num++
			mangeT.Quad[k].LogicNum = v.AreaNum
			mangeT.Quad[k].LocalName = v.AreaName
			mangeT.Quad[k].A.X = v.AX
			mangeT.Quad[k].A.Y = v.AY
			mangeT.Quad[k].B.X = v.BX
			mangeT.Quad[k].B.Y = v.BY
			mangeT.Quad[k].C.X = v.CX
			mangeT.Quad[k].C.Y = v.CY
			mangeT.Quad[k].D.X = v.DX
			mangeT.Quad[k].D.Y = v.DY
		}
		return mangeT, true
	}
	return mangeT, false
}
