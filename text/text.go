package text

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	conf "github.com/clong1995/go-qwen-v1/config"
	"github.com/pkg/errors"
)

var httpClient = &http.Client{}

// Generate 发送一条消息
func Generate(input, previousResponseID string, thinking bool) (reply string, newResponseID string, err error) {
	if input == "" {
		return "", "", errors.New("input empty")
	}

	url := fmt.Sprintf("https://%s.cn-beijing.maas.aliyuncs.com/compatible-mode/v1/responses", conf.WorkspaceId)

	// 构造请求体
	reqBody := request{
		Model:              conf.TextModel,
		Input:              input,
		PreviousResponseID: previousResponseID, // 首轮传空字符串
		Tools:              []map[string]string{},
		EnableThinking:     false,
	}

	if thinking {
		reqBody.EnableThinking = true
		reqBody.Tools = []map[string]string{
			{"type": "web_search"},
			{"type": "web_extractor"},
			{"type": "code_interpreter"},
			{"type": "web_search_image"},
			{"type": "image_search"},
		}
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", "", errors.WithStack(err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", "", errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+conf.ApiKey)

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", "", errors.WithStack(err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", errors.WithStack(err)
	}

	// 检查 HTTP 状态码
	if resp.StatusCode != http.StatusOK {
		return "", "", errors.Errorf("%d:%s", resp.StatusCode, string(body))
	}

	// 解析响应
	var textResp response
	if err = json.Unmarshal(body, &textResp); err != nil {
		return "", "", errors.WithStack(err)
	}

	newResponseID = textResp.ID

	// 提取回复文本
	for _, v := range textResp.Output {
		if v.Type == "message" {
			for _, v1 := range v.Content {
				reply += v1.Text
			}
		}
	}

	return reply, newResponseID, nil
}

// ChatRequest 定义 Responses API 的请求体
type request struct {
	Model              string              `json:"model"`                          // 模型名称，如 qwen3.7-plus
	Input              string              `json:"input"`                          // 当前用户的输入
	PreviousResponseID string              `json:"previous_response_id,omitempty"` // 上一轮的 response_id（首轮为空）
	Tools              []map[string]string `json:"tools"`
	EnableThinking     bool                `json:"enable_thinking"`
}

// ChatResponse 定义 Responses API 的响应体（仅提取需要的字段）
type response struct {
	ID     string `json:"id"`
	Output []struct {
		Type    string `json:"type"` // "reasoning" 或 "message"
		Content []struct {
			Text string `json:"text"` // 最终回复文本（仅 message 类型有）
		} `json:"content,omitempty"`
		// 对于 reasoning 类型，会有 summary 字段，但我们不关心
	} `json:"output"`
}
