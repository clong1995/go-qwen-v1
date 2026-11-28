package text

import (
	"testing"
)

func TestSendMessage(t *testing.T) {
	type args struct {
		thinking bool
	}
	tests := []struct {
		name              string
		args              args
		wantReply         string
		wantNewResponseID string
		wantErr           bool
	}{
		{
			name: "Generate",
			args: args{
				thinking: false,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var previousID string

			// 第一轮对话
			userInput1 := "我家的多肉植物叶子变黄了，怎么办？"
			reply, id, err := Generate(userInput1, previousID, tt.args.thinking)
			if err != nil {
				t.Errorf("%+v", err)
				return
			}
			previousID = id
			t.Logf("用户: %s\n", userInput1)
			t.Logf("助手: %s\n", reply)
			t.Logf("previousID: %s\n", previousID)

			// 第二轮对话（延续上下文）
			userInput2 := "那我应该多久浇一次水呢？"
			if reply, id, err = Generate(userInput2, previousID, tt.args.thinking); err != nil {
				t.Errorf("%+v", err)
				return
			}
			previousID = id // 继续保存
			t.Logf("用户: %s\n", userInput2)
			t.Logf("助手: %s\n", reply)
			t.Logf("previousID: %s\n", previousID)
		})
	}
}
