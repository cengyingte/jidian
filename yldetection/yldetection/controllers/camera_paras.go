package controllers

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
	"yldetection/models"
	"yldetection/models/flow"
	"yldetection/models/mmmm"
	"yldetection/work/doai"
	"yldetection/work/manage"
	"yldetection/work/modelupload"
	"yldetection/work/task"

	"gitee.com/wulalade/hwpack/loglog"
	"github.com/astaxie/beego"
)

type CameraParasCon struct {
	beego.Controller
}

type List_t struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

var model_type = []List_t{
	{Value: string(mmmm.BASETYPE_NONE), Label: "未定义"},
	{Value: string(mmmm.BASETYPE_MODEL), Label: "目标检测模型"},
	{Value: string(mmmm.BASETYPE_CAMERA), Label: "摄像头输入源"},
	{Value: string(mmmm.BASETYPE_DATA), Label: "数据后处理"},
	{Value: string(mmmm.BASETYPE_OUTRTMP), Label: "RTMP输出"},
	{Value: string(mmmm.BASETYPE_API), Label: "API输入"},
	{Value: string(mmmm.BASETYPE_HTTP), Label: "http处理"},
	{Value: string(mmmm.BASETYPE_DECISION), Label: "判断器"},
	{Value: string(mmmm.BASETYPE_FILTERATE), Label: "过滤器"},
	{Value: string(mmmm.BASETYPE_ADDTIME), Label: "添加时间水印"},
	{Value: string(mmmm.BASETYPE_SAVEIMAGE), Label: "保存图片功能"},
	{Value: string(mmmm.BASETYPE_MAINDEVICE), Label: "主设备"},
	{Value: string(mmmm.BASETYPE_NODEDEVICE), Label: "节点设备"},
	{Value: string(mmmm.BASETYPE_AMQP), Label: "mq"},
	{Value: string(mmmm.BASETYPE_RESULT), Label: "数据结果"},
	{Value: string(mmmm.BASETYPE_ASSOCIATION), Label: "关联事件处理"},
	{Value: string(mmmm.BASETYPE_CLOUDMODEL), Label: "云端模型"},
}

var scene_type = []List_t{
	{Value: string(mmmm.SCENETYPE_NONE), Label: "未定义"},
	{Value: string(mmmm.SCENETYPE_HTTP), Label: "http服务"},
	{Value: string(mmmm.SCENETYPE_CAMERA), Label: "实时视频分析"},
	{Value: string(mmmm.SCENETYPE_SNAP), Label: "定时抓图模块"},
	{Value: string(mmmm.SCENETYPE_POINTTABLE), Label: "点表编辑"},
	{Value: string(mmmm.SCENETYPE_GUIDAOXIANWANG), Label: "线网级"},
	{Value: string(mmmm.SCENETYPE_GUIDAOXIANWANG_YOUHUIPIAO), Label: "线网级_优惠票"},
	{Value: string(mmmm.SCENETYPE_GUIDAOXIANWANG_ZH), Label: "线网级_综合"},
	{Value: string(mmmm.SCENETYPE_RESULT), Label: "数据结果分析"},
	{Value: string(mmmm.SCENETYPE_CAMERA_WURENJI), Label: "实时视频分析（动态算法切换）"},
}

var whenreport_type = []List_t{
	{Value: string(mmmm.WHENREPORTTYPE_NONE), Label: "未定义"},
	{Value: string(mmmm.WHENREPORTTYPE_FIRST), Label: "第一次出现上报"},
	{Value: string(mmmm.WHENREPORTTYPE_FIRST2LAST), Label: "第一次出现和最后一次出现上报"},
	{Value: string(mmmm.WHENREPORTTYPE_FIRST2LAST2WITHEXIT), Label: "第一次出现和最后一次出现上报,以及存在的频率"},
	{Value: string(mmmm.WHENREPORTTYPE_BEST), Label: "出现最好的一次,会延迟"},
	{Value: string(mmmm.WHENREPORTTYPE_STOP), Label: "出现停止的时候上报(8s)"},
	{Value: string(mmmm.WHENREPORTTYPE_SPORT), Label: "运动时定时上报,间隔3秒"},
	{Value: string(mmmm.WHENREPORTTYPE_ASSOCIATION_CACHE), Label: "关联缓存(需新建关联分析节点，配置相关参数)"},
	{Value: string(mmmm.WHENREPORTTYPE_STOP2PLATENO), Label: "出现停止的时候识别车牌上报(8s)"},
	{Value: string(mmmm.WHENREPORTTYPE_CAR), Label: "车辆进入检测，离开检测(含车牌)"},
}

var association_report_type = []List_t{
	{Value: string(mmmm.ASSOCIATION_REPORT_TYPE_NONE), Label: "未定义"},
	{Value: string(mmmm.ASSOCIATION_REPORT_TYPE_HEAD), Label: "次项位于主项内部,并且中心在主项上部"},
	{Value: string(mmmm.ASSOCIATION_REPORT_TYPE_BODY), Label: "次项位于主项内部,并且中心在主项中部"},
	{Value: string(mmmm.ASSOCIATION_REPORT_TYPE_FOOT), Label: "次项位于主项内部,并且中心在主项下部"},
	{Value: string(mmmm.ASSOCIATION_REPORT_TYPE_MIDDLE_UP), Label: "次项位于主项内部,并且中心在主项中上部"},
	{Value: string(mmmm.ASSOCIATION_REPORT_TYPE_MIDDLE_DOWN), Label: "次项位于主项内部,并且中心在主项中下部"},
	{Value: string(mmmm.ASSOCIATION_REPORT_TYPE_ANY), Label: "次项位于主项内部,并且中心在主项中任意位置"},
}

type CameraPara_t struct {
	ID        uint   `json:"id"`
	IP        string `json:"ipAddress"`
	Name      string `json:"name"`
	User      string `json:"user"`
	Password  string `json:"password"`
	RtspUrl   string `json:"rtspUrl"`
	ShapUrl   string `json:"shapUrl"`
	PostUrl   string `json:"postUrl"`
	UpdatedAt string `json:"date"`
	Status    uint   `json:"status"`
	SrcLedIp  string `json:"srcLedIp"`
}

func (c *CameraParasCon) GetCameraParasCon() {

	methon := c.Ctx.Request.URL.String()
	beego.Info("GetCameraParasCon : ", methon)
	//beego.Info("body : ", string(c.Ctx.Input.RequestBody))
	if strings.HasPrefix(methon, "/api/camera/paras/model/base_type") {
		c.Data["json"] = map[string]interface{}{
			"msg":  model_type,
			"code": models.SUCCSE,
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/whenreport/report_type") {
		c.Data["json"] = map[string]interface{}{
			"msg":  whenreport_type,
			"code": models.SUCCSE,
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/association/report_type") {
		c.Data["json"] = map[string]interface{}{
			"msg":  association_report_type,
			"code": models.SUCCSE,
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/model_nolike/list") {
		pageNo, _ := strconv.Atoi(c.Ctx.Input.Query("pageNo"))
		pageSize, _ := strconv.Atoi(c.Ctx.Input.Query("pageSize"))
		orderBy := c.Ctx.Input.Query("orderBy")
		name := c.Ctx.Input.Query("name")
		code := c.Ctx.Input.Query("code")
		base_type := c.Ctx.Input.Query("base_type")
		ip := c.Ctx.Input.Query("ip")
		status := c.Ctx.Input.Query("status")
		list, count := mmmm.ListAimodelsNolike(name, code, base_type, pageNo, pageSize, orderBy, "", "", ip, status)
		c.Data["json"] = map[string]interface{}{
			"msg": map[string]interface{}{
				"list":  list,
				"count": count,
			},
			"code": models.SUCCSE,
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/model/list") {
		pageNo, _ := strconv.Atoi(c.Ctx.Input.Query("pageNo"))
		pageSize, _ := strconv.Atoi(c.Ctx.Input.Query("pageSize"))
		orderBy := c.Ctx.Input.Query("orderBy")
		name := c.Ctx.Input.Query("name")
		code := c.Ctx.Input.Query("code")
		base_type := c.Ctx.Input.Query("base_type")
		ip := c.Ctx.Input.Query("ip")
		status := c.Ctx.Input.Query("status")
		list, count := mmmm.ListAimodels(name, code, base_type, pageNo, pageSize, orderBy, "", "", ip, status)
		c.Data["json"] = map[string]interface{}{
			"msg": map[string]interface{}{
				"list":  list,
				"count": count,
			},
			"code": models.SUCCSE,
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/model/queryByID") {
		id, _ := strconv.Atoi(c.Ctx.Input.Query("ID"))
		aiMode, err := mmmm.GetAiModelByID(uint(id))
		if err != nil {
			loglog.Handler.Info("paras/model/queryByID [%v]: %v", id, err)
			c.Data["json"] = map[string]interface{}{
				"msg":  err.Error(),
				"code": models.SUCCSE,
			}
		} else {
			c.Data["json"] = map[string]interface{}{
				"msg":  aiMode,
				"code": models.SUCCSE,
			}
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/scene/scene_type") {
		c.Data["json"] = map[string]interface{}{
			"msg":  scene_type,
			"code": models.SUCCSE,
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/scene/list") {
		pageNo, _ := strconv.Atoi(c.Ctx.Input.Query("pageNo"))
		pageSize, _ := strconv.Atoi(c.Ctx.Input.Query("pageSize"))
		orderBy := c.Ctx.Input.Query("orderBy")
		name := c.Ctx.Input.Query("name")
		code := c.Ctx.Input.Query("code")
		scene_type := c.Ctx.Input.Query("scene_type")
		list, count := mmmm.ListAiScenes(name, code, scene_type, pageNo, pageSize, orderBy, "", "")
		c.Data["json"] = map[string]interface{}{
			"msg": map[string]interface{}{
				"list":  list,
				"count": count,
			},
			"code": models.SUCCSE,
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/scene/queryByID") {
		id, _ := strconv.Atoi(c.Ctx.Input.Query("ID"))
		aiscene, err := mmmm.GetAiSceneByID(uint(id), true)
		if err != nil {
			loglog.Handler.Info("paras/scene/queryByID [%v]: %v", id, err)
			c.Data["json"] = map[string]interface{}{
				"msg":  err.Error(),
				"code": models.SUCCSE,
			}
		} else {
			c.Data["json"] = map[string]interface{}{
				"msg":  aiscene,
				"code": models.SUCCSE,
			}
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/sceneDbFile/queryByID") {
		id, _ := strconv.Atoi(c.Ctx.Input.Query("ID"))
		filebase64, err := flow.DiGetNewDbfile(id)
		if err != nil {
			loglog.Handler.Info("paras/scene/queryByID [%v]: %v", id, err)
			c.Data["json"] = map[string]interface{}{
				"msg":  err.Error(),
				"code": models.SUCCSE,
			}
		} else {
			c.Data["json"] = map[string]interface{}{
				"msg":  filebase64,
				"code": models.SUCCSE,
			}
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/stream/list") {
		pageNo, _ := strconv.Atoi(c.Ctx.Input.Query("pageNo"))
		pageSize, _ := strconv.Atoi(c.Ctx.Input.Query("pageSize"))
		orderBy := c.Ctx.Input.Query("orderBy")
		name := c.Ctx.Input.Query("name")
		code := c.Ctx.Input.Query("code")
		// scene_type := c.Ctx.Input.Query("scene_type")
		// list, count := mmmm.ListAiStreams(name, code, scene_type, pageNo, pageSize, orderBy, "", "")
		list, count := mmmm.ListAiStreams(name, code, "", pageNo, pageSize, orderBy, "", "")
		c.Data["json"] = map[string]interface{}{
			"msg": map[string]interface{}{
				"list":  list,
				"count": count,
			},
			"code": models.SUCCSE,
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/stream/queryByID") {
		id, _ := strconv.Atoi(c.Ctx.Input.Query("ID"))
		aistream, err := mmmm.GeAiStreamByID(uint(id))
		if err != nil {
			loglog.Handler.Info("paras/stream/queryByID [%v]: %v", id, err)
			c.Data["json"] = map[string]interface{}{
				"msg":  err.Error(),
				"code": models.SUCCSE,
			}
		} else {
			c.Data["json"] = map[string]interface{}{
				"msg":  aistream,
				"code": models.SUCCSE,
			}
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/model_label/list") {
		scene, _ := strconv.Atoi(c.Ctx.Input.Query("scene"))
		pageNo, _ := strconv.Atoi(c.Ctx.Input.Query("pageNo"))
		pageSize, _ := strconv.Atoi(c.Ctx.Input.Query("pageSize"))
		orderBy := c.Ctx.Input.Query("orderBy")
		name := c.Ctx.Input.Query("name")
		code := c.Ctx.Input.Query("code")
		base_type := c.Ctx.Input.Query("base_type")
		list, count := mmmm.ListAimodelsBySene(uint(scene), name, code, base_type, pageNo, pageSize, orderBy, "", "")
		c.Data["json"] = map[string]interface{}{
			"msg": map[string]interface{}{
				"list":  list,
				"count": count,
			},
			"code": models.SUCCSE,
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/label_paras/list") {
		ai_scene_id, _ := strconv.Atoi(c.Ctx.Input.Query("ai_scene_id"))
		list, count := mmmm.GetAiModelLabelParaByAiSceneID(uint(ai_scene_id))
		c.Data["json"] = map[string]interface{}{
			"msg": map[string]interface{}{
				"list":  list,
				"count": count,
			},
			"code": models.SUCCSE,
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/ai_post/list") {
		pageNo, _ := strconv.Atoi(c.Ctx.Input.Query("pageNo"))
		pageSize, _ := strconv.Atoi(c.Ctx.Input.Query("pageSize"))
		orderBy := c.Ctx.Input.Query("orderBy")
		name := c.Ctx.Input.Query("name")
		code := c.Ctx.Input.Query("code")
		url := c.Ctx.Input.Query("url")
		// scene_type := c.Ctx.Input.Query("scene_type")
		// list, count := mmmm.ListAiStreams(name, code, scene_type, pageNo, pageSize, orderBy, "", "")
		list, count := mmmm.ListAiPosts(name, code, "", pageNo, pageSize, orderBy, "", "", url)
		c.Data["json"] = map[string]interface{}{
			"msg": map[string]interface{}{
				"list":  list,
				"count": count,
			},
			"code": models.SUCCSE,
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/ai_post/queryByID") {
		id, _ := strconv.Atoi(c.Ctx.Input.Query("ID"))
		aipost, err := mmmm.GetAiPostByID(uint(id))
		if err != nil {
			loglog.Handler.Info("paras/ai_post/queryByID [%v]: %v", id, err)
			c.Data["json"] = map[string]interface{}{
				"msg":  err.Error(),
				"code": models.SUCCSE,
			}
		} else {
			c.Data["json"] = map[string]interface{}{
				"msg":  aipost,
				"code": models.SUCCSE,
			}
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/result/list") {
		pageNo, _ := strconv.Atoi(c.Ctx.Input.Query("pageNo"))
		pageSize, _ := strconv.Atoi(c.Ctx.Input.Query("pageSize"))
		orderBy := c.Ctx.Input.Query("orderBy")
		scene_ID, _ := strconv.Atoi(c.Ctx.Input.Query("scene_ID"))
		event := c.Ctx.Input.Query("event")
		startTime := c.Ctx.Input.Query("startTime")
		endTime := c.Ctx.Input.Query("endTime")
		list, count := models.ListResultsByAiSceneID2Event(uint(scene_ID), event, pageNo, pageSize, orderBy, startTime, endTime)
		c.Data["json"] = map[string]interface{}{
			"msg": map[string]interface{}{
				"list":  list,
				"count": count,
			},
			"code": models.SUCCSE,
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/result/queryByID") {
		id, _ := strconv.Atoi(c.Ctx.Input.Query("ID"))
		result, err := models.GetResultByIdOne(uint(id))
		if err != nil {
			loglog.Handler.Info("paras/result/queryByID [%d]: %v", uint(id), err)
			c.Data["json"] = map[string]interface{}{
				"msg":  err.Error(),
				"code": models.SUCCSE,
			}
		} else {
			c.Data["json"] = map[string]interface{}{
				"msg":  result,
				"code": models.SUCCSE,
			}
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/ai_show/list") {
		pageNo, _ := strconv.Atoi(c.Ctx.Input.Query("pageNo"))
		pageSize, _ := strconv.Atoi(c.Ctx.Input.Query("pageSize"))
		orderBy := c.Ctx.Input.Query("orderBy")
		name := c.Ctx.Input.Query("name")
		code := c.Ctx.Input.Query("code")
		list, count := mmmm.ListAiShows(name, code, "", pageNo, pageSize, orderBy, "", "")
		c.Data["json"] = map[string]interface{}{
			"msg": map[string]interface{}{
				"list":  list,
				"count": count,
			},
			"code": models.SUCCSE,
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/ai_show/queryByID") {
		id, _ := strconv.Atoi(c.Ctx.Input.Query("ID"))
		aipost, err := mmmm.GeAiShowListByID(uint(id))
		if err != nil {
			loglog.Handler.Info("paras/ai_show/queryByID [%v]: %v", id, err)
			c.Data["json"] = map[string]interface{}{
				"msg":  err.Error(),
				"code": models.SUCCSE,
			}
		} else {
			c.Data["json"] = map[string]interface{}{
				"msg":  aipost,
				"code": models.SUCCSE,
			}
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/example/list") {
		pageNo, _ := strconv.Atoi(c.Ctx.Input.Query("pageNo"))
		pageSize, _ := strconv.Atoi(c.Ctx.Input.Query("pageSize"))
		orderBy := c.Ctx.Input.Query("orderBy")
		name := c.Ctx.Input.Query("name")
		code := c.Ctx.Input.Query("code")
		scene_type := c.Ctx.Input.Query("scene_type")
		list, count := mmmm.ListAiExamples(name, code, scene_type, pageNo, pageSize, orderBy, "", "")
		c.Data["json"] = map[string]interface{}{
			"msg": map[string]interface{}{
				"list":  list,
				"count": count,
			},
			"code": models.SUCCSE,
		}
	} else if strings.HasPrefix(methon, "/api/camera/paras/example/queryByID") {
		id, _ := strconv.Atoi(c.Ctx.Input.Query("ID"))
		aiexample, err := mmmm.GetAiExampleByID(uint(id))
		if err != nil {
			loglog.Handler.Info("paras/scene/queryByID [%v]: %v", id, err)
			c.Data["json"] = map[string]interface{}{
				"msg":  err.Error(),
				"code": models.SUCCSE,
			}
		} else {
			c.Data["json"] = map[string]interface{}{
				"msg":  aiexample,
				"code": models.SUCCSE,
			}
		}
	} else {
		cameraParas := make([]CameraPara_t, 0)
		mangeTs := manage.GetAllMange()
		for _, mangeT := range mangeTs {
			cameraPara := CameraPara_t{
				ID:        mangeT.Camera.ID,
				IP:        mangeT.Camera.Ip,
				Name:      mangeT.Camera.Name,
				User:      mangeT.Camera.User,
				Password:  mangeT.Camera.Password,
				RtspUrl:   mangeT.Camera.StreamUrl,
				ShapUrl:   mangeT.Camera.ShapshotUrl,
				PostUrl:   mangeT.Camera.PostUrl,
				UpdatedAt: mangeT.Camera.CreatedAt.Format("2006-01-02 15:04:05"),
				Status:    mangeT.Camera.Status,
				SrcLedIp:  mangeT.Camera.SrcLedIp,
			}
			cameraParas = append(cameraParas, cameraPara)
		}

		c.Data["json"] = map[string]interface{}{
			"msg":  cameraParas,
			"code": models.SUCCSE,
		}
	}

	c.ServeJSON()
}

type Datajson struct {
	Id   string `json:"id"`
	Data string `json:"data"`
}

func (c *CameraParasCon) PostCameraParasCon() {
	TableForm := c.GetString("TableForm")
	res, err := ResolutionTableForm(TableForm)
	//fmt.Println("PostCameraParasCon", res)
	code := models.SUCCSE
	var msg interface{}
	if err == nil {
		if res.Identify == "model_type" {
			msg = "successful"
			if res.CmdTpye == "add" {
				u := mmmm.AiModel{}
				err := json.Unmarshal([]byte(res.Msg), &u)
				if err == nil {
					if u.ID == 0 {
						u.CreatedAt = time.Time{}
						u.UpdatedAt = time.Time{}
						doai.AutoCreatFile(&u)
						err = u.Create()
						if err != nil {
							loglog.Handler.Info("model_type add [%s] %v", res.Msg, err)
							msg = err.Error()
						}
					} else {
						doai.AutoCreatFile(&u)
						err = u.UpallAiModel()
						if err != nil {
							loglog.Handler.Info("model_type edit [%s] %v", res.Msg, err)
							msg = err.Error()
						}
					}
				} else {
					loglog.Handler.Info("model_type add [%s] %v", res.Msg, err)
					msg = err.Error()
				}
			} else if res.CmdTpye == "del" {
				if strings.Contains(res.Msg, ",") {
					arry := strings.Split(res.Msg, ",")
					arry_uints := []uint{}
					for i := 0; i < len(arry); i++ {
						arry_int, err := strconv.Atoi(arry[i])
						if err == nil {
							arry_uints = append(arry_uints, uint(arry_int))
						}
					}
					err = mmmm.RecordsAimodels(arry_uints)
					if err != nil {
						loglog.Handler.Info("model_type del [%s] %v", res.Msg, err)
						msg = err.Error()
					}
				} else {
					arry_int, err := strconv.Atoi(res.Msg)
					if err != nil {
						loglog.Handler.Info("model_type del [%s] %v", res.Msg, err)
						msg = err.Error()
					} else {
						err = mmmm.RecordsAimodels([]uint{uint(arry_int)})
						if err != nil {
							loglog.Handler.Info("model_type del [%s] %v", res.Msg, err)
							msg = err.Error()
						}
					}
				}
			}
		} else if res.Identify == "scene" {
			msg = "successful"
			if res.CmdTpye == "add" {
				u := mmmm.AiScene{}
				err := json.Unmarshal([]byte(res.Msg), &u)
				if err == nil {
					if u.ID == 0 {
						u.CreatedAt = time.Time{}
						u.UpdatedAt = time.Time{}
						u.AiModelLabel = []mmmm.AiModelLabel{}
						err = u.Create()
						if err != nil {
							loglog.Handler.Info("scene add [%s] %v", res.Msg, err)
							msg = err.Error()
						} else {
							flow.AutoCreat(&u)
							loglog.Handler.Info("scene flow add [%s] %v", res.Msg, err)
						}
					} else {
						err = u.UpallAiScene()
						if err != nil {
							loglog.Handler.Info("scene edit [%s] %v", res.Msg, err)
							msg = err.Error()
						}
					}
				} else {
					loglog.Handler.Info("scene add [%s] %v", res.Msg, err)
					msg = err.Error()
				}
			} else if res.CmdTpye == "del" {
				if strings.Contains(res.Msg, ",") {
					arry := strings.Split(res.Msg, ",")
					arry_uints := []uint{}
					for i := 0; i < len(arry); i++ {
						arry_int, err := strconv.Atoi(arry[i])
						if err == nil {
							arry_uints = append(arry_uints, uint(arry_int))
						}
					}
					err = mmmm.RemoveAiScenes(arry_uints)
					if err != nil {
						loglog.Handler.Info("model_type del [%s] %v", res.Msg, err)
						msg = err.Error()
					}
				} else {
					arry_int, err := strconv.Atoi(res.Msg)
					if err != nil {
						loglog.Handler.Info("model_type del [%s] %v", res.Msg, err)
						msg = err.Error()
					} else {
						err = mmmm.RemoveAiScenes([]uint{uint(arry_int)})
						if err != nil {
							loglog.Handler.Info("model_type del [%s] %v", res.Msg, err)
							msg = err.Error()
						}
						//删除场景对应的流媒体
						err = mmmm.RemoveAiStreams([]uint{uint(arry_int)})
						if err != nil {
							loglog.Handler.Info("RemoveAiStreams del  %v", err)
						}
					}
				}
			}
		} else if res.Identify == "stream" {
			msg = "successful"
			if res.CmdTpye == "add" {
				u := mmmm.AiStream{}
				err := json.Unmarshal([]byte(res.Msg), &u)
				if err == nil {
					if u.ID != 0 {
						// err = u.UpdateAiStream("gbID", u.GbID)
						err = u.UpdateAiStreams(map[string]interface{}{
							"gbID": u.GbID,
							"name": u.Name,
						})
						if err != nil {
							loglog.Handler.Info("stream edit [%s] %v", res.Msg, err)
							msg = err.Error()
						}
					} else {
						msg = fmt.Sprintf("stream add id is 0")
					}
				} else {
					loglog.Handler.Info("stream add [%s] %v", res.Msg, err)
					msg = err.Error()
				}
			}
		} else if res.Identify == "flow" {
			msg = "successful"
			if res.CmdTpye == "save" {
				u := Datajson{}
				err := json.Unmarshal([]byte(res.Msg), &u)
				if err == nil {
					id, err := strconv.Atoi(u.Id)
					if err == nil {
						aiScene, err := mmmm.GetAiSceneByID(uint(id), false)
						if err == nil {
							if aiScene.Source == u.Data {
								//不需要操作即可
							} else {
								err = aiScene.UpdateAiScene("source", u.Data)
								if err != nil {
									loglog.Handler.Info("flow save [%s] %v", res.Msg, err)
									msg = err.Error()
								} else {
									flow.AutoCreat(aiScene)
								}
							}
						} else {
							loglog.Handler.Info("flow save [%s] %v", res.Msg, err)
							msg = err.Error()
						}
					} else {
						loglog.Handler.Info("flow save [%s] %v", res.Msg, err)
						msg = err.Error()
					}
				} else {
					loglog.Handler.Info("flow save [%s] %v", res.Msg, err)
					msg = err.Error()
				}
			} else if res.CmdTpye == "del" {

			}
		} else if res.Identify == "label_paras" {
			msg = "successful"
			if res.CmdTpye == "add" {
				u := mmmm.AiModelLabelPara{}
				err := json.Unmarshal([]byte(res.Msg), &u)
				if err == nil {
					if u.ID == 0 {
						u.CreatedAt = time.Time{}
						u.UpdatedAt = time.Time{}
						err = u.Create()
						if err != nil {
							loglog.Handler.Info("label_paras add [%s] %v", res.Msg, err)
							msg = err.Error()
						}
					}
				} else {
					loglog.Handler.Info("label_paras add [%s] %v", res.Msg, err)
					msg = err.Error()
				}
			} else if res.CmdTpye == "del" {
				if strings.Contains(res.Msg, ",") {
					arry := strings.Split(res.Msg, ",")
					arry_uints := []uint{}
					for i := 0; i < len(arry); i++ {
						arry_int, err := strconv.Atoi(arry[i])
						if err == nil {
							arry_uints = append(arry_uints, uint(arry_int))
						}
					}
					err = mmmm.RemoveAiModelLabelParas(arry_uints)
					if err != nil {
						loglog.Handler.Info("label_paras del [%s] %v", res.Msg, err)
						msg = err.Error()
					}
				} else {
					arry_int, err := strconv.Atoi(res.Msg)
					if err != nil {
						loglog.Handler.Info("label_paras del [%s] %v", res.Msg, err)
						msg = err.Error()
					} else {
						err = mmmm.RemoveAiModelLabelParas([]uint{uint(arry_int)})
						if err != nil {
							loglog.Handler.Info("label_paras del [%s] %v", res.Msg, err)
							msg = err.Error()
						}
					}
				}
			}
		} else if res.Identify == "ai_post" {
			msg = "successful"
			if res.CmdTpye == "add" {
				u := mmmm.AiPost{}
				err := json.Unmarshal([]byte(res.Msg), &u)
				if err == nil {
					if u.ID == 0 {
						u.CreatedAt = time.Time{}
						u.UpdatedAt = time.Time{}
						err = u.Create()
						if err != nil {
							loglog.Handler.Info("ai_post add [%s] %v", res.Msg, err)
							msg = err.Error()
						}
					} else {
						err = u.UpallAiPost()
						if err != nil {
							loglog.Handler.Info("ai_post edit [%s] %v", res.Msg, err)
							msg = err.Error()
						}
					}
				} else {
					loglog.Handler.Info("ai_post add [%s] %v", res.Msg, err)
					msg = err.Error()
				}
			} else if res.CmdTpye == "del" {
				if strings.Contains(res.Msg, ",") {
					arry := strings.Split(res.Msg, ",")
					arry_uints := []uint{}
					for i := 0; i < len(arry); i++ {
						arry_int, err := strconv.Atoi(arry[i])
						if err == nil {
							arry_uints = append(arry_uints, uint(arry_int))
						}
					}
					err = mmmm.RecordsAiPosts(arry_uints)
					if err != nil {
						loglog.Handler.Info("ai_post del [%s] %v", res.Msg, err)
						msg = err.Error()
					}
				} else {
					arry_int, err := strconv.Atoi(res.Msg)
					if err != nil {
						loglog.Handler.Info("ai_post del [%s] %v", res.Msg, err)
						msg = err.Error()
					} else {
						err = mmmm.RecordsAiPosts([]uint{uint(arry_int)})
						if err != nil {
							loglog.Handler.Info("ai_post del [%s] %v", res.Msg, err)
							msg = err.Error()
						}
					}
				}
			}
		} else if res.Identify == "result" {
			msg = "successful"
			if res.CmdTpye == "add" {
				u := models.Result{}
				err := json.Unmarshal([]byte(res.Msg), &u)
				if err == nil {
					if u.ID == 0 {
						loglog.Handler.Info("result id is 0 [%s] %v", res.Msg, err)
					} else {
						old, err := models.GetResultByIdOne(u.ID)
						if err == nil {
							if u.UpFlag != old.UpFlag {
								if u.UpFlag {
									err = old.ChangeUpFlag()
									if err != nil {
										loglog.Handler.Info("result change old [%s] %v", res.Msg, err)
										msg = err.Error()
									}
								} else {
									err = old.ChangeUpFlagFalse()
									if err != nil {
										loglog.Handler.Info("result change old [%s] %v", res.Msg, err)
										msg = err.Error()
									}
								}
							}
						} else {
							loglog.Handler.Info("result read old [%s] %v", res.Msg, err)
							msg = err.Error()
						}
					}
				} else {
					loglog.Handler.Info("result add [%s] %v", res.Msg, err)
					msg = err.Error()
				}
			} else if res.CmdTpye == "del" {
				if strings.Contains(res.Msg, ",") {
					arry := strings.Split(res.Msg, ",")
					arry_uints := []uint{}
					for i := 0; i < len(arry); i++ {
						arry_int, err := strconv.Atoi(arry[i])
						if err == nil {
							arry_uints = append(arry_uints, uint(arry_int))
						}
					}
					err = models.ResultsRemoves(arry_uints)
					if err != nil {
						loglog.Handler.Info("ai_show del [%s] %v", res.Msg, err)
						msg = err.Error()
					}
				} else {
					arry_int, err := strconv.Atoi(res.Msg)
					if err != nil {
						loglog.Handler.Info("ai_show del [%s] %v", res.Msg, err)
						msg = err.Error()
					} else {
						err = models.ResultsRemoves([]uint{uint(arry_int)})
						if err != nil {
							loglog.Handler.Info("ai_show del [%s] %v", res.Msg, err)
							msg = err.Error()
						}
					}
				}
			}
		} else if res.Identify == "ai_show" {
			msg = "successful"
			if res.CmdTpye == "add" {
				u := mmmm.AiShowList{}
				err := json.Unmarshal([]byte(res.Msg), &u)
				if err == nil {
					if u.ID == 0 {
						u.CreatedAt = time.Time{}
						u.UpdatedAt = time.Time{}
						err = u.Create()
						if err != nil {
							loglog.Handler.Info("ai_show add [%s] %v", res.Msg, err)
							msg = err.Error()
						}
					} else {
						//这里判断如何离线下载
						if u.RemoteId != "" {
							//这里离线下载!
							go modelupload.AutoDown(u.ID, u.RemoteId)
							u.RemoteId = ""
						}
						err = u.UpallAiShowList()
						if err != nil {
							loglog.Handler.Info("ai_show edit [%s] %v", res.Msg, err)
							msg = err.Error()
						}
					}
				} else {
					loglog.Handler.Info("ai_show add [%s] %v", res.Msg, err)
					msg = err.Error()
				}
			} else if res.CmdTpye == "del" {
				if strings.Contains(res.Msg, ",") {
					arry := strings.Split(res.Msg, ",")
					arry_uints := []uint{}
					for i := 0; i < len(arry); i++ {
						arry_int, err := strconv.Atoi(arry[i])
						if err == nil {
							arry_uints = append(arry_uints, uint(arry_int))
						}
					}
					err = mmmm.RemoveAiShowLists(arry_uints)
					if err != nil {
						loglog.Handler.Info("ai_show del [%s] %v", res.Msg, err)
						msg = err.Error()
					}
				} else {
					arry_int, err := strconv.Atoi(res.Msg)
					if err != nil {
						loglog.Handler.Info("ai_show del [%s] %v", res.Msg, err)
						msg = err.Error()
					} else {
						err = mmmm.RemoveAiShowLists([]uint{uint(arry_int)})
						if err != nil {
							loglog.Handler.Info("ai_show del [%s] %v", res.Msg, err)
							msg = err.Error()
						}
					}
				}
			}
		} else if res.Identify == "example" {
			msg = "successful"
			if res.CmdTpye == "add" {
				u := mmmm.AiExample{}
				err := json.Unmarshal([]byte(res.Msg), &u)
				if err == nil {
					if u.ID == 0 {
						u.CreatedAt = time.Time{}
						u.UpdatedAt = time.Time{}
						err = u.Create()
						if err != nil {
							msg = err.Error()
						}
						loglog.Handler.Info("example add [%s] %v", res.Msg, err)
					} else {
						err = u.UpallAiExample()
						if err != nil {
							msg = err.Error()
						}
						loglog.Handler.Info("example edit [%s] %v", res.Msg, err)
					}
				} else {
					loglog.Handler.Info("example add [%s] %v", res.Msg, err)
					msg = err.Error()
				}
			} else if res.CmdTpye == "del" {
				if strings.Contains(res.Msg, ",") {
					arry := strings.Split(res.Msg, ",")
					arry_uints := []uint{}
					for i := 0; i < len(arry); i++ {
						arry_int, err := strconv.Atoi(arry[i])
						if err == nil {
							arry_uints = append(arry_uints, uint(arry_int))
						}
					}
					err = mmmm.RemoveAiExamples(arry_uints)
					if err != nil {
						msg = err.Error()
					}
					loglog.Handler.Info("example del [%s] %v", res.Msg, err)
				} else {
					arry_int, err := strconv.Atoi(res.Msg)
					if err != nil {
						loglog.Handler.Info("example del [%s] %v", res.Msg, err)
						msg = err.Error()
					} else {
						err = mmmm.RemoveAiExamples([]uint{uint(arry_int)})
						if err != nil {
							msg = err.Error()
						}
						loglog.Handler.Info("example del [%s] %v", res.Msg, err)
					}
				}
			}
		} else {
			msg = "successful"
			if res.CmdTpye == "add" {

			} else if res.CmdTpye == "del" {

			} else if res.CmdTpye == "edit" {
				u := CameraPara_t{}
				err := json.Unmarshal([]byte(res.Msg), &u)
				if err == nil {
					camera, err := models.GetCameraByID(u.ID, false)
					if err == nil {
						//fmt.Println("PostCameraParasCon", camera, "\r\n", u)
						if u.IP != camera.Ip ||
							u.Name != camera.Name ||
							u.User != camera.User ||
							u.Password != camera.Password ||
							u.SrcLedIp != camera.SrcLedIp ||
							u.RtspUrl != camera.StreamUrl ||
							u.ShapUrl != camera.ShapshotUrl ||
							u.PostUrl != camera.PostUrl {
							err := camera.UpCameraParas(map[string]interface{}{
								"ip":           u.IP,
								"name":         u.Name,
								"user":         u.User,
								"password":     u.Password,
								"src_led_ip":   u.SrcLedIp,
								"stream_url":   u.RtspUrl,
								"shapshot_url": u.ShapUrl,
								"post_url":     u.PostUrl,
							})
							if err == nil {
								//更新到数据mange
								task.UpMange(camera.ID)
								//如果发现不同立即调用onvif更新数据
								// upCamera.Up_rightNow()

							}
						}
					}
				}
			}
		}
	}
	c.Data["json"] = map[string]interface{}{
		"msg":  msg,
		"code": code,
	}
	c.ServeJSON()
}
