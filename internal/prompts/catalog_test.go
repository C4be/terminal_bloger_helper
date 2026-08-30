package prompts

import (
	"strings"
	"testing"
)

func TestCatalogTemplatesAreEmbedded(t *testing.T) {
	t.Parallel()

	for _, template := range Catalog() {
		template := template
		t.Run(template.ID, func(t *testing.T) {
			t.Parallel()

			answers := make([]Answer, 0, len(template.Questions))
			for _, question := range template.Questions {
				answers = append(answers, Answer{Question: question, Value: "тестовое значение"})
			}

			result, err := Compose(template, answers, "")
			if err != nil {
				t.Fatalf("compose prompt: %v", err)
			}
			if !strings.Contains(result, "тестовое значение") {
				t.Fatal("composed prompt does not contain collected answers")
			}
			for _, question := range template.Questions {
				if question.Placeholder != "" && strings.Contains(result, question.Placeholder) {
					t.Errorf("placeholder %q was not replaced", question.Placeholder)
				}
			}
			if template.MaxOutputTokens <= 0 {
				t.Error("template has no output-token budget")
			}
			if !strings.Contains(result, "# КОМАНДА НА ВЫПОЛНЕНИЕ") || !strings.HasSuffix(result, "Начни сразу с готового результата в требуемом формате.") {
				t.Error("composed prompt does not end with the execution command")
			}
		})
	}
}

func TestComposePlacesResearchBeforeMainTask(t *testing.T) {
	t.Parallel()

	template := Catalog()[3]
	answers := []Answer{{Question: template.Questions[0], Value: "Go web development"}}
	result, err := Compose(template, answers, "SOURCE-MARKER")
	if err != nil {
		t.Fatalf("compose prompt: %v", err)
	}
	researchIndex := strings.Index(result, "SOURCE-MARKER")
	mainTaskIndex := strings.Index(result, "# ОСНОВНОЕ ЗАДАНИЕ")
	commandIndex := strings.Index(result, "# КОМАНДА НА ВЫПОЛНЕНИЕ")
	if researchIndex < 0 || !(researchIndex < mainTaskIndex && mainTaskIndex < commandIndex) {
		t.Errorf("unexpected prompt section order: research=%d main=%d command=%d", researchIndex, mainTaskIndex, commandIndex)
	}
	if !strings.Contains(result[commandIndex:], "полноценный готовый текст") {
		t.Error("final command does not demand a complete script")
	}
}

func TestVideoAnglesCollectContextAndBuildTrendQueries(t *testing.T) {
	t.Parallel()

	template := Catalog()[0]
	if len(template.Questions) < 8 {
		t.Fatalf("video-angle questions = %d, want at least 8", len(template.Questions))
	}
	answers := []Answer{
		{Question: template.Questions[0], Value: "Go backend"},
		{Question: template.Questions[1], Value: "микросервисы и производительность"},
	}
	queries := BuildResearchQueries(template, answers, 2026)
	if len(queries) < 4 {
		t.Fatalf("research queries = %d, want at least 4", len(queries))
	}
	joined := strings.Join(queries, "\n")
	for _, expected := range []string{"Go backend", "2026", "youtube.com", "trends.google.com"} {
		if !strings.Contains(strings.ToLower(joined), strings.ToLower(expected)) {
			t.Errorf("queries do not contain %q: %s", expected, joined)
		}
	}
}
