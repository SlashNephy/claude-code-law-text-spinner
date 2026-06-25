package domain

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
)

type EGovLawData struct {
	LawFullText *struct {
		Law *struct {
			LawBody *struct {
				LawTitle      string `json:"LawTitle"`
				MainProvision *struct {
					Part    []*LawPart    `json:"Part"`
					Chapter []*LawChapter `json:"Chapter"`
					Article []*LawArticle `json:"Article"`
				} `json:"MainProvision"`
			} `json:"LawBody"`
		} `json:"Law"`
	} `json:"law_full_text"`
}

type LawPart struct {
	Chapter []*LawChapter `json:"Chapter"`
}

type LawChapter struct {
	Article []*LawArticle `json:"Article"`
}

type LawArticle struct {
	ArticleCaption *string `json:"ArticleCaption"`
	ArticleTitle   string  `json:"ArticleTitle"`
	Paragraph      []*struct {
		Num               string `json:"Num"`
		ParagraphSentence *struct {
			Sentence []string `json:"Sentence"`
		} `json:"ParagraphSentence"`
		Item []*struct {
			ItemTitle    string `json:"ItemTitle"`
			ItemSentence *struct {
				Sentence []string `json:"Sentence"`
			} `json:"ItemSentence"`
		}
	} `json:"Paragraph"`
}

func FetchEGovLawData(ctx context.Context, id string) (*EGovLawData, error) {
	url := "https://laws.e-gov.go.jp/api/2/law_data/" + id + "?json_format=light"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	var lawData EGovLawData
	if err = json.NewDecoder(response.Body).Decode(&lawData); err != nil {
		return nil, err
	}
	return &lawData, nil
}

var rubyPattern = regexp.MustCompile("<Ruby>(.+?)<Rt>.+</Rt></Ruby>")

func StripEGovLawDataRubyTags(text string) string {
	return rubyPattern.ReplaceAllString(text, "$1")
}
