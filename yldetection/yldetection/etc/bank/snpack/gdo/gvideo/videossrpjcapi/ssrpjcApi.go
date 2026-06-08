package videossrpjcapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type SSRPCJClient struct {
	BaseURL    string
	Token      string
	ClientId   string
	Secret     string
	HTTPClient *http.Client
}

func NewSSRPCJClient(baseUrl, clientId, secret string) *SSRPCJClient {
	return &SSRPCJClient{
		BaseURL:    baseUrl,
		ClientId:   clientId,
		Secret:     secret,
		HTTPClient: &http.Client{},
	}
}

// RefreshToken 刷新访问令牌
func (c *SSRPCJClient) RefreshToken() error {
	token, err := GetAccessToken(
		c.BaseURL+"/ssrpjc-api/getAccessToken",
		c.ClientId,
		c.Secret,
	)
	if err != nil {
		return err
	}
	c.Token = token
	return nil
}

// GetPreviewURL 获取监控视频URL
func (c *SSRPCJClient) GetPreviewURL(cameraId, streamType, protocol string) (string, error) {
	// 1. 构建URL查询参数
	params := url.Values{}
	params.Add("id", cameraId)
	params.Add("streamType", streamType)
	params.Add("protocol", protocol)

	// 2. 创建GET请求
	req, err := http.NewRequest(
		"GET",
		fmt.Sprintf("%s/ssrpjc-api/query/video/getPreviewURL?%s", c.BaseURL, params.Encode()),
		nil, // GET请求不需要请求体
	)
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %v", err)
	}

	// 3. 设置请求头 (与Postman一致)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Authorization", c.Token)

	// 4. 发送请求
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 5. 检查状态码
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("非预期状态码: %d", resp.StatusCode)
	}

	// 6. 解析响应
	var result struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			URL string `json:"url"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("解析响应失败: %v", err)
	}

	if result.Code != 0 {
		return "", fmt.Errorf("API错误: %s", result.Msg)
	}

	return result.Data.URL, nil
}
