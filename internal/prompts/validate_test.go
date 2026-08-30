package prompts

import (
	"strings"
	"testing"
)

func TestValidateResponseRejectsObservedFailures(t *testing.T) {
	t.Parallel()

	catalog := Catalog()
	if err := ValidateResponse(catalog[0], "### №1 — YouTube\nКороткий ответ"); err == nil {
		t.Error("incomplete video-angle response unexpectedly passed")
	}
	if err := ValidateResponse(catalog[3], "# ПРОВЕРЕННЫЕ МАТЕРИАЛЫ ИЗ ВЕБ-ИССЛЕДОВАНИЯ\nURL: example.com"); err == nil {
		t.Error("research echo unexpectedly passed as a short-video script")
	}
}

func TestValidateResponseAcceptsStructurallyCompleteShortScript(t *testing.T) {
	t.Parallel()

	content := `Название ролика: Go web
Главная мысль: простой сервер можно собрать быстро
Ссылки на материалы: не предоставлены
Фразы:
| Время | Фраза, которую сказать | Эмоция / подача |
| 0–3 | Текст | уверенно |
` + strings.Repeat("Полноценная реплика для сценария. ", 20)
	if err := ValidateResponse(Catalog()[3], content); err != nil {
		t.Fatalf("complete response rejected: %v", err)
	}
}
