package modelupload

import (
	"strings"
	"yldetection/models/mmmm"
	"yldetection/work/autogetversion"
	"yldetection/work/doai"

	"gitee.com/wulalade/hwpack/loglog"
)

func AutoDown(aiShowList_id uint, remote_id string) {
	//自动下载流程
	// remote_id  modelListList.ID + "||" + modelParaPage.List[i].ID
	arry := strings.Split(remote_id, "||")
	if len(arry) != 2 {
		loglog.Handler.Warn("aiShowList_id[%d] remote_id:[%s] is err", aiShowList_id, remote_id)
		return
	}
	algModelVersionRecord, err_2 := mmmm.GetAiPostByCode("algModelVersionRecord")
	if err_2 != nil {
		loglog.Handler.Warn("aiShowList_id[%d] remote_id:[%s] get algModelVersionRecord is err :%v", aiShowList_id, remote_id, err_2)
		return
	}
	aiShowList, err_3 := mmmm.GeAiShowListByID(aiShowList_id)
	if err_3 != nil {
		loglog.Handler.Warn("aiShowList_id[%d] remote_id:[%s] get GeAiShowListByID is err :%v", aiShowList_id, remote_id, err_3)
		return
	}
	var p2 autogetversion.ModelParaReq
	p2.PageNo = 1
	p2.PageSize = 1024 * 10
	p2.AlgModelId = arry[0]

	aipost_map := make(map[string]string, 0)
	aipost_handlers := algModelVersionRecord.Get()
	for i := 0; i < len(aipost_handlers); i++ {
		aipost_map[aipost_handlers[i].Key] = aipost_handlers[i].Value
	}

	err, modelParaPage := autogetversion.GetOneModelList(
		algModelVersionRecord.Url,
		&p2,
		aipost_map,
	)
	if err != nil {
		loglog.Handler.Warn("aiShowList_id[%d] remote_id:[%s] get GetOneModelList is err :%v", aiShowList_id, remote_id, err)
		return
	}
	for i := 0; i < modelParaPage.Count; i++ {
		if modelParaPage.List[i].ID == arry[1] {
			//这里执行下载
			// fmt.Printf("file %+v\n", modelParaPage.List[i])
			url := modelParaPage.List[i].FileUrl + "?tk=" + autogetversion.GetTk()
			// fmt.Printf("file %s\n", url)
			loglog.Handler.Info("url: %s", url)
			var u mmmm.AiModel
			u.Name = aiShowList.Name
			u.Code = aiShowList.Code
			u.BaseType = mmmm.BASETYPE_MODEL
			u.Version = modelParaPage.List[i].Version
			u.Remarks = modelParaPage.List[i].Remarks
			doai.AutoCreatFileWithUrl(url, &u)
			u.Create()
			break
		}
		if i+1 == modelParaPage.Count {
			loglog.Handler.Warn("aiShowList_id[%d] remote_id:[%s] get id not found ", aiShowList_id, remote_id)
		}
	}

}
