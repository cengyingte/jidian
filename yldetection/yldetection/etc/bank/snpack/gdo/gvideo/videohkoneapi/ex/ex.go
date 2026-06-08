package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"snpack/gdo/gvideo/videohkoneapi"
	"strconv"
)

// 定义表单数据结构
type FormData struct {
	Addr       string
	AK         string
	SK         string
	CamCode    string
	StreamType int
	TsMode     int
	Result     string
	Error      string
	Success    bool
}

var htmlTemplate = `
<!DOCTYPE html>
<html>
<head>
    <title>获取RTSP URL</title>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <style>
        body {
            font-family: Arial, sans-serif;
            max-width: 800px;
            margin: 0 auto;
            padding: 20px;
        }
        .container {
            background-color: #f5f5f5;
            border-radius: 5px;
            padding: 20px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        h1 {
            color: #333;
            text-align: center;
        }
        .form-group {
            margin-bottom: 15px;
        }
        label {
            display: block;
            margin-bottom: 5px;
            font-weight: bold;
        }
        input, select {
            width: 100%;
            padding: 8px;
            border: 1px solid #ddd;
            border-radius: 4px;
            box-sizing: border-box;
        }
        button {
            background-color: #4CAF50;
            color: white;
            padding: 10px 15px;
            border: none;
            border-radius: 4px;
            cursor: pointer;
            font-size: 16px;
        }
        button:hover {
            background-color: #45a049;
        }
        .result {
            margin-top: 20px;
            padding: 15px;
            border-radius: 4px;
        }
        .success {
            background-color: #dff0d8;
            border: 1px solid #d6e9c6;
            color: #3c763d;
        }
        .error {
            background-color: #f2dede;
            border: 1px solid #ebccd1;
            color: #a94442;
        }
        .url-box {
            background-color: #fff;
            border: 1px solid #ddd;
            padding: 10px;
            border-radius: 4px;
            word-break: break-all;
            margin-top: 10px;
        }
        .btn-copy {
            background-color: #337ab7;
            margin-top: 10px;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>海康 OPENAPI 获取RTSP URL</h1>
        
        <form method="post" action="/">
            <div class="form-group">
                <label for="addr">服务地址:</label>
                <input type="text" id="addr" name="addr" value="{{.Addr}}" placeholder="如 https://117.25.176.26:8081" required>
            </div>
            
            <div class="form-group">
                <label for="ak">App Key (AK):</label>
                <input type="text" id="ak" name="ak" value="{{.AK}}" placeholder="输入 App Key" required>
            </div>
            
            <div class="form-group">
                <label for="sk">App Secret (SK):</label>
                <input type="text" id="sk" name="sk" value="{{.SK}}" placeholder="输入 App Secret" required>
            </div>
            
            <div class="form-group">
                <label for="camCode">设备编码:</label>
                <input type="text" id="camCode" name="camCode" value="{{.CamCode}}" placeholder="输入摄像头唯一编码" required>
            </div>
            
            <div class="form-group">
                <label for="streamType">码流类型:</label>
                <select id="streamType" name="streamType">
                    <option value="0" {{if eq .StreamType 0}}selected{{end}}>主码流</option>
                    <option value="1" {{if eq .StreamType 1}}selected{{end}}>子码流</option>
                    <option value="2" {{if eq .StreamType 2}}selected{{end}}>第三码流</option>
                </select>
            </div>
            
            <div class="form-group">
                <label for="tsMode">传输模式:</label>
                <select id="tsMode" name="tsMode">
                    <option value="0" {{if eq .TsMode 0}}selected{{end}}>UDP</option>
                    <option value="1" {{if eq .TsMode 1}}selected{{end}}>TCP</option>
                </select>
            </div>
            
            <button type="submit">获取 RTSP URL</button>
        </form>
        
        {{if .Error}}
        <div class="result error">
            <strong>获取失败:</strong> {{.Error}}
        </div>
        {{end}}
        
        {{if .Success}}
        <div class="result success">
            <strong>获取成功!</strong>
            <div class="url-box">{{.Result}}</div>
            <button class="btn-copy" onclick="copyToClipboard()">复制 URL</button>
        </div>
        {{end}}
    </div>

    <script>
        function copyToClipboard() {
            const urlText = document.querySelector('.url-box').textContent;
            navigator.clipboard.writeText(urlText)
                .then(() => {
                    alert('URL 已复制到剪贴板');
                })
                .catch(err => {
                    console.error('复制失败: ', err);
                    alert('复制失败，请手动复制');
                });
        }
    </script>
</body>
</html>
`

func main() {
	// 创建模板
	tmpl, err := template.New("rtspform").Parse(htmlTemplate)
	if err != nil {
		log.Fatalf("模板解析失败: %v", err)
	}

	// 设置默认值
	formData := FormData{
		Addr:       "https://59.61.72.98:10443",
		AK:         "22871680",
		SK:         "ET3GJYgWqqLwQ6pXz4ZL",
		CamCode:    "5f9de0f4-5c49-4776-b79e-8fdf401f5c59",
		StreamType: 0,
		TsMode:     1,
	}

	// 处理请求
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			// 解析表单
			if err := r.ParseForm(); err != nil {
				formData.Error = fmt.Sprintf("表单解析失败: %v", err)
				tmpl.Execute(w, formData)
				return
			}

			// 获取表单数据
			formData.Addr = r.FormValue("addr")
			formData.AK = r.FormValue("ak")
			formData.SK = r.FormValue("sk")
			formData.CamCode = r.FormValue("camCode")

			fmt.Printf("formData.CamCode: %s\n", formData.CamCode)
			fmt.Printf("formData.Addr: %s\n", formData.Addr)
			fmt.Printf("formData.AK: %s\n", formData.AK)
			fmt.Printf("formData.SK: %s\n", formData.SK)

			// 解析数字类型
			streamType, err := parseIntFormValue(r, "streamType", 0)
			fmt.Printf("streamType: %d\n", streamType)
			if err != nil {
				formData.Error = "码流类型格式错误"
				tmpl.Execute(w, formData)
				return
			}
			formData.StreamType = streamType

			tsMode, err := parseIntFormValue(r, "tsMode", 1)
			if err != nil {
				formData.Error = "传输模式格式错误"
				tmpl.Execute(w, formData)
				return
			}
			formData.TsMode = tsMode

			// 调用API获取RTSP URL
			rtspUrl, err := videohkoneapi.GetPreviewURLs(
				formData.Addr,
				formData.AK,
				formData.SK,
				formData.CamCode,
				formData.StreamType,
				formData.TsMode,
			)

			if err != nil {
				formData.Error = err.Error()
				formData.Success = false
			} else {
				formData.Result = rtspUrl
				formData.Error = ""
				formData.Success = true
			}
		}

		// 渲染模板
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, formData); err != nil {
			log.Printf("模板渲染失败: %v", err)
			http.Error(w, "内部服务器错误", http.StatusInternalServerError)
		}
	})

	// 启动服务器
	log.Println("服务器启动在 http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}

// 解析表单中的整数值
func parseIntFormValue(r *http.Request, key string, defaultValue int) (int, error) {
	strValue := r.FormValue(key)
	if strValue == "" {
		return defaultValue, nil
	}

	intValue, err := strconv.Atoi(strValue)
	if err != nil {
		return defaultValue, err
	}

	return intValue, nil
}
