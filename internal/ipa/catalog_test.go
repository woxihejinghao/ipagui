package ipa

import (
	"reflect"
	"testing"
)

// 历史版本列表要「最新在最上面」：上游按从旧到新返回，这里只翻顺序、不改内容。
func TestNewestFirst(t *testing.T) {
	cases := []struct {
		name     string
		input    []string
		expected []string
	}{
		{name: "升序翻成降序", input: []string{"1000", "1001", "1002"}, expected: []string{"1002", "1001", "1000"}},
		{name: "单个版本", input: []string{"1000"}, expected: []string{"1000"}},
		{name: "空列表返回空切片而不是 nil", input: nil, expected: []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := append([]string(nil), tc.input...)
			got := newestFirst(tc.input)

			if !reflect.DeepEqual(got, tc.expected) {
				t.Fatalf("newestFirst(%v) = %v，期望 %v", tc.input, got, tc.expected)
			}

			// 必须是副本：翻转不能改到调用方的切片。
			if len(tc.input) > 0 && !reflect.DeepEqual(tc.input, input) {
				t.Fatalf("原始切片被修改了：%v -> %v", input, tc.input)
			}
		})
	}
}