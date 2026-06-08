package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"yldetection/models/mmmm"
	"yldetection/work/doai"
)

func main() {
	fileName := "./train-5-20250401082614-v0002_out.zip"
	filebyte, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Printf("err : %v\n", err)
		return
	}
	var aimodel mmmm.AiModel
	aimodel.Code = "jjj"
	aimodel.Base64 = base64.StdEncoding.EncodeToString(filebyte)
	aimodel.BaseName = "train-5-20250401082614-v0002_out.zip"
	err = doai.AutoCreatFile(&aimodel)
	aimodel.Create()
	fmt.Printf("err : %v\n", err)
	fmt.Printf("aimodel : %+v\n", aimodel)
	// t.Logf("Test_Auto : %+v", data)
	// t.Logf("err : %+v\n", err)
}
