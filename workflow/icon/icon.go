package icon

import (
	"math/rand/v2"

	"github.com/clong1995/go-qwen-v1/image"
	"github.com/clong1995/go-qwen-v1/text"
)

func Generate(model, workspace, apiKey, prompt string, promptExtend bool) (string, error) {
	bgColor := backgroundColor()
	//提取关键词
	s, _, err := text.Generate(
		`阅读文本，构思并输出一个符合 iconfont 平台规范的图标设计的详细视觉描述，面性，极简，单一尺寸，
明亮鲜艳的`+bgColor+`色完全填充背景，背景形状为直角矩形，直接输出结果。
内容:
“`+prompt+`”`,
		"", false)
	if err != nil {
		return "", err
	}

	//生成图片
	generate, err := image.Generate(model, workspace, apiKey, s, "", 1, "521x512", []string{}, promptExtend)
	if err != nil {
		return "", err
	}
	return generate[0], err
}

func backgroundColor() string {
	bgColor := []string{
		"红", "橙", "黄", "绿", "蓝", "紫", "粉", "棕",
	}
	index := rand.IntN(len(bgColor))
	return bgColor[index]
}
