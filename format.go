package main

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"claude-code-law-text-spinner/domain"
)

type DisplayFormat int

const (
	DisplayFormatFull         DisplayFormat = 1
	DisplayFormatSentence     DisplayFormat = 2
	DisplayFormatArticleTitle DisplayFormat = 3
)

func BuildVerbs(lawData *domain.EGovLawData, format DisplayFormat) []string {
	var verbs []string
	for _, part := range lawData.LawFullText.Law.LawBody.MainProvision.Part {
		for _, chapter := range part.Chapter {
			for _, article := range chapter.Article {
				for _, paragraph := range article.Paragraph {
					switch format {
					case DisplayFormatFull:
						for _, sentence := range paragraph.ParagraphSentence.Sentence {
							verbs = append(
								verbs,
								strings.TrimSpace(
									formatVerb(
										fmt.Sprintf(
											"%s ——— %s%s %s",
											sentence,
											lawData.LawFullText.Law.LawBody.LawTitle,
											article.ArticleTitle,
											article.ArticleCaption,
										),
									),
								),
							)
						}
					case DisplayFormatSentence:
						for _, sentence := range paragraph.ParagraphSentence.Sentence {
							verbs = append(verbs, formatVerb(sentence))
						}
					case DisplayFormatArticleTitle:
						if article.ArticleCaption == "" {
							continue
						}

						verbs = append(verbs, formatVerb(article.ArticleTitle+article.ArticleCaption))
					}
				}
			}
		}
	}
	return verbs
}

func formatVerb(s string) string {
	s = domain.StripEGovLawDataRubyTags(s)
	s = ConvertBracketsToHalfWidth(s)
	return ConvertKanjiNumbersToArabicNumbers(s)
}

var bracketReplacer = strings.NewReplacer(
	"（", "(",
	"）", ")",
)

func ConvertBracketsToHalfWidth(s string) string {
	return bracketReplacer.Replace(s)
}

// kanjiDigitMap は漢数字の一桁をアラビア数字にマッピングする
var kanjiDigitMap = map[rune]int{
	'〇': 0, '一': 1, '二': 2, '三': 3, '四': 4,
	'五': 5, '六': 6, '七': 7, '八': 8, '九': 9,
}

// kanjiPositionMap は漢数字の位（十・百・千・万）を数値にマッピングする
var kanjiPositionMap = map[rune]int{
	'十': 10, '百': 100, '千': 1000, '万': 10000,
}

// kanjiNumberPattern は連続する漢数字文字列にマッチする正規表現
var kanjiNumberPattern = regexp.MustCompile(`[一二三四五六七八九〇十百千万]+`)

// ConvertKanjiNumbersToArabicNumbers は条文に含まれる「二百十五の三」「二〇五」といった漢数字を「215の3」「205」と置換する。
func ConvertKanjiNumbersToArabicNumbers(s string) string {
	return kanjiNumberPattern.ReplaceAllStringFunc(s, convertKanjiToArabic)
}

// convertKanjiToArabic は漢数字の文字列をアラビア数字の文字列に変換する。
// 〇が含まれる場合は桁並び表記（二〇五→205）、それ以外は位取り表記（二百十五→215）として処理する。
func convertKanjiToArabic(s string) string {
	runes := []rune(s)

	// 〇が含まれていれば桁並び表記として処理する
	if slices.Contains(runes, '〇') {
		return convertSequentialKanji(runes)
	}

	return convertPositionalKanji(runes)
}

// convertSequentialKanji は桁並び表記の漢数字を変換する（例: 二〇五 → 205）
func convertSequentialKanji(runes []rune) string {
	var result strings.Builder
	for _, r := range runes {
		if d, ok := kanjiDigitMap[r]; ok {
			result.WriteString(strconv.Itoa(d))
		}
	}
	return result.String()
}

// convertPositionalKanji は位取り表記の漢数字を変換する（例: 二百十五 → 215）
func convertPositionalKanji(runes []rune) string {
	result := 0
	current := 0

	for _, r := range runes {
		if d, ok := kanjiDigitMap[r]; ok {
			current = d
		} else if p, ok := kanjiPositionMap[r]; ok {
			// 位の前に数字がない場合は1として扱う（十→10、百→100）
			if current == 0 {
				current = 1
			}
			result += current * p
			current = 0
		}
	}
	// 末尾に位が付かない一桁の数字を加算する
	result += current

	return strconv.Itoa(result)
}
