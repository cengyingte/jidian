package flow

import (
	"encoding/json"
	"yldetection/models/mmmm"

	"gitee.com/wulalade/hwpack/loglog"
)

func (j *JSONData) camera_find(srcId string) string {
	for i := 0; i < len(j.Cells); i++ {
		if j.Cells[i].Shape == Shape_EDGE {
			if j.Cells[i].Source.Cell == srcId {
				return j.Cells[i].Target.Cell
			}
		}
	}
	return ""
}

func (j *JSONData) camera_finds(srcId string) []string {
	var arrys []string
	for i := 0; i < len(j.Cells); i++ {
		if j.Cells[i].Shape == Shape_EDGE {
			if j.Cells[i].Source.Cell == srcId {
				arrys = append(arrys, j.Cells[i].Target.Cell)
			}
		}
	}
	return arrys
}

func (j *JSONData) camera_crc(ai_scene_id uint, index *int, wantCellType string, wantNextId string) string {
	for i := 0; i < len(j.Cells); i++ {
		if wantCellType != "" {
			if j.Cells[i].CellType == wantCellType {
				if wantCellType == CellType_CameraTask {
					var u DataCameraTask
					err := JSONDecode(JSONEncode(j.Cells[i].Data), &u)
					if err == nil {
						var aiModelLabel mmmm.AiModelLabel
						aiModelLabel.AiModelID = uint(u.ID)
						*index++
						aiModelLabel.Num = *index
						aiModelLabel.AiSceneID = ai_scene_id
						aiModelLabel.Interval = u.Interval
						aiModelLabel.Create()

						//直播流和录像的初次添加
						auto_first_stream(ai_scene_id)

						//查找next的id
						return j.camera_find(j.Cells[i].Id)
					} else {
						loglog.Handler.Info("err : %v,data %s", err, JSONEncode(j.Cells[i].Data))
					}
				} else if wantCellType == CellType_ApiServer {
					var u DataAPITask
					err := JSONDecode(JSONEncode(j.Cells[i].Data), &u)
					if err == nil {
						var aiModelLabel mmmm.AiModelLabel
						aiModelLabel.AiModelID = uint(u.ID)
						*index++
						aiModelLabel.Num = *index
						aiModelLabel.AiSceneID = ai_scene_id
						aiModelLabel.Create()
						//查找next的id
						return j.camera_find(j.Cells[i].Id)
					} else {
						loglog.Handler.Info("err : %v,data %s", err, JSONEncode(j.Cells[i].Data))
					}
				} else if wantCellType == CellType_RmqTask {
					var u DataRmqTask
					err := JSONDecode(JSONEncode(j.Cells[i].Data), &u)
					if err == nil {
						var aiModelLabel mmmm.AiModelLabel
						aiModelLabel.AiModelID = uint(u.ID)
						*index++
						aiModelLabel.Num = *index
						aiModelLabel.AiSceneID = ai_scene_id
						aiModelLabel.Paras = u.Paras
						aiModelLabel.Create()
						//查找next的id
						return j.camera_find(j.Cells[i].Id)
					} else {
						loglog.Handler.Info("err : %v,data %s", err, JSONEncode(j.Cells[i].Data))
					}
				} else if wantCellType == CellType_ResultTask {
					var u DataRuslutTask
					err := JSONDecode(JSONEncode(j.Cells[i].Data), &u)
					if err == nil {
						var aiModelLabel mmmm.AiModelLabel
						aiModelLabel.AiModelID = uint(u.ID)
						*index++
						aiModelLabel.Num = *index
						aiModelLabel.AiSceneID = ai_scene_id
						aiModelLabel.Interval = u.Interval
						aiModelLabel.Create()

						//查找next的id
						return j.camera_find(j.Cells[i].Id)
					} else {
						loglog.Handler.Info("err : %v,data %s", err, JSONEncode(j.Cells[i].Data))
					}
				}
				return ""
			}
		}
		if wantNextId != "" && j.Cells[i].Id == wantNextId {
			if j.Cells[i].CellType == CellType_DetectionNode {
				var u DataDetectionNode
				err := JSONDecode(JSONEncode(j.Cells[i].Data), &u)
				if err == nil {
					// var aiModelLabel mmmm.AiModelLabel
					// aiModelLabel.AiModelID = uint(u.ID)
					// *index++
					// aiModelLabel.Num = *index
					// aiModelLabel.Interval = u.Interval
					// aiModelLabel.Paras = u.Paras
					// aiModelLabel.NoTrack = u.NoTrack
					// aiModelLabel.AiSceneID = ai_scene_id
					// aiModelLabel.Create()

					var aiModelLabel mmmm.AiModelLabel
					aiModelLabel.AiModelID = uint(u.AiModelId) //需要去模型那边去自动查找
					*index++
					aiModelLabel.Num = *index
					aiModelLabel.Interval = u.Interval
					aiModelLabel.Paras = u.Paras
					aiModelLabel.NoTrack = u.NoTrack
					aiModelLabel.TrackType = u.TrackType
					aiModelLabel.ImageType = u.ImageType
					aiModelLabel.AiSceneID = ai_scene_id
					aiModelLabel.Code = u.Code
					aiModelLabel.Create()

					// ai_model_id := u.get_real_id()
					// if ai_model_id != 0 {
					// 	var aiModelLabel mmmm.AiModelLabel
					// 	aiModelLabel.AiModelID = uint(ai_model_id)
					// 	*index++
					// 	aiModelLabel.Num = *index
					// 	aiModelLabel.Interval = u.Interval
					// 	aiModelLabel.Paras = u.Paras
					// 	aiModelLabel.NoTrack = u.NoTrack
					// 	aiModelLabel.AiSceneID = ai_scene_id
					// 	aiModelLabel.Create()
					// } else {
					// 	*index++
					// 	//需要用过滤进行填充
					// 	var aiModelLabel mmmm.AiModelLabel
					// 	aiModelLabel.Num = *index
					// 	aiModelLabel.AiModelID = get_real_filterate(*index)
					// 	aiModelLabel.AiSceneID = ai_scene_id
					// 	aiModelLabel.Paras = ""
					// 	aiModelLabel.Interval = 0
					// 	aiModelLabel.Create()
					// }
				}
				//查找next的id
				return j.camera_find(j.Cells[i].Id)
			} else if j.Cells[i].CellType == CellType_DataTask {
				var u DataDataTask
				err := JSONDecode(JSONEncode(j.Cells[i].Data), &u)
				if err == nil {
					var aiModelLabel mmmm.AiModelLabel
					aiModelLabel.AiModelID = uint(u.ID)
					*index++
					aiModelLabel.Num = *index
					aiModelLabel.AiSceneID = ai_scene_id
					aiModelLabel.Create()
				}
				//查找next的id
				return j.camera_find(j.Cells[i].Id)
			} else if j.Cells[i].CellType == CellType_StreamTask {
				var u DataStreamTask
				err := JSONDecode(JSONEncode(j.Cells[i].Data), &u)
				if err == nil {
					var aiModelLabel mmmm.AiModelLabel
					aiModelLabel.AiModelID = uint(u.ID)
					*index++
					aiModelLabel.Num = *index
					aiModelLabel.AiSceneID = ai_scene_id
					aiModelLabel.Paras = u.Paras
					aiModelLabel.Interval = u.Interval
					aiModelLabel.Create()

					//直播流和录像的确认状态
					auto_creat_stream(ai_scene_id, aiModelLabel.AiModelID, aiModelLabel.ID, &aiModelLabel)
				}
				//查找next的id
				return j.camera_find(j.Cells[i].Id)
			} else if j.Cells[i].CellType == CellType_HttpRequest {
				var u DataHttpReqTask
				err := JSONDecode(JSONEncode(j.Cells[i].Data), &u)
				if err == nil {
					var aiModelLabel mmmm.AiModelLabel
					aiModelLabel.AiModelID = uint(u.ID)
					*index++
					aiModelLabel.Num = *index
					aiModelLabel.AiSceneID = ai_scene_id
					paras, _ := json.Marshal(u)
					aiModelLabel.Paras = string(paras)
					aiModelLabel.Interval = u.Interval
					aiModelLabel.Create()
				}
				//查找next的id
				return j.camera_find(j.Cells[i].Id)
			} else if j.Cells[i].CellType == CellType_decision {
				var u DataSelectReqTask
				err := JSONDecode(JSONEncode(j.Cells[i].Data), &u)
				if err == nil {
					var aiModelLabel mmmm.AiModelLabel
					aiModelLabel.AiModelID = uint(u.ID)
					*index++
					aiModelLabel.Num = *index
					aiModelLabel.AiSceneID = ai_scene_id
					paras, _ := json.Marshal(u.ConditionList)
					aiModelLabel.Paras = string(paras)
					aiModelLabel.Interval = u.Interval
					aiModelLabel.Create()
				}
				//查找next的id
				return j.camera_find(j.Cells[i].Id)
			} else if j.Cells[i].CellType == CellType_FilterateTask {
				var u DataFilterateTask
				err := JSONDecode(JSONEncode(j.Cells[i].Data), &u)
				if err == nil {
					var aiModelLabel mmmm.AiModelLabel
					aiModelLabel.AiModelID = uint(u.ID)
					*index++
					aiModelLabel.Num = *index
					aiModelLabel.AiSceneID = ai_scene_id
					aiModelLabel.Paras = u.Paras
					aiModelLabel.Interval = u.Interval
					aiModelLabel.Create()
				}
				//查找next的id
				return j.camera_find(j.Cells[i].Id)
			} else if j.Cells[i].CellType == CellType_AddTimeTaskTask {
				var u DataAddTimeTask
				err := JSONDecode(JSONEncode(j.Cells[i].Data), &u)
				if err == nil {
					var aiModelLabel mmmm.AiModelLabel
					aiModelLabel.AiModelID = uint(u.ID)
					*index++
					aiModelLabel.Num = *index
					aiModelLabel.AiSceneID = ai_scene_id
					aiModelLabel.Paras = u.Paras
					aiModelLabel.Interval = u.Interval
					// aiModelLabel.ImageType = u.ImageType
					aiModelLabel.Create()
				}
				//查找next的id
				return j.camera_find(j.Cells[i].Id)
			} else if j.Cells[i].CellType == CellType_SaveImageTask {
				var u DataSaveImageTask
				err := JSONDecode(JSONEncode(j.Cells[i].Data), &u)
				if err == nil {
					var aiModelLabel mmmm.AiModelLabel
					aiModelLabel.AiModelID = uint(u.ID)
					*index++
					aiModelLabel.Num = *index
					aiModelLabel.AiSceneID = ai_scene_id
					aiModelLabel.Paras = u.Paras
					aiModelLabel.Interval = u.Interval
					aiModelLabel.ImageType = u.ImageType
					aiModelLabel.SaveDb = u.SaveDb
					aiModelLabel.Create()
				}
				//查找next的id
				return j.camera_find(j.Cells[i].Id)
			} else if j.Cells[i].CellType == CellType_RmqTask2 {
				var u DataRmqTask
				err := JSONDecode(JSONEncode(j.Cells[i].Data), &u)
				if err == nil {
					var aiModelLabel mmmm.AiModelLabel
					aiModelLabel.AiModelID = uint(u.ID)
					*index++
					aiModelLabel.Num = *index
					aiModelLabel.AiSceneID = ai_scene_id
					aiModelLabel.Paras = u.Paras
					aiModelLabel.Create()
				}
				//查找next的id
				return j.camera_find(j.Cells[i].Id)
			} else if j.Cells[i].CellType == CellType_CloudDetectionNode {
				var u DataDetectionNode
				err := JSONDecode(JSONEncode(j.Cells[i].Data), &u)
				if err == nil {
					var aiModelLabel mmmm.AiModelLabel
					aiModelLabel.AiModelID = uint(u.AiModelId) //需要去模型那边去自动查找
					*index++
					aiModelLabel.Num = *index
					aiModelLabel.Interval = u.Interval
					aiModelLabel.Paras = u.Paras
					aiModelLabel.NoTrack = u.NoTrack
					aiModelLabel.TrackType = u.TrackType
					aiModelLabel.ImageType = u.ImageType
					aiModelLabel.AiSceneID = ai_scene_id
					aiModelLabel.Code = u.Code
					aiModelLabel.Create()
				}
				//查找next的id
				return j.camera_find(j.Cells[i].Id)
			} else if j.Cells[i].CellType == CellType_AssociationNode {
				loglog.Handler.Info("正在处理CellType_AssociationNode节点 - ID: %s", j.Cells[i].Id)
				var u DataAssociationNode
				err := JSONDecode(JSONEncode(j.Cells[i].Data), &u)
				if err == nil {
					loglog.Handler.Info("成功解析节点数据 - ID: %d, 名称: %s, 描述: %s",
						u.ID, u.Name, u.Description)

					var aiModelLabel mmmm.AiModelLabel
					aiModelLabel.AiModelID = uint(u.ID)
					*index++
					aiModelLabel.Num = *index
					aiModelLabel.AiSceneID = ai_scene_id

					// 首先处理全局配置参数
					if u.AssociationClearCacheTime > 0 || u.AssociationImgCacheInterval > 0 || u.AssociationImgCacheNum > 0 {
						loglog.Handler.Info("检测到全局配置参数 - 缓存清除时间: %d秒, 图片缓存间隔: %d毫秒, 图片缓存数量: %d",
							u.AssociationClearCacheTime, u.AssociationImgCacheInterval, u.AssociationImgCacheNum)

						// 序列化关联组数据到Paras字段
						if u.AssociationGroups != nil && len(u.AssociationGroups) > 0 {
							loglog.Handler.Info("从AssociationGroups字段获取数据 - 共有 %d 个关联组",
								len(u.AssociationGroups))

							// 确保每个组的时间参数和主键设置正确
							for i, group := range u.AssociationGroups {
								loglog.Handler.Info("处理关联组 #%d - 名称: %s, 报告类型: %s", i+1, group.Name, group.ReportType)

								// 记录时间配置参数
								if group.MainCacheDetectIntervalTime > 0 {
									loglog.Handler.Info("  主键缓存检测间隔时间: %d毫秒", group.MainCacheDetectIntervalTime)
								}
								if group.SubCacheClearIntervalTime > 0 {
									loglog.Handler.Info("  子键缓存清除间隔时间: %d毫秒", group.SubCacheClearIntervalTime)
								}
								if group.MainSubMaxDetectTimeDiff > 0 {
									loglog.Handler.Info("  主子键最大检测时间差: %d毫秒", group.MainSubMaxDetectTimeDiff)
								}
								if group.MainCacheDetectMaxNum > 0 {
									loglog.Handler.Info("  主键缓存检测最大次数: %d", group.MainCacheDetectMaxNum)
								}
							}

							// 创建一个包含关联组和全局配置的完整配置对象
							completeConfig := map[string]interface{}{
								"associationGroups": u.AssociationGroups,
								"globalConfig": map[string]interface{}{
									"associationClearCacheTime":   u.AssociationClearCacheTime,
									"associationImgCacheInterval": u.AssociationImgCacheInterval,
									"associationImgCacheNum":      u.AssociationImgCacheNum,
								},
							}

							// 序列化完整配置
							configData, err := json.Marshal(completeConfig)
							if err == nil {
								aiModelLabel.Paras = string(configData)
								// 同时将缓存清除时间存储在 Interval 字段，方便直接使用
								aiModelLabel.Interval = u.AssociationClearCacheTime

								loglog.Handler.Info("成功序列化关联配置数据到Paras字段 - 长度: %d",
									len(aiModelLabel.Paras))
							} else {
								loglog.Handler.Info("序列化关联配置数据失败: %v", err)

								// 如果完整配置序列化失败，尝试只序列化关联组
								groupsData, err := json.Marshal(u.AssociationGroups)
								if err == nil {
									aiModelLabel.Paras = string(groupsData)
									loglog.Handler.Info("仅序列化关联组数据到Paras字段 - 长度: %d",
										len(aiModelLabel.Paras))
								} else {
									loglog.Handler.Info("序列化关联组数据失败: %v", err)
								}
							}
						} else {
							loglog.Handler.Info("AssociationGroups为空，尝试从Data字段获取数据")

							// 尝试从节点的data字段获取已序列化的关联组数据
							if dataStr, ok := u.Data.(string); ok && dataStr != "" {
								aiModelLabel.Paras = dataStr
								loglog.Handler.Info("成功从Data字段获取数据 - 长度: %d", len(dataStr))
							} else {
								loglog.Handler.Info("Data字段获取失败或为空")
							}
						}
					} else {
						loglog.Handler.Info("AssociationGroups为空，尝试从Data字段获取数据")

						// 尝试从节点的data字段获取已序列化的关联组数据
						if dataStr, ok := u.Data.(string); ok && dataStr != "" {
							aiModelLabel.Paras = dataStr
							loglog.Handler.Info("成功从Data字段获取数据 - 长度: %d", len(dataStr))
						} else {
							loglog.Handler.Info("Data字段获取失败或为空")
						}
					}

					loglog.Handler.Info("创建AiModelLabel - ID: %d, AiModelID: %d, Num: %d, Paras长度: %d, Interval: %d",
						aiModelLabel.ID, aiModelLabel.AiModelID, aiModelLabel.Num, len(aiModelLabel.Paras), aiModelLabel.Interval)

					aiModelLabel.Create()
					//查找next的id
					return j.camera_find(j.Cells[i].Id)
				} else {
					loglog.Handler.Info("解析AssociationNode数据失败: %v, 原始数据: %s", err, JSONEncode(j.Cells[i].Data))
				}
			}
		}
	}
	return ""
}

func camera_add(aiScene *mmmm.AiScene) {
	err := mmmm.DeleteAiModelLabelByAiSceneID(aiScene.ID)
	if err != nil {
		loglog.Handler.Info("camera_add remove : %v", err)
	}
	if aiScene.Source == "" {
		return
	}
	var index int = 0
	var jsondata JSONData
	var nextId string
	err = JSONDecode([]byte(aiScene.Source), &jsondata)
	if err == nil {
		nextId = jsondata.camera_crc(aiScene.ID, &index, CellType_CameraTask, "")
		loglog.Handler.Info("one nextId %s", nextId)
		for nextId != "" {
			nextId = jsondata.camera_crc(aiScene.ID, &index, "", nextId)
			loglog.Handler.Info(" nextId %s", nextId)
		}
	}
	// // loglog.Handler.Info("jsondata %+v", jsondata)
	// new, err := mmmm.GetAiModelLabelByAiSceneID(aiScene.ID)
	// loglog.Handler.Info("jsondata %+v", string(JSONEncode(new)))
}

func http_add(aiScene *mmmm.AiScene) {
	err := mmmm.DeleteAiModelLabelByAiSceneID(aiScene.ID)
	if err != nil {
		loglog.Handler.Info("http_add remove : %v", err)
	}
	if aiScene.Source == "" {
		return
	}
	var index int = 0
	var jsondata JSONData
	var nextId string
	err = JSONDecode([]byte(aiScene.Source), &jsondata)
	if err == nil {
		nextId = jsondata.camera_crc(aiScene.ID, &index, CellType_ApiServer, "")
		loglog.Handler.Info("one nextId %s", nextId)
		for nextId != "" {
			nextId = jsondata.camera_crc(aiScene.ID, &index, "", nextId)
			loglog.Handler.Info(" nextId %s", nextId)
		}
	}
	// // loglog.Handler.Info("jsondata %+v", jsondata)
	// new, err := mmmm.GetAiModelLabelByAiSceneID(aiScene.ID)
	// loglog.Handler.Info("jsondata %+v", string(JSONEncode(new)))
}

func snap_add(aiScene *mmmm.AiScene) {
	err := mmmm.DeleteAiModelLabelByAiSceneID(aiScene.ID)
	if err != nil {
		loglog.Handler.Info("camera_add remove : %v", err)
	}
	if aiScene.Source == "" {
		return
	}
	var index int = 0
	var jsondata JSONData
	var nextId string
	err = JSONDecode([]byte(aiScene.Source), &jsondata)
	if err == nil {
		// nextId = jsondata.camera_crc(aiScene.ID, &index, CellType_CameraTask, "")
		nextId = jsondata.camera_crc(aiScene.ID, &index, CellType_CameraTask, "")
		loglog.Handler.Info("one nextId %s", nextId)
		for nextId != "" {
			nextId = jsondata.camera_crc(aiScene.ID, &index, "", nextId)
			loglog.Handler.Info(" nextId %s", nextId)
		}
	}
	// // loglog.Handler.Info("jsondata %+v", jsondata)
	// new, err := mmmm.GetAiModelLabelByAiSceneID(aiScene.ID)
	// loglog.Handler.Info("jsondata %+v", string(JSONEncode(new)))
}

func xianwangji_add(aiScene *mmmm.AiScene) {
	err := mmmm.DeleteAiModelLabelByAiSceneID(aiScene.ID)
	if err != nil {
		loglog.Handler.Info("xianwangji_add remove : %v", err)
	}
	if aiScene.Source == "" {
		return
	}
	var index int = 0
	var jsondata JSONData
	var nextId string
	err = JSONDecode([]byte(aiScene.Source), &jsondata)
	if err == nil {
		nextId = jsondata.camera_crc(aiScene.ID, &index, CellType_RmqTask, "")
		loglog.Handler.Info("one nextId %s", nextId)
		for nextId != "" {
			nextId = jsondata.camera_crc(aiScene.ID, &index, "", nextId)
			loglog.Handler.Info(" nextId %s", nextId)
		}
	}
	// loglog.Handler.Info("jsondata %+v", jsondata)
	// new, err := mmmm.GetAiModelLabelByAiSceneID(aiScene.ID)
	// loglog.Handler.Info("jsondata %+v", string(JSONEncode(new)))
}

func result_add(aiScene *mmmm.AiScene) {
	err := mmmm.DeleteAiModelLabelByAiSceneID(aiScene.ID)
	if err != nil {
		loglog.Handler.Info("camera_add remove : %v", err)
	}
	if aiScene.Source == "" {
		return
	}
	var index int = 0
	var jsondata JSONData
	var nextId string
	err = JSONDecode([]byte(aiScene.Source), &jsondata)
	if err == nil {
		nextId = jsondata.camera_crc(aiScene.ID, &index, CellType_ResultTask, "")
		loglog.Handler.Info("one nextId %s", nextId)
		for nextId != "" {
			nextId = jsondata.camera_crc(aiScene.ID, &index, "", nextId)
			loglog.Handler.Info(" nextId %s", nextId)
		}
	}
	// // loglog.Handler.Info("jsondata %+v", jsondata)
	// new, err := mmmm.GetAiModelLabelByAiSceneID(aiScene.ID)
	// loglog.Handler.Info("jsondata %+v", string(JSONEncode(new)))
}

func AutoCreat(aiScene *mmmm.AiScene) {
	if aiScene.SceneType == mmmm.SCENETYPE_CAMERA || aiScene.SceneType == mmmm.SCENETYPE_CAMERA_WURENJI {
		camera_add(aiScene)
	} else if aiScene.SceneType == mmmm.SCENETYPE_HTTP {
		http_add(aiScene)
	} else if aiScene.SceneType == mmmm.SCENETYPE_SNAP {
		snap_add(aiScene)
	} else if aiScene.SceneType == mmmm.SCENETYPE_POINTTABLE {
		di_add(aiScene)
	} else if aiScene.SceneType == mmmm.SCENETYPE_GUIDAOXIANWANG || aiScene.SceneType == mmmm.SCENETYPE_GUIDAOXIANWANG_YOUHUIPIAO || aiScene.SceneType == mmmm.SCENETYPE_GUIDAOXIANWANG_ZH {
		xianwangji_add(aiScene)
	} else if aiScene.SceneType == mmmm.SCENETYPE_RESULT {
		result_add(aiScene)
	}
	// loglog.Handler.Info("aiScene %v", aiScene)
}
