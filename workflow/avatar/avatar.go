package avatar

import (
	"github.com/clong1995/go-qwen-v1/image"
	"github.com/clong1995/go-qwen-v1/text"
	"github.com/clong1995/go-qwen-v1/tool"
)

func Generate(prompt string) (string, error) {
	//提取关键词
	s, _, err := text.Generate(
		`阅读文本，构思并输出一个高质量的人像摄影头像，直接输出结果。
内容:
“`+prompt+`”`,
		"你现在是一位专业的头像设计师。", "", tool.NoTool)
	if err != nil {
		return "", err
	}

	//生成图片
	generate, err := image.Generate(s, "", 1, "521x512", []string{})
	if err != nil {
		return "", err
	}
	return generate[0], err
}
