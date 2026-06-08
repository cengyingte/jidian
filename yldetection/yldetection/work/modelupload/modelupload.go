package modelupload

import (
	"time"
	"yldetection/models/mmmm"
	"yldetection/work/autogetversion"
)

func auto_task(aipost *mmmm.AiPost, aipost2 *mmmm.AiPost) {

	var p autogetversion.ModelListReq
	p.PageSize = 1024 * 10
	p.PageNo = 1

	aipost_map := make(map[string]string, 0)
	aipost_handlers := aipost.Get()
	for i := 0; i < len(aipost_handlers); i++ {
		aipost_map[aipost_handlers[i].Key] = aipost_handlers[i].Value
	}

	err, modelListPage := autogetversion.GetModelList(
		aipost.Url,
		&p,
		aipost_map,
	)
	if err == nil {
		//fmt.Printf("modelListPage %+v\n", modelListPage)
		for i := 0; i < modelListPage.Count; i++ {
			if modelListPage.List[i].PlatformType != device_platform {
				if modelListPage.List[i].PlatformType == "orinnx" && device_platform == "t4amd64" {
					//继续
				} else if modelListPage.List[i].PlatformType == "t4amd64" && device_platform == "orinnx" {
					//继续
				} else if (modelListPage.List[i].PlatformType == "orinnx" || modelListPage.List[i].PlatformType == "t4amd64" || modelListPage.List[i].PlatformType == "a100amd64") && device_platform == "a100amd64" {
					//继续
				} else {
					continue
				}
			}
			code_gen(&modelListPage.List[i], aipost2)
		}
	}
}

func code_gen(modelListList *autogetversion.ModelListList, aipost *mmmm.AiPost) {
	var p2 autogetversion.ModelParaReq
	p2.PageNo = 1
	p2.PageSize = 1024 * 10
	p2.AlgModelId = modelListList.ID

	aipost_map := make(map[string]string, 0)
	aipost_handlers := aipost.Get()
	for i := 0; i < len(aipost_handlers); i++ {
		aipost_map[aipost_handlers[i].Key] = aipost_handlers[i].Value
	}
	err, modelParaPage := autogetversion.GetOneModelList(
		aipost.Url,
		&p2,
		aipost_map,
	)
	if err == nil {
		aiShowTypeMapOneToOnes := make([]mmmm.AiShowTypeMapOneToOne, 0)
		for i := 0; i < int(modelParaPage.Count); i++ {
			aiShowTypeMapOneToOnes = append(aiShowTypeMapOneToOnes, mmmm.AiShowTypeMapOneToOne{
				// ID:      modelParaPage.List[i].ID,
				ID:      modelListList.ID + "||" + modelParaPage.List[i].ID,
				Version: modelParaPage.List[i].Version,
			})
		}
		mapOneToOne := mmmm.AiShowListGenerate(aiShowTypeMapOneToOnes)
		aiShowList, err := mmmm.GeAiShowListByCode(modelListList.Code)
		if err == nil {
			//已经存在
			if aiShowList.MapOneToOne != mapOneToOne {
				aiShowList.MapOneToOne = mapOneToOne
				aiShowList.UpallAiShowList()
			} else if aiShowList.Name != modelListList.Name ||
				aiShowList.Remarks != modelListList.Remarks {
				aiShowList.Name = modelListList.Name
				aiShowList.Remarks = modelListList.Remarks
				aiShowList.UpallAiShowList()
			}
		} else {
			//新增
			aiShowList := mmmm.AiShowList{
				Name:    modelListList.Name,
				Code:    modelListList.Code,
				Remarks: modelListList.Remarks,
			}
			aiShowList.MapOneToOne = mapOneToOne
			aiShowList.Create()
		}
	}
}

func local_gen() {
	//本地已有算法,自动根据本地已有的数据生成
	aimodels, aimodels_len := mmmm.ListAimodels("", "", string(mmmm.BASETYPE_MODEL), 1, 10*1024, "", "", "", "", "")
	for i := 0; i < int(aimodels_len); i++ {
		_, err := mmmm.GeAiShowListByCode(aimodels[i].Code)
		if err == nil {
			//已经存在
			continue
		} else {
			aiShowList := mmmm.AiShowList{
				Name:    aimodels[i].Name,
				Code:    aimodels[i].Code,
				Remarks: aimodels[i].Remarks,
			}
			aiShowList.Create()
		}
	}
}

var device_platform string = ""

func SetDevicePlatform(platform string) {
	device_platform = platform
}

func Run() {
	// var aiPostTypeMapOneToOne []mmmm.AiPostTypeMapOneToOne = []mmmm.AiPostTypeMapOneToOne{
	// 	mmmm.AiPostTypeMapOneToOne{Key: "Authorization", Value: "Bearer onecas-eyJhbGciOiJIUzUxMiJ9.eyJsb2dpbk5hbWUiOiJqZWVhZG1pbiIsImlkIjoiYzVmZDM4M2QzYjU4NDBhYWE5NjgwZWM2ODBmNGY1YTMiLCJleHAiOjE3NjcxMTA0MDAsImlhdCI6MTczNTAyOTg2MH0.3bL3uLjlf9Tq12dHy06MbIWq8Cdx5n9kXg3zt4YH54WvW7WUUD_zl-LeQJ86JsUvXaZfY-44Y7YHcn6Kf4q4tA"},
	// }
	// byte_token, _ := json.Marshal(
	// 	aiPostTypeMapOneToOne,
	// )

	// var aipost_1, aipost_2 mmmm.AiPost
	// aipost_1.Url = "http://172.16.180.64:3002/xmrbi-onecas-alglibrary/alglibrary/algModel/list"
	// aipost_1.MapOneToOne = string(byte_token)

	// aipost_2.Url = "http://172.16.180.64:3002/xmrbi-onecas-alglibrary/alglibrary/algModelVersionRecord/list"
	// aipost_2.MapOneToOne = string(byte_token)

	// auto_task(&aipost_1, &aipost_2)

	one_start := false

	for {
		algModel, err_1 := mmmm.GetAiPostByCode("algModel")
		algModelVersionRecord, err_2 := mmmm.GetAiPostByCode("algModelVersionRecord")
		if err_1 == nil && err_2 == nil {
			auto_task(algModel, algModelVersionRecord)
		}
		if !one_start {
			local_gen()
			one_start = true
		}
		time.Sleep(time.Hour * 24)
	}

}
