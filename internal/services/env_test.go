package services

import "testing"

// TestConfirmAccepted 覆盖各平台 MessageDialog 的返回值。
//
// Windows 的 MessageBox 无视自定义按钮，固定返回 "Yes"/"No"；只认「确定」会让
// 确认框在 Windows 上恒为 false，破坏「移除记录」这类操作。
func TestConfirmAccepted(t *testing.T) {
	buttons := []string{"确定", "取消"}

	cases := []struct {
		selection string
		want      bool
	}{
		{"确定", true},  // macOS / Linux
		{"Yes", true}, // Windows
		{"Ok", true},  // OK 型对话框
		{"取消", false}, // macOS / Linux
		{"No", false}, // Windows
		{"Cancel", false},
		{"", false},
	}

	for _, tc := range cases {
		if got := confirmAccepted(tc.selection, buttons); got != tc.want {
			t.Errorf("confirmAccepted(%q) = %v, 期望 %v", tc.selection, got, tc.want)
		}
	}
}
