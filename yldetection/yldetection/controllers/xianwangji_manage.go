package controllers

import (
	"fmt"
	"os"
	"strings"
	"yldetection/models"
	"yldetection/models/flow"
	"yldetection/models/mmmm"
	"yldetection/user/protocol"
	"yldetection/work/manage"
	"yldetection/work/task"

	"gitee.com/wulalade/hwpack/utils"
	"github.com/astaxie/beego"
)

type Queue struct {
	CameraID           string `json:"cameraId"`
	VirtualHost        string `json:"virtualHost"`
	Exchange           string `json:"exchange"`
	Queue              string `json:"queue"`
	RoutingKey         string `json:"routingKey"`
	CallbackQueue      string `json:"callbackQueue"`
	CallbackRoutingKey string `json:"callbackRoutingKey"`
	QueueType          string `json:"type"`
}

type Xiwangji struct {
	Address  string  `json:"address"`  //127.0.0.1:5672
	Username string  `json:"username"` //用户名 xmrbi
	Password string  `json:"password"` //密码 xmrbi.rmq@123
	Queues   []Queue `json:"queues"`
}

type XianwangjiCon struct {
	beego.Controller
}

func (c *XianwangjiCon) PostXiwangjiCon() {
	code := models.SUCCSE
	var msg interface{}

	var u Xiwangji
	err := protocol.DecodeCmd(c.Ctx.Input.RequestBody, &u)
	if err == nil {
		//amqp://%s:%s@172.16.186.101:5672/ai-server
		url := "amqp://%s:%s@" + u.Address + "/"
		for i := 0; i < len(u.Queues); i++ {
			rmqUrl := url + u.Queues[i].VirtualHost
			reloadflag := false
			input_code := u.Queues[i].CameraID + "_input"
			input_id := uint(0)
			aimodel, err := mmmm.GetAiModelByCode(input_code)
			if err == nil {
				if aimodel.AiRmqType.RmqUser != u.Username ||
					aimodel.AiRmqType.RmqPass != u.Password ||
					aimodel.AiRmqType.RmqUrl != rmqUrl ||
					aimodel.AiRmqType.RmqQueue != u.Queues[i].Queue {
					aimodel.UpdateAiModels(map[string]interface{}{
						"ai_rmq_type_rmq_user":  u.Username,
						"ai_rmq_type_rmq_pass":  u.Password,
						"ai_rmq_type_rmq_url":   rmqUrl,
						"ai_rmq_type_rmq_queue": u.Queues[i].Queue,
					})
					reloadflag = true
				}
				input_id = aimodel.ID
			} else {
				new_aimodel := mmmm.AiModel{
					Name:     input_code,
					Code:     input_code,
					BaseType: mmmm.BASETYPE_AMQP,
					AiRmqType: mmmm.AiRmqType{
						RmqUser:  u.Username,
						RmqPass:  u.Password,
						RmqUrl:   rmqUrl,
						RmqQueue: u.Queues[i].Queue,
					},
				}
				new_aimodel.Create()
				reloadflag = true
				input_id = new_aimodel.ID
			}
			output_code := u.Queues[i].CameraID + "_output"
			output_id := uint(0)
			aimodel_2, err := mmmm.GetAiModelByCode(output_code)
			if err == nil {
				if aimodel_2.AiRmqType.RmqUser != u.Username ||
					aimodel_2.AiRmqType.RmqPass != u.Password ||
					aimodel_2.AiRmqType.RmqUrl != rmqUrl ||
					aimodel_2.AiRmqType.RmqQueue != u.Queues[i].CallbackQueue {
					aimodel_2.UpdateAiModels(map[string]interface{}{
						"ai_rmq_type_rmq_user":  u.Username,
						"ai_rmq_type_rmq_pass":  u.Password,
						"ai_rmq_type_rmq_url":   rmqUrl,
						"ai_rmq_type_rmq_queue": u.Queues[i].CallbackQueue,
					})
					reloadflag = true
				}
				output_id = aimodel_2.ID
			} else {
				new_aimodel := mmmm.AiModel{
					Name:     output_code,
					Code:     output_code,
					BaseType: mmmm.BASETYPE_AMQP,
					AiRmqType: mmmm.AiRmqType{
						RmqUser:  u.Username,
						RmqPass:  u.Password,
						RmqUrl:   rmqUrl,
						RmqQueue: u.Queues[i].CallbackQueue,
					},
				}
				new_aimodel.Create()
				reloadflag = true
				output_id = new_aimodel.ID
			}
			cameraID := u.Queues[i].CameraID
			if reloadflag {
				//这里要去重新加载新的数据
				//查询是否有这个场景
				aiScene, err := mmmm.GetAiSceneByCode(cameraID, false)
				if err == nil {
					if !aiScene.IsUse {
						aiScene.UpdateAiScenes(map[string]interface{}{
							"is_use": true,
						})
						aiScene.IsUse = true
					}
					if aiScene.IsUse {
						//需要重启当前的摄像头检测
						go manage.SendIndexStop(cameraID, true)
					}
				} else {
					//新添加
					new_aiScene := mmmm.AiScene{
						Name:      cameraID,
						Code:      cameraID,
						IsUse:     true,
						SceneType: mmmm.SCENETYPE_GUIDAOXIANWANG,
						Source:    "",
					}
					src_file := utils.GetWorkPath() + "/etc/bank/mubiao/xianwangji.json"
					//这里对json进行修改
					if _, err := os.Stat(src_file); !os.IsNotExist(err) {
						source, err := os.ReadFile(utils.GetWorkPath() + "/etc/bank/mubiao/xianwangji.json")
						if err == nil {
							source1 := strings.Replace(string(source), `"ID":47,"code":"que1","name":"队列1","ai_rmq_type_rmq_url":"amqp://%s:%s@172.16.186.101:5672/ai-server","ai_rmq_type_rmq_user":"xmrbi","ai_rmq_type_rmq_pass":"xmrbi.rmq@123","ai_rmq_type_rmq_queue":"ai-app-file.5c40bb70e8a8493c8dc00ff9dbce1b2d",`,
								fmt.Sprintf(`"ID":%d,"code":"%s","name":"%s","ai_rmq_type_rmq_url":"%s","ai_rmq_type_rmq_user":"%s","ai_rmq_type_rmq_pass":"%s","ai_rmq_type_rmq_queue":"%s",`,
									input_id, input_code, input_code,
									rmqUrl,
									u.Username, u.Password,
									u.Queues[i].Queue,
								),
								1)
							source2 := strings.Replace(source1, `"ID":48,"code":"que2","name":"队列2","ai_rmq_type_rmq_url":"amqp://%s:%s@172.16.186.101:5672/ai-server","ai_rmq_type_rmq_user":"xmrbi","ai_rmq_type_rmq_pass":"xmrbi.rmq@123","ai_rmq_type_rmq_queue":"ai-app-file-callback.5c40bb70e8a8493c8dc00ff9dbce1b2d",`,
								fmt.Sprintf(`"ID":%d,"code":"%s","name":"%s","ai_rmq_type_rmq_url":"%s","ai_rmq_type_rmq_user":"%s","ai_rmq_type_rmq_pass":"%s","ai_rmq_type_rmq_queue":"%s",`,
									output_id, output_code, output_code,
									rmqUrl,
									u.Username, u.Password,
									u.Queues[i].CallbackQueue,
								),
								1)
							//如果需要在替换其他的数据
							new_aiScene.Source = source2
						}
					}
					err = new_aiScene.Create()
					if err == nil {
						flow.AutoCreat(&new_aiScene)
						task.Run_Task(new_aiScene.ID, mmmm.SCENETYPE_GUIDAOXIANWANG)
					}
				}
			} else {
				_, err := mmmm.GetAiSceneByCode(cameraID, false)
				if err != nil {
					//新添加
					new_aiScene := mmmm.AiScene{
						Name:      cameraID,
						Code:      cameraID,
						IsUse:     true,
						SceneType: mmmm.SCENETYPE_GUIDAOXIANWANG,
						Source:    "",
					}
					src_file := utils.GetWorkPath() + "/etc/bank/mubiao/xianwangji.json"
					//这里对json进行修改
					if _, err := os.Stat(src_file); !os.IsNotExist(err) {
						source, err := os.ReadFile(utils.GetWorkPath() + "/etc/bank/mubiao/xianwangji.json")
						if err == nil {
							source1 := strings.Replace(string(source), `"ID":47,"code":"que1","name":"队列1","ai_rmq_type_rmq_url":"amqp://%s:%s@172.16.186.101:5672/ai-server","ai_rmq_type_rmq_user":"xmrbi","ai_rmq_type_rmq_pass":"xmrbi.rmq@123","ai_rmq_type_rmq_queue":"ai-app-file.5c40bb70e8a8493c8dc00ff9dbce1b2d",`,
								fmt.Sprintf(`"ID":%d,"code":"%s","name":"%s","ai_rmq_type_rmq_url":"%s","ai_rmq_type_rmq_user":"%s","ai_rmq_type_rmq_pass":"%s","ai_rmq_type_rmq_queue":"%s",`,
									input_id, input_code, input_code,
									rmqUrl,
									u.Username, u.Password,
									u.Queues[i].Queue,
								),
								1)
							source2 := strings.Replace(source1, `"ID":48,"code":"que2","name":"队列2","ai_rmq_type_rmq_url":"amqp://%s:%s@172.16.186.101:5672/ai-server","ai_rmq_type_rmq_user":"xmrbi","ai_rmq_type_rmq_pass":"xmrbi.rmq@123","ai_rmq_type_rmq_queue":"ai-app-file-callback.5c40bb70e8a8493c8dc00ff9dbce1b2d",`,
								fmt.Sprintf(`"ID":%d,"code":"%s","name":"%s","ai_rmq_type_rmq_url":"%s","ai_rmq_type_rmq_user":"%s","ai_rmq_type_rmq_pass":"%s","ai_rmq_type_rmq_queue":"%s",`,
									output_id, output_code, output_code,
									rmqUrl,
									u.Username, u.Password,
									u.Queues[i].CallbackQueue,
								),
								1)
							//如果需要在替换其他的数据
							new_aiScene.Source = source2
						}
					}
					err = new_aiScene.Create()
					if err == nil {
						flow.AutoCreat(&new_aiScene)
						task.Run_Task(new_aiScene.ID, mmmm.SCENETYPE_GUIDAOXIANWANG)
					}
				}
			}
		}
		//删除本次没有的摄像头
		//先查找现有几个任务,然后遍历下发的数据把不存在的删掉
		aiScenes, counts := mmmm.ListAiScenes("", "", string(mmmm.SCENETYPE_GUIDAOXIANWANG), 1, 2048, "", "", "")
		for j := 0; j < int(counts); j++ {
			if len(u.Queues) == 0 {
				//没找到合适的数据,关闭开关
				aiScenes[j].UpdateAiScenes(map[string]interface{}{
					"is_use": false,
				})

				mmmm.DeleteAiModelLabelByAiSceneID(aiScenes[j].ID)
				aiScenes[j].Delete()
				go manage.SendIndexStop(aiScenes[j].Code, false)
			}
			for i := 0; i < len(u.Queues); i++ {
				if aiScenes[j].Code == u.Queues[i].CameraID {
					break
				}
				if i+1 == len(u.Queues) {
					//没找到合适的数据,关闭开关
					aiScenes[j].UpdateAiScenes(map[string]interface{}{
						"is_use": false,
					})
					mmmm.DeleteAiModelLabelByAiSceneID(aiScenes[j].ID)
					aiScenes[j].Delete()
					go manage.SendIndexStop(aiScenes[j].Code, false)
				}
			}
		}
	} else {
		msg = err.Error()
	}

	c.Data["json"] = map[string]interface{}{
		"msg":  msg,
		"code": code,
	}
	c.ServeJSON()
}

type XianwangjiYhpCon struct {
	beego.Controller
}

func (c *XianwangjiYhpCon) PostXiwangjiYhpCon() {
	code := models.SUCCSE
	var msg interface{}

	var u Xiwangji
	err := protocol.DecodeCmd(c.Ctx.Input.RequestBody, &u)
	if err == nil {
		//amqp://%s:%s@172.16.186.101:5672/ai-server
		url := "amqp://%s:%s@" + u.Address + "/"
		for i := 0; i < len(u.Queues); i++ {
			rmqUrl := url + u.Queues[i].VirtualHost
			reloadflag := false
			input_code := u.Queues[i].CameraID + "_input"
			input_id := uint(0)
			aimodel, err := mmmm.GetAiModelByCode(input_code)
			if err == nil {
				if aimodel.AiRmqType.RmqUser != u.Username ||
					aimodel.AiRmqType.RmqPass != u.Password ||
					aimodel.AiRmqType.RmqUrl != rmqUrl ||
					aimodel.AiRmqType.RmqQueue != u.Queues[i].Queue {
					aimodel.UpdateAiModels(map[string]interface{}{
						"ai_rmq_type_rmq_user":  u.Username,
						"ai_rmq_type_rmq_pass":  u.Password,
						"ai_rmq_type_rmq_url":   rmqUrl,
						"ai_rmq_type_rmq_queue": u.Queues[i].Queue,
					})
					reloadflag = true
				}
				input_id = aimodel.ID
			} else {
				new_aimodel := mmmm.AiModel{
					Name:     input_code,
					Code:     input_code,
					BaseType: mmmm.BASETYPE_AMQP,
					AiRmqType: mmmm.AiRmqType{
						RmqUser:  u.Username,
						RmqPass:  u.Password,
						RmqUrl:   rmqUrl,
						RmqQueue: u.Queues[i].Queue,
					},
				}
				new_aimodel.Create()
				reloadflag = true
				input_id = new_aimodel.ID
			}
			output_code := u.Queues[i].CameraID + "_output"
			output_id := uint(0)
			aimodel_2, err := mmmm.GetAiModelByCode(output_code)
			if err == nil {
				if aimodel_2.AiRmqType.RmqUser != u.Username ||
					aimodel_2.AiRmqType.RmqPass != u.Password ||
					aimodel_2.AiRmqType.RmqUrl != rmqUrl ||
					aimodel_2.AiRmqType.RmqQueue != u.Queues[i].CallbackQueue {
					aimodel_2.UpdateAiModels(map[string]interface{}{
						"ai_rmq_type_rmq_user":  u.Username,
						"ai_rmq_type_rmq_pass":  u.Password,
						"ai_rmq_type_rmq_url":   rmqUrl,
						"ai_rmq_type_rmq_queue": u.Queues[i].CallbackQueue,
					})
					reloadflag = true
				}
				output_id = aimodel_2.ID
			} else {
				new_aimodel := mmmm.AiModel{
					Name:     output_code,
					Code:     output_code,
					BaseType: mmmm.BASETYPE_AMQP,
					AiRmqType: mmmm.AiRmqType{
						RmqUser:  u.Username,
						RmqPass:  u.Password,
						RmqUrl:   rmqUrl,
						RmqQueue: u.Queues[i].CallbackQueue,
					},
				}
				new_aimodel.Create()
				reloadflag = true
				output_id = new_aimodel.ID
			}
			cameraID := u.Queues[i].CameraID + "yhp"
			if reloadflag {
				//这里要去重新加载新的数据
				//查询是否有这个场景
				aiScene, err := mmmm.GetAiSceneByCode(cameraID, false)
				if err == nil {
					if !aiScene.IsUse {
						aiScene.UpdateAiScenes(map[string]interface{}{
							"is_use": true,
						})
						aiScene.IsUse = true
					}
					if aiScene.IsUse {
						//需要重启当前的摄像头检测
						go manage.SendIndexStop(cameraID, true)
					}
				} else {
					//新添加
					new_aiScene := mmmm.AiScene{
						Name:      cameraID,
						Code:      cameraID,
						IsUse:     true,
						SceneType: mmmm.SCENETYPE_GUIDAOXIANWANG_YOUHUIPIAO,
						Source:    "",
					}
					src_file := utils.GetWorkPath() + "/etc/bank/mubiao/xianwangji_yhp.json"
					//这里对json进行修改
					if _, err := os.Stat(src_file); !os.IsNotExist(err) {
						source, err := os.ReadFile(utils.GetWorkPath() + "/etc/bank/mubiao/xianwangji_yhp.json")
						if err == nil {
							source1 := strings.Replace(string(source), `"ID":47,"code":"que1","name":"队列1","ai_rmq_type_rmq_url":"amqp://%s:%s@172.16.186.101:5672/ai-server","ai_rmq_type_rmq_user":"xmrbi","ai_rmq_type_rmq_pass":"xmrbi.rmq@123","ai_rmq_type_rmq_queue":"ai-app-file.5c40bb70e8a8493c8dc00ff9dbce1b2d",`,
								fmt.Sprintf(`"ID":%d,"code":"%s","name":"%s","ai_rmq_type_rmq_url":"%s","ai_rmq_type_rmq_user":"%s","ai_rmq_type_rmq_pass":"%s","ai_rmq_type_rmq_queue":"%s",`,
									input_id, input_code, input_code,
									rmqUrl,
									u.Username, u.Password,
									u.Queues[i].Queue,
								),
								1)
							source2 := strings.Replace(source1, `"ID":48,"code":"que2","name":"队列2","ai_rmq_type_rmq_url":"amqp://%s:%s@172.16.186.101:5672/ai-server","ai_rmq_type_rmq_user":"xmrbi","ai_rmq_type_rmq_pass":"xmrbi.rmq@123","ai_rmq_type_rmq_queue":"ai-app-file-callback.5c40bb70e8a8493c8dc00ff9dbce1b2d",`,
								fmt.Sprintf(`"ID":%d,"code":"%s","name":"%s","ai_rmq_type_rmq_url":"%s","ai_rmq_type_rmq_user":"%s","ai_rmq_type_rmq_pass":"%s","ai_rmq_type_rmq_queue":"%s",`,
									output_id, output_code, output_code,
									rmqUrl,
									u.Username, u.Password,
									u.Queues[i].CallbackQueue,
								),
								1)
							//如果需要在替换其他的数据
							new_aiScene.Source = source2
						}
					}
					err = new_aiScene.Create()
					if err == nil {
						flow.AutoCreat(&new_aiScene)
						task.Run_Task(new_aiScene.ID, mmmm.SCENETYPE_GUIDAOXIANWANG_YOUHUIPIAO)
					}
				}
			} else {
				_, err := mmmm.GetAiSceneByCode(cameraID, false)
				if err != nil {
					//新添加
					new_aiScene := mmmm.AiScene{
						Name:      cameraID,
						Code:      cameraID,
						IsUse:     true,
						SceneType: mmmm.SCENETYPE_GUIDAOXIANWANG_YOUHUIPIAO,
						Source:    "",
					}
					src_file := utils.GetWorkPath() + "/etc/bank/mubiao/xianwangji_yhp.json"
					//这里对json进行修改
					if _, err := os.Stat(src_file); !os.IsNotExist(err) {
						source, err := os.ReadFile(utils.GetWorkPath() + "/etc/bank/mubiao/xianwangji_yhp.json")
						// source, err := os.ReadFile(utils.GetWorkPath() + "/etc/bank/mubiao/xianwangji_zh.json")
						if err == nil {
							source1 := strings.Replace(string(source), `"ID":47,"code":"que1","name":"队列1","ai_rmq_type_rmq_url":"amqp://%s:%s@172.16.186.101:5672/ai-server","ai_rmq_type_rmq_user":"xmrbi","ai_rmq_type_rmq_pass":"xmrbi.rmq@123","ai_rmq_type_rmq_queue":"ai-app-file.5c40bb70e8a8493c8dc00ff9dbce1b2d",`,
								fmt.Sprintf(`"ID":%d,"code":"%s","name":"%s","ai_rmq_type_rmq_url":"%s","ai_rmq_type_rmq_user":"%s","ai_rmq_type_rmq_pass":"%s","ai_rmq_type_rmq_queue":"%s",`,
									input_id, input_code, input_code,
									rmqUrl,
									u.Username, u.Password,
									u.Queues[i].Queue,
								),
								1)
							source2 := strings.Replace(source1, `"ID":48,"code":"que2","name":"队列2","ai_rmq_type_rmq_url":"amqp://%s:%s@172.16.186.101:5672/ai-server","ai_rmq_type_rmq_user":"xmrbi","ai_rmq_type_rmq_pass":"xmrbi.rmq@123","ai_rmq_type_rmq_queue":"ai-app-file-callback.5c40bb70e8a8493c8dc00ff9dbce1b2d",`,
								fmt.Sprintf(`"ID":%d,"code":"%s","name":"%s","ai_rmq_type_rmq_url":"%s","ai_rmq_type_rmq_user":"%s","ai_rmq_type_rmq_pass":"%s","ai_rmq_type_rmq_queue":"%s",`,
									output_id, output_code, output_code,
									rmqUrl,
									u.Username, u.Password,
									u.Queues[i].CallbackQueue,
								),
								1)
							//如果需要在替换其他的数据
							new_aiScene.Source = source2
						}
					}
					err = new_aiScene.Create()
					if err == nil {
						flow.AutoCreat(&new_aiScene)
						task.Run_Task(new_aiScene.ID, mmmm.SCENETYPE_GUIDAOXIANWANG_YOUHUIPIAO)
					}
				}
			}
		}
		//删除本次没有的摄像头
		//先查找现有几个任务,然后遍历下发的数据把不存在的删掉
		aiScenes, counts := mmmm.ListAiScenes("", "", string(mmmm.SCENETYPE_GUIDAOXIANWANG_YOUHUIPIAO), 1, 2048, "", "", "")
		for j := 0; j < int(counts); j++ {
			if len(u.Queues) == 0 {
				//没找到合适的数据,关闭开关
				aiScenes[j].UpdateAiScenes(map[string]interface{}{
					"is_use": false,
				})

				mmmm.DeleteAiModelLabelByAiSceneID(aiScenes[j].ID)
				aiScenes[j].Delete()
				go manage.SendIndexStop(aiScenes[j].Code, false)
			}
			for i := 0; i < len(u.Queues); i++ {
				if aiScenes[j].Code == u.Queues[i].CameraID+"yhp" {
					break
				}
				if i+1 == len(u.Queues) {
					//没找到合适的数据,关闭开关
					aiScenes[j].UpdateAiScenes(map[string]interface{}{
						"is_use": false,
					})
					mmmm.DeleteAiModelLabelByAiSceneID(aiScenes[j].ID)
					aiScenes[j].Delete()
					go manage.SendIndexStop(aiScenes[j].Code, false)
				}
			}
		}
	} else {
		msg = err.Error()
	}

	c.Data["json"] = map[string]interface{}{
		"msg":  msg,
		"code": code,
	}
	c.ServeJSON()
}

type XianwangjiZhCon struct {
	beego.Controller
}

func (c *XianwangjiZhCon) PostXiwangjiZhCon() {
	code := models.SUCCSE
	var msg interface{}

	var u Xiwangji
	err := protocol.DecodeCmd(c.Ctx.Input.RequestBody, &u)
	if err == nil {
		//amqp://%s:%s@172.16.186.101:5672/ai-server
		url := "amqp://%s:%s@" + u.Address + "/"
		for i := 0; i < len(u.Queues); i++ {
			rmqUrl := url + u.Queues[i].VirtualHost
			reloadflag := false
			input_code := u.Queues[i].CameraID + "_input"
			input_id := uint(0)
			aimodel, err := mmmm.GetAiModelByCode(input_code)
			if err == nil {
				if aimodel.AiRmqType.RmqUser != u.Username ||
					aimodel.AiRmqType.RmqPass != u.Password ||
					aimodel.AiRmqType.RmqUrl != rmqUrl ||
					aimodel.AiRmqType.RmqQueue != u.Queues[i].Queue {
					aimodel.UpdateAiModels(map[string]interface{}{
						"ai_rmq_type_rmq_user":  u.Username,
						"ai_rmq_type_rmq_pass":  u.Password,
						"ai_rmq_type_rmq_url":   rmqUrl,
						"ai_rmq_type_rmq_queue": u.Queues[i].Queue,
					})
					reloadflag = true
				}
				input_id = aimodel.ID
			} else {
				new_aimodel := mmmm.AiModel{
					Name:     input_code,
					Code:     input_code,
					BaseType: mmmm.BASETYPE_AMQP,
					AiRmqType: mmmm.AiRmqType{
						RmqUser:  u.Username,
						RmqPass:  u.Password,
						RmqUrl:   rmqUrl,
						RmqQueue: u.Queues[i].Queue,
					},
				}
				new_aimodel.Create()
				reloadflag = true
				input_id = new_aimodel.ID
			}
			output_code := u.Queues[i].CameraID + "_output"
			output_id := uint(0)
			aimodel_2, err := mmmm.GetAiModelByCode(output_code)
			if err == nil {
				if aimodel_2.AiRmqType.RmqUser != u.Username ||
					aimodel_2.AiRmqType.RmqPass != u.Password ||
					aimodel_2.AiRmqType.RmqUrl != rmqUrl ||
					aimodel_2.AiRmqType.RmqQueue != u.Queues[i].CallbackQueue {
					aimodel_2.UpdateAiModels(map[string]interface{}{
						"ai_rmq_type_rmq_user":  u.Username,
						"ai_rmq_type_rmq_pass":  u.Password,
						"ai_rmq_type_rmq_url":   rmqUrl,
						"ai_rmq_type_rmq_queue": u.Queues[i].CallbackQueue,
					})
					reloadflag = true
				}
				output_id = aimodel_2.ID
			} else {
				new_aimodel := mmmm.AiModel{
					Name:     output_code,
					Code:     output_code,
					BaseType: mmmm.BASETYPE_AMQP,
					AiRmqType: mmmm.AiRmqType{
						RmqUser:  u.Username,
						RmqPass:  u.Password,
						RmqUrl:   rmqUrl,
						RmqQueue: u.Queues[i].CallbackQueue,
					},
				}
				new_aimodel.Create()
				reloadflag = true
				output_id = new_aimodel.ID
			}
			cameraID := u.Queues[i].CameraID + "zh"
			if reloadflag {
				//这里要去重新加载新的数据
				//查询是否有这个场景
				aiScene, err := mmmm.GetAiSceneByCode(cameraID, false)
				if err == nil {
					if !aiScene.IsUse {
						aiScene.UpdateAiScenes(map[string]interface{}{
							"is_use": true,
						})
						aiScene.IsUse = true
					}
					if aiScene.IsUse {
						//需要重启当前的摄像头检测
						go manage.SendIndexStop(cameraID, true)
					}
				} else {
					//新添加
					new_aiScene := mmmm.AiScene{
						Name:      cameraID,
						Code:      cameraID,
						IsUse:     true,
						SceneType: mmmm.SCENETYPE_GUIDAOXIANWANG_ZH,
						Source:    "",
					}
					src_file := utils.GetWorkPath() + "/etc/bank/mubiao/xianwangji_zh.json"
					//这里对json进行修改
					if _, err := os.Stat(src_file); !os.IsNotExist(err) {
						source, err := os.ReadFile(utils.GetWorkPath() + "/etc/bank/mubiao/xianwangji_zh.json")
						if err == nil {
							//source1 := strings.Replace(string(source), `"ID":47,"code":"que1","name":"队列1","ai_rmq_type_rmq_url":"amqp://%s:%s@172.16.186.101:5672/ai-server","ai_rmq_type_rmq_user":"xmrbi","ai_rmq_type_rmq_pass":"xmrbi.rmq@123","ai_rmq_type_rmq_queue":"ai-app-file.5c40bb70e8a8493c8dc00ff9dbce1b2d",`,
							source1 := strings.Replace(string(source), `"ID":344,"code":"28762202651492698_input","name":"28762202651492698_input","ai_rmq_type_rmq_url":"amqp://%s:%s@172.16.186.14:3765/ai-server","ai_rmq_type_rmq_user":"metro","ai_rmq_type_rmq_pass":"11Yvv?FXkb3+","ai_rmq_type_rmq_queue":"ai-app-file.28762202651492698",`,
								fmt.Sprintf(`"ID":%d,"code":"%s","name":"%s","ai_rmq_type_rmq_url":"%s","ai_rmq_type_rmq_user":"%s","ai_rmq_type_rmq_pass":"%s","ai_rmq_type_rmq_queue":"%s",`,
									input_id, input_code, input_code,
									rmqUrl,
									u.Username, u.Password,
									u.Queues[i].Queue,
								),
								1)
							// source2 := strings.Replace(source1, `"ID":48,"code":"que2","name":"队列2","ai_rmq_type_rmq_url":"amqp://%s:%s@172.16.186.101:5672/ai-server","ai_rmq_type_rmq_user":"xmrbi","ai_rmq_type_rmq_pass":"xmrbi.rmq@123","ai_rmq_type_rmq_queue":"ai-app-file-callback.5c40bb70e8a8493c8dc00ff9dbce1b2d",`,
							source2 := strings.Replace(source1, `"ID":346,"code":"28762202651492698_output","name":"28762202651492698_output","ai_rmq_type_rmq_url":"amqp://%s:%s@172.16.186.14:3765/ai-server","ai_rmq_type_rmq_user":"metro","ai_rmq_type_rmq_pass":"11Yvv?FXkb3+","ai_rmq_type_rmq_queue":"ai-app-file-callback.28762202651492698",`,
								fmt.Sprintf(`"ID":%d,"code":"%s","name":"%s","ai_rmq_type_rmq_url":"%s","ai_rmq_type_rmq_user":"%s","ai_rmq_type_rmq_pass":"%s","ai_rmq_type_rmq_queue":"%s",`,
									output_id, output_code, output_code,
									rmqUrl,
									u.Username, u.Password,
									u.Queues[i].CallbackQueue,
								),
								1)
							//如果需要在替换其他的数据
							new_aiScene.Source = source2
						}
					}
					err = new_aiScene.Create()
					if err == nil {
						flow.AutoCreat(&new_aiScene)
						task.Run_Task(new_aiScene.ID, mmmm.SCENETYPE_GUIDAOXIANWANG_ZH)
					}
				}
			} else {
				_, err := mmmm.GetAiSceneByCode(cameraID, false)
				if err != nil {
					//新添加
					new_aiScene := mmmm.AiScene{
						Name:      cameraID,
						Code:      cameraID,
						IsUse:     true,
						SceneType: mmmm.SCENETYPE_GUIDAOXIANWANG_ZH,
						Source:    "",
					}
					src_file := utils.GetWorkPath() + "/etc/bank/mubiao/xianwangji_zh.json"
					//这里对json进行修改
					if _, err := os.Stat(src_file); !os.IsNotExist(err) {
						source, err := os.ReadFile(utils.GetWorkPath() + "/etc/bank/mubiao/xianwangji_zh.json")
						if err == nil {
							//source1 := strings.Replace(string(source), `"ID":47,"code":"que1","name":"队列1","ai_rmq_type_rmq_url":"amqp://%s:%s@172.16.186.101:5672/ai-server","ai_rmq_type_rmq_user":"xmrbi","ai_rmq_type_rmq_pass":"xmrbi.rmq@123","ai_rmq_type_rmq_queue":"ai-app-file.5c40bb70e8a8493c8dc00ff9dbce1b2d",`,
							source1 := strings.Replace(string(source), `"ID":344,"code":"28762202651492698_input","name":"28762202651492698_input","ai_rmq_type_rmq_url":"amqp://%s:%s@172.16.186.14:3765/ai-server","ai_rmq_type_rmq_user":"metro","ai_rmq_type_rmq_pass":"11Yvv?FXkb3+","ai_rmq_type_rmq_queue":"ai-app-file.28762202651492698",`,
								fmt.Sprintf(`"ID":%d,"code":"%s","name":"%s","ai_rmq_type_rmq_url":"%s","ai_rmq_type_rmq_user":"%s","ai_rmq_type_rmq_pass":"%s","ai_rmq_type_rmq_queue":"%s",`,
									input_id, input_code, input_code,
									rmqUrl,
									u.Username, u.Password,
									u.Queues[i].Queue,
								),
								1)
							// source2 := strings.Replace(source1, `"ID":48,"code":"que2","name":"队列2","ai_rmq_type_rmq_url":"amqp://%s:%s@172.16.186.101:5672/ai-server","ai_rmq_type_rmq_user":"xmrbi","ai_rmq_type_rmq_pass":"xmrbi.rmq@123","ai_rmq_type_rmq_queue":"ai-app-file-callback.5c40bb70e8a8493c8dc00ff9dbce1b2d",`,
							source2 := strings.Replace(source1, `"ID":346,"code":"28762202651492698_output","name":"28762202651492698_output","ai_rmq_type_rmq_url":"amqp://%s:%s@172.16.186.14:3765/ai-server","ai_rmq_type_rmq_user":"metro","ai_rmq_type_rmq_pass":"11Yvv?FXkb3+","ai_rmq_type_rmq_queue":"ai-app-file-callback.28762202651492698",`,
								fmt.Sprintf(`"ID":%d,"code":"%s","name":"%s","ai_rmq_type_rmq_url":"%s","ai_rmq_type_rmq_user":"%s","ai_rmq_type_rmq_pass":"%s","ai_rmq_type_rmq_queue":"%s",`,
									output_id, output_code, output_code,
									rmqUrl,
									u.Username, u.Password,
									u.Queues[i].CallbackQueue,
								),
								1)
							//如果需要在替换其他的数据
							new_aiScene.Source = source2
						}
					}
					err = new_aiScene.Create()
					if err == nil {
						flow.AutoCreat(&new_aiScene)
						task.Run_Task(new_aiScene.ID, mmmm.SCENETYPE_GUIDAOXIANWANG_ZH)
					}
				}
			}
		}
		//删除本次没有的摄像头
		//先查找现有几个任务,然后遍历下发的数据把不存在的删掉
		aiScenes, counts := mmmm.ListAiScenes("", "", string(mmmm.SCENETYPE_GUIDAOXIANWANG_ZH), 1, 2048, "", "", "")
		for j := 0; j < int(counts); j++ {
			if len(u.Queues) == 0 {
				//没找到合适的数据,关闭开关
				aiScenes[j].UpdateAiScenes(map[string]interface{}{
					"is_use": false,
				})

				mmmm.DeleteAiModelLabelByAiSceneID(aiScenes[j].ID)
				aiScenes[j].Delete()
				go manage.SendIndexStop(aiScenes[j].Code, false)
			}
			for i := 0; i < len(u.Queues); i++ {
				if aiScenes[j].Code == u.Queues[i].CameraID+"zh" {
					break
				}
				if i+1 == len(u.Queues) {
					//没找到合适的数据,关闭开关
					aiScenes[j].UpdateAiScenes(map[string]interface{}{
						"is_use": false,
					})
					mmmm.DeleteAiModelLabelByAiSceneID(aiScenes[j].ID)
					aiScenes[j].Delete()
					go manage.SendIndexStop(aiScenes[j].Code, false)
				}
			}
		}
	} else {
		msg = err.Error()
	}

	c.Data["json"] = map[string]interface{}{
		"msg":  msg,
		"code": code,
	}
	c.ServeJSON()
}
