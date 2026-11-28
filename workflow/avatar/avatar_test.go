package avatar

import "testing"

func TestGenerate(t *testing.T) {
	type args struct {
		prompt string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "icon",
			args: args{
				prompt: "可爱的兔子",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Generate(tt.args.prompt)
			if (err != nil) != tt.wantErr {
				t.Errorf("Generate() error = %+v, wantErr %v", err, tt.wantErr)
				return
			}

			t.Logf("Generate() got = %v", got)

		})
	}
}
