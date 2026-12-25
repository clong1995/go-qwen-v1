package avatar

import (
	"github.com/clong1995/go-qwen-v1/image"
	"github.com/clong1995/go-qwen-v1/text"
)

func Generate(model, workspace, apiKey, prompt string, promptExtend bool) (string, error) {
	//提取关键词
	s, _, err := text.Generate(
		`阅读文本，构思并输出一个高质量的头像，直接输出结果。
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
