package usecase

import (
	"errors"
	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html/charset"
	"mono/dto"
	"net/http"
	"strings"
)

// --- u.GetData: получает первую строку таблицы ---
func GetData() (dto.GetData, error) {
	URL := "https://acmp.ru/index.asp?main=status"
	r, err := http.Get(URL)
	if err != nil {
		return dto.GetData{}, err
	}
	defer r.Body.Close()

	if r.StatusCode != 200 {
		return dto.GetData{}, errors.New("failed to load page: " + r.Status)
	}

	utf8Reader, err := charset.NewReader(r.Body, r.Header.Get("Content-Type"))
	if err != nil {
		return dto.GetData{}, err
	}

	doc, err := goquery.NewDocumentFromReader(utf8Reader)
	if err != nil {
		return dto.GetData{}, err
	}

	var row dto.GetData
	found := false

	doc.Find("table tr").EachWithBreak(func(i int, s *goquery.Selection) bool {
		cells := s.Find("td")
		if cells.Length() == 9 { // ожидаем 9 колонок
			row = dto.GetData{
				ID:       clean(cells.Eq(0).Text()),
				Date:     clean(cells.Eq(1).Text()),
				Author:   clean(cells.Eq(2).Text()),
				Task:     clean(cells.Eq(3).Text()),
				Language: clean(cells.Eq(4).Text()),
				Result:   clean(cells.Eq(5).Text()),
				Test:     clean(cells.Eq(6).Text()),
				Time:     clean(cells.Eq(7).Text()),
				Memory:   clean(cells.Eq(8).Text()),
			}
			found = true
			return false // break
		}
		return true // continue
	})

	if !found {
		return dto.GetData{}, errors.New("no valid table row found")
	}

	return row, nil
}

// --- clean строки ---
func clean(s string) string {
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = strings.TrimSpace(s)
	return s
}
