package subcontractupload

import (
	"context"
	"encoding/json"
	"strings"
	"sync"

	"gitee.com/wulalade/hwpack/loglog"
	"gitee.com/wulalade/hwpack/utils"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss/credentials"
	openapicred "github.com/aliyun/credentials-go/credentials"
)

type Access struct {
	AccessKeyID     string `json:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret"`
	Region          string `json:"region"`
	Bucket          string `json:"bucket"`
	Arn             string `json:"arn"`
	RoleSessionName string `json:"role_session_name"`
	Provider        string `json:"provider"`
}

var access Access
var aliclient *oss.Client

func check_client(url string) error {
	if aliclient != nil {
		return nil
	}
	if url == "" {
		url = `{
				"access_key_id": "LTAI5t5pHJkarnWPwV5zTH9J",
				"access_key_secret": "vbzWuofNm4a6kH8c7MJKuXmDCYFxHD",
				"region": "cn-hangzhou",
				"bucket": "flighth",
				"arn": "acs:ram::1581436343295415:role/flighthub2sync",
				"role_session_name": "flighthub2sync",
				"provider": "ali"
			}`
	}
	err := json.Unmarshal([]byte(url), &access)
	if err != nil {
		return err
	}
	config := new(openapicred.Config).
		SetType("access_key").
		// AccessKeyId of your account
		SetAccessKeyId(access.AccessKeyID).
		// AccessKeySecret of your account
		SetAccessKeySecret(access.AccessKeySecret).
		// Format: acs:ram::USER_Id:role/ROLE_NAME
		SetRoleArn(access.Arn).
		// Role Session Name
		SetRoleSessionName(access.RoleSessionName).
		// Not required, limit the permissions of STS Token
		SetPolicy(access.Provider).
		// Not required, limit the Valid time of STS Token
		// SetRoleSessionExpiration(3600)
		SetRoleSessionExpiration(3600 * 5)

	arnCredential, gerr := openapicred.NewCredential(config)
	provider := credentials.CredentialsProviderFunc(func(ctx context.Context) (credentials.Credentials, error) {
		if gerr != nil {
			return credentials.Credentials{}, gerr
		}
		cred, err := arnCredential.GetCredential()
		if err != nil {
			return credentials.Credentials{}, err
		}
		return credentials.Credentials{
			AccessKeyID:     *cred.AccessKeyId,
			AccessKeySecret: *cred.AccessKeySecret,
			SecurityToken:   *cred.SecurityToken,
		}, nil
	})

	cfg := oss.LoadDefaultConfig().
		WithCredentialsProvider(provider).
		WithRegion(access.Region)
	aliclient = oss.NewClient(cfg)
	return nil
}

var mux sync.Mutex

// func PutOss(stream, url string, fileName string, id string, platname string, name string, encodeName string, fileType string) (error, string) {
// 	mux.Lock()
// 	defer mux.Unlock()

// 	err := check_client(url)
// 	if err != nil {
// 		return err, ""
// 	}
// 	bucketName := access.Bucket
// 	objectName := "record/" + stream + "/" + platname
// 	result, err := aliclient.PutObjectFromFile(context.TODO(), &oss.PutObjectRequest{
// 		Bucket: oss.Ptr(bucketName),
// 		Key:    oss.Ptr(objectName),
// 		// TrafficLimit: (1.5 * 1024 * 1000), //Mb/s
// 		TrafficLimit: (50 * 1024 * 8), //40KB/s
// 	}, fileName)
// 	if err != nil {
// 		loglog.Handler.Info("PutOss PutObjectFromFile :%v", err)
// 		errmsg := err.Error()
// 		if strings.Contains(errmsg, `"https`) && strings.Contains(errmsg, `.mp4"`) {
// 			jjjj := utils.GetBetweenStr(errmsg, `"https`, `.mp4"`)
// 			return nil, "https" + jjjj + ".mp4"
// 		}
// 		if strings.Contains(errmsg, `"https`) && strings.Contains(errmsg, `.jpg"`) {
// 			jjjj := utils.GetBetweenStr(errmsg, `"https`, `.jpg"`)
// 			return nil, "https" + jjjj + ".jpg"
// 		}
// 		return err, ""
// 	}
// 	loglog.Handler.Info("PutOss result %v", result)

// 	result2, err := aliclient.Presign(
// 		context.TODO(),
// 		&oss.GetObjectRequest{
// 			Bucket: oss.Ptr(bucketName),
// 			Key:    oss.Ptr(objectName),
// 		},
// 		// oss.PresignExpires(time.Hour*24*7),
// 	)
// 	if err != nil {
// 		return err, ""
// 	}
// 	//?x-oss-credential
// 	arry := strings.Split(result2.URL, "?x-oss-credential")
// 	if len(arry) < 1 {
// 		return err, result2.URL
// 	}
// 	return err, arry[0]
// }

func PutOssOther(stream, url string, fileName string, id string, platname string, name string, encodeName string, fileType string) (error, string) {
	err := check_client(url)
	if err != nil {
		return err, ""
	}
	bucketName := access.Bucket
	objectName := "other/" + stream + "/" + platname
	result, err := aliclient.PutObjectFromFile(context.TODO(), &oss.PutObjectRequest{
		Bucket: oss.Ptr(bucketName),
		Key:    oss.Ptr(objectName),
	}, fileName)
	if err != nil {
		loglog.Handler.Info("PutOss PutObjectFromFile :%v", err)
		errmsg := err.Error()
		if strings.Contains(errmsg, `"https`) && strings.Contains(errmsg, `.mp4"`) {
			jjjj := utils.GetBetweenStr(errmsg, `"https`, `.mp4"`)
			return nil, "https" + jjjj + ".mp4"
		}
		if strings.Contains(errmsg, `"https`) && strings.Contains(errmsg, `.jpg"`) {
			jjjj := utils.GetBetweenStr(errmsg, `"https`, `.jpg"`)
			return nil, "https" + jjjj + ".jpg"
		}
		return err, ""
	}
	loglog.Handler.Info("PutOss result %v", result)

	result2, err := aliclient.Presign(
		context.TODO(),
		&oss.GetObjectRequest{
			Bucket: oss.Ptr(bucketName),
			Key:    oss.Ptr(objectName),
		},
		// oss.PresignExpires(time.Hour*24*7),
	)
	if err != nil {
		return err, ""
	}
	//?x-oss-credential
	arry := strings.Split(result2.URL, "?x-oss-credential")
	if len(arry) < 1 {
		return err, result2.URL
	}
	return err, arry[0]
}

func PutOss(stream, url string, fileName string, id string, platname string, name string, encodeName string, fileType string) (error, string) {
	mux.Lock()
	defer mux.Unlock()

	err := check_client(url)
	if err != nil {
		return err, ""
	}
	bucketName := access.Bucket
	objectName := "record/" + stream + "/" + platname

	u := aliclient.NewUploader()

	request := &oss.PutObjectRequest{
		Bucket: oss.Ptr(bucketName),
		Key:    oss.Ptr(objectName),
	}
	_, err = u.UploadFile(context.TODO(), request, fileName, func(uo *oss.UploaderOptions) {
		// uo.PartSize = 10 * 1024 * 1024
		uo.PartSize = 5 * 1024 * 1024
		uo.ParallelNum = 1
		uo.LeavePartsOnError = true
		uo.EnableCheckpoint = true
		uo.CheckpointDir = "/tmp"
	})

	if err != nil {
		return err, ""
	}
	result2, err := aliclient.Presign(
		context.TODO(),
		&oss.GetObjectRequest{
			Bucket: oss.Ptr(bucketName),
			Key:    oss.Ptr(objectName),
		},
	)
	//?x-oss-credential
	arry := strings.Split(result2.URL, "?x-oss-credential")
	if len(arry) < 1 {
		return err, result2.URL
	}
	return err, arry[0]
}
