package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConvertKanjiNumbersToArabicNumbers(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		// 位取り表記（十・百・千の位を使う伝統的な表記）
		{
			name:     "一桁の数字",
			input:    "三",
			expected: "3",
		},
		{
			name:     "十の位",
			input:    "二十",
			expected: "20",
		},
		{
			name:     "十の位+一の位",
			input:    "十五",
			expected: "15",
		},
		{
			name:     "百の位+十の位+一の位",
			input:    "二百十五",
			expected: "215",
		},
		{
			name:     "百単体",
			input:    "百",
			expected: "100",
		},
		{
			name:     "千の位を含む数字",
			input:    "千二百三十四",
			expected: "1234",
		},
		{
			name:     "百四十五",
			input:    "百四十五",
			expected: "145",
		},
		{
			name:     "七百二十四",
			input:    "七百二十四",
			expected: "724",
		},

		// 桁並び表記（〇を使って各桁を順に並べる表記）
		{
			name:     "桁並び表記で〇を含む",
			input:    "二〇五",
			expected: "205",
		},
		{
			name:     "桁並び表記で〇が複数",
			input:    "一〇〇三",
			expected: "1003",
		},

		// 文脈を含む変換
		{
			name:     "条文番号のの区切り",
			input:    "二百十五の三",
			expected: "215の3",
		},
		{
			name:     "第X条の形式",
			input:    "第百四十五条",
			expected: "第145条",
		},
		{
			name:     "第X条のY",
			input:    "第七百二十四条の二",
			expected: "第724条の2",
		},
		{
			name:     "編・章を含む",
			input:    "第一編第二章",
			expected: "第1編第2章",
		},

		// 変換不要なケース
		{
			name:     "漢数字を含まない文字列",
			input:    "民法",
			expected: "民法",
		},
		{
			name:     "空文字列",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := ConvertKanjiNumbersToArabicNumbers(tt.input)
			assert.Equal(t, tt.expected, actual)
		})
	}
}
