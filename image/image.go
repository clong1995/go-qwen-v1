package image

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	conf "github.com/clong1995/go-qwen-v1/config"
	"github.com/pkg/errors"
)

// Generate 生成图片
// size 1024x1024
func Generate(model, workspace, apiKey, prompt, negativePrompt string, n int64, size string, image []string, promptExtend bool) ([]string, error) {
	if len(prompt) < 1 {
		return []string{}, errors.New("提示词必填")
	}
	if n < 1 {
		return []string{}, errors.New("生成图片数量必填")
	}
	if n > 6 {
		return []string{}, errors.New("生成图片数量最多6张")
	}

	if len(size) < 3 {
		return []string{}, errors.New("size格式为1024x1024")
	}
	if len(image) > 3 {
		return []string{}, errors.New("参考图最多3张")
	}

	var m string
	if model != "" {
		m = model
	} else {
		m = conf.ImageModel
	}
	var w string
	if workspace != "" {
		w = workspace
	} else {
		w = conf.WorkspaceId
	}
	var a string
	if apiKey != "" {
		a = apiKey
	} else {
		a = conf.ApiKey
	}

	url := fmt.Sprintf("https://%s.cn-beijing.maas.aliyuncs.com/compatible-mode/v1/images/generations", w)

	imageLen := min(3, len(image))
	reference := image[:imageLen]

	// 构造请求体
	reqBody := generateRequest{
		Model:          m,
		Prompt:         prompt,
		NegativePrompt: negativePrompt,
		Size:           size,
		N:              n,
		Image:          reference,
		PromptExtend:   promptExtend,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return []string{}, errors.WithStack(err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return []string{}, errors.WithStack(err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+a)

	resp, err := httpClient.Do(req)
	if err != nil {
		return []string{}, errors.WithStack(err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return []string{}, errors.WithStack(err)
	}

	if resp.StatusCode != http.StatusOK {
		return []string{}, errors.Errorf("%d:%s", resp.StatusCode, string(body))
	}

	var imgResp generateResponse
	if err = json.Unmarshal(body, &imgResp); err != nil {
		return []string{}, errors.WithStack(err)
	}

	if len(imgResp.Error.Message) > 0 {
		return []string{}, errors.New(imgResp.Error.Message)
	}

	images := make([]string, len(imgResp.Data))
	for i, v := range imgResp.Data {
		images[i] = v.Url
	}

	if len(images) == 0 {
		return []string{}, errors.New("结果为空")
	}

	return images, nil
}

var httpClient = &http.Client{}

type generateRequest struct {
	Model          string   `json:"model"`
	Prompt         string   `json:"prompt"`
	NegativePrompt string   `json:"negative_prompt,omitempty"`
	Size           string   `json:"size"`
	N              int64    `json:"n"`
	Image          []string `json:"image,omitempty"`
	PromptExtend   bool     `json:"prompt_extend"`
}

type generateResponse struct {
	Data []struct {
		Url string `json:"url"`
	} `json:"data"`
	Error generateError `json:"error"`
}

type generateError struct {
	Message string `json:"message"`
}

// GenerateAsync 异步生成图片
// size 1024x1024
func GenerateAsync(model, workspace, apiKey, prompt, negativePrompt string, n int64, size string, image []string, promptExtend bool) (string, error) {
	if len(prompt) < 1 {
		return "", errors.New("提示词必填")
	}
	if n < 1 {
		return "", errors.New("生成图片数量必填")
	}
	if n > 6 {
		return "", errors.New("生成图片数量最多6张")
	}
	if len(size) < 3 {
		return "", errors.New("size格式为1024x1024")
	}

	if len(image) > 3 {
		return "", errors.New("参考图最多3张")
	}

	var m string
	if model != "" {
		m = model
	} else {
		m = conf.ImageModel
	}
	var w string
	if workspace != "" {
		w = workspace
	} else {
		w = conf.WorkspaceId
	}
	var a string
	if apiKey != "" {
		a = apiKey
	} else {
		a = conf.ApiKey
	}

	url := fmt.Sprintf("https://%s.cn-beijing.maas.aliyuncs.com/api/v1/services/aigc/image-generation/generation", w)

	//统一所有的尺寸输入,异步方式需要*号
	size = strings.ReplaceAll(size, "x", "*")

	// 构造请求体
	// 构造请求体
	reqBody := generateAsyncRequest{
		Model: m,
		Input: generateAsyncInput{
			Messages: []generateAsyncMessages{
				{
					Role:    "user",
					Content: []generateAsyncContent{},
				},
			},
		},
		Parameters: generateAsyncParameters{
			NegativePrompt: negativePrompt,
			Size:           size,
			N:              n,
			PromptExtend:   promptExtend,
		},
	}

	imageLen := min(3, len(image))
	reference := image[:imageLen]

	//参考图
	for _, v := range reference {
		reqBody.Input.Messages[0].Content = append(reqBody.Input.Messages[0].Content, generateAsyncContent{Image: v})
	}

	//提示词
	reqBody.Input.Messages[0].Content = append(reqBody.Input.Messages[0].Content, generateAsyncContent{Text: prompt})

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", errors.WithStack(err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", errors.WithStack(err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+a)
	req.Header.Set("X-DashScope-Async", "enable")

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", errors.WithStack(err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", errors.WithStack(err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", errors.Errorf("%d:%s", resp.StatusCode, string(body))
	}

	var imgResp generateAsyncResponse
	if err = json.Unmarshal(body, &imgResp); err != nil {
		return "", errors.WithStack(err)
	}

	if len(imgResp.Code) > 0 {
		return "", errors.New(imgResp.Message)
	}

	if imgResp.Output.TaskStatus == "PENDING" ||
		imgResp.Output.TaskStatus == "RUNNING" ||
		imgResp.Output.TaskStatus == "SUCCEEDED" {
		return imgResp.Output.TaskId, nil
	}
	// PENDING：任务排队中
	// RUNNING：任务处理中
	// SUCCEEDED：任务执行成功

	// FAILED：任务执行失败
	// CANCELED：任务已取消
	// UNKNOWN：任务不存在或状态未知
	return "", errors.New(imgResp.Output.TaskStatus)
}

type generateAsyncRequest struct {
	Model      string                  `json:"model"`
	Input      generateAsyncInput      `json:"input"`
	Parameters generateAsyncParameters `json:"parameters"`
}

type generateAsyncInput struct {
	Messages []generateAsyncMessages `json:"messages"`
}

type generateAsyncMessages struct {
	Role    string                 `json:"role"`
	Content []generateAsyncContent `json:"content"`
}

type generateAsyncContent struct {
	Text  string `json:"text,omitempty"`
	Image string `json:"image,omitempty"`
}

type generateAsyncParameters struct {
	NegativePrompt string `json:"negative_prompt,omitempty"`
	Size           string `json:"size,omitempty"`
	N              int64  `json:"n,omitempty"`
	PromptExtend   bool   `json:"prompt_extend"`
}

type generateAsyncResponse struct {
	Output struct {
		TaskStatus string `json:"task_status"`
		TaskId     string `json:"task_id"`
	} `json:"output"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// GenerateAsyncResult 获取结果
func GenerateAsyncResult(workspace, apiKey, taskId string) ([]string, error) {
	if len(taskId) < 1 {
		return []string{}, errors.New("任务id为空")
	}

	var w string
	if workspace != "" {
		w = workspace
	} else {
		w = conf.WorkspaceId
	}
	var a string
	if apiKey != "" {
		a = apiKey
	} else {
		a = conf.ApiKey
	}

	url := fmt.Sprintf("https://%s.cn-beijing.maas.aliyuncs.com/api/v1/tasks/%s", w, taskId)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return []string{}, errors.WithStack(err)
	}

	req.Header.Set("Authorization", "Bearer "+a)

	resp, err := httpClient.Do(req)
	if err != nil {
		return []string{}, errors.WithStack(err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return []string{}, errors.WithStack(err)
	}

	if resp.StatusCode != http.StatusOK {
		return []string{}, errors.Errorf("%d:%s", resp.StatusCode, string(body))
	}

	var imgResp generateAsyncResultResponse
	if err = json.Unmarshal(body, &imgResp); err != nil {
		return []string{}, errors.WithStack(err)
	}

	if len(imgResp.Output.Code) > 0 {
		return []string{}, errors.New(imgResp.Output.Message)
	}

	if imgResp.Output.TaskStatus == "FAILED" ||
		imgResp.Output.TaskStatus == "CANCELED" ||
		imgResp.Output.TaskStatus == "UNKNOWN" {
		return []string{}, errors.New(imgResp.Output.TaskStatus)
	}

	images := make([]string, 0)
	for _, v := range imgResp.Output.Choices {
		for _, v1 := range v.Message.Content {
			images = append(images, v1.Image)
		}
	}

	return images, nil
}

type generateAsyncResultResponse struct {
	Output struct {
		TaskStatus string `json:"task_status"`
		TaskId     string `json:"task_id"`
		Choices    []struct {
			Message struct {
				Content []struct {
					Image string `json:"image"`
				} `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"output"`
}
