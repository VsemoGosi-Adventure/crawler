package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/VsemoGosi-Adventure/crawler/internal/dto"
)

type categoryFixture []dto.CrawledEventMessage

func (categoryFixture) Name() string { return "fixture" }
func (f categoryFixture) FetchEvents(context.Context) ([]dto.CrawledEventMessage, error) {
	return f, nil
}

func TestCategoriesPreferSourceAndValidateModelOutput(t *testing.T) {
	calls := make(chan struct{}, 4)
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls <- struct{}{}
		label := "Кино"
		if len(calls) > 1 {
			label = "вне справочника"
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, label)
	}))
	defer model.Close()

	source := categoryFixture{
		{Title: "Тег источника", Tags: []string{"Настольные игры", "category:Кино"}},
		{Title: "Пустой тег"},
		{Title: "Неоднозначное событие"},
	}
	result, err := WithCategories(source, model.URL, "test-model").FetchEvents(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	expected := [][]string{{"Настольные игры", "category:Настолки"}, {"category:Кино"}, {"category:Без категории"}}
	for i := range result {
		if !slices.Equal(result[i].Tags, expected[i]) {
			t.Errorf("event %d: tags = %v, want %v", i, result[i].Tags, expected[i])
		}
	}
	if len(calls) != 2 {
		t.Errorf("model requests = %d, want two", len(calls))
	}
}
