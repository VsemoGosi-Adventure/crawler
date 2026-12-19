package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/VsemoGosi-Adventure/crawler/internal/dto"
)

var categories = []struct {
	name string
	tags []string
}{
	{"Кофе", []string{"кофе", "кофейня", "coffee"}},
	{"Настолки", []string{"настольные игры", "настолки", "board games"}},
	{"Прогулки", []string{"прогулки", "экскурсии", "walking", "tours"}},
	{"Спорт", []string{"спорт", "фитнес", "sports", "fitness"}},
	{"Музыка", []string{"музыка", "концерты", "music", "concerts"}},
	{"Кино", []string{"кино", "кинопоказ", "cinema", "film"}},
	{"Книги", []string{"книги", "литература", "books", "literature"}},
	{"Выставки", []string{"выставки", "выставка", "exhibitions"}},
}

type categorizedProvider struct {
	EventProvider
	endpoint string
	model    string
	http     *http.Client
}

func WithCategories(source EventProvider, endpoint, model string) EventProvider {
	return &categorizedProvider{EventProvider: source, endpoint: endpoint, model: model,
		http: &http.Client{Timeout: 4 * time.Second}}
}

func (p *categorizedProvider) FetchEvents(ctx context.Context) ([]dto.CrawledEventMessage, error) {
	events, err := p.EventProvider.FetchEvents(ctx)
	if err != nil {
		return nil, err
	}
	modelBudget := 8
	modelAvailable := p.endpoint != "" && p.model != ""
	for index := range events {
		event := &events[index]
		label := categoryForTags(event.Tags)
		if label == "" && modelAvailable && modelBudget > 0 && ctx.Err() == nil {
			modelBudget--
			label, err = p.classify(ctx, *event)
			if err != nil {
				modelAvailable = false
			}
		}
		if label == "" {
			label = "Без категории"
		}
		tags := event.Tags[:0]
		for _, tag := range event.Tags {
			if !strings.HasPrefix(tag, "category:") {
				tags = append(tags, tag)
			}
		}
		event.Tags = append(tags, "category:"+label)
	}
	return events, nil
}

func categoryForTags(tags []string) string {
	for _, tag := range tags {
		normalized := strings.ToLower(strings.Join(strings.FieldsFunc(tag, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsNumber(r)
		}), " "))
		for _, category := range categories {
			for _, alias := range category.tags {
				if normalized == alias {
					return category.name
				}
			}
		}
	}
	return ""
}

func (p *categorizedProvider) classify(ctx context.Context, event dto.CrawledEventMessage) (string, error) {
	choices := []string{"Без категории"}
	for _, category := range categories {
		choices = append(choices, category.name)
	}
	description := []rune(event.Description)
	if len(description) > 800 {
		description = description[:800]
	}
	input := map[string]any{
		"model": p.model, "temperature": 0, "max_tokens": 40,
		"messages": []map[string]string{
			{"role": "system", "content": "Выбери одну категорию из списка. Верни только название. Если неясно, верни Без категории. Список: " + strings.Join(choices, ", ")},
			{"role": "user", "content": event.Title + "\n" + string(description)},
		},
	}
	body, err := json.Marshal(input)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := p.http.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", errors.New("category model unavailable")
	}
	var output struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 64*1024)).Decode(&output); err != nil {
		return "", err
	}
	if len(output.Choices) == 0 {
		return "", nil
	}
	label := strings.TrimSpace(output.Choices[0].Message.Content)
	for _, choice := range choices {
		if strings.EqualFold(label, choice) {
			return choice, nil
		}
	}
	return "", nil
}
