package prompts

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ValidateResponse checks structural requirements that can be verified without
// judging the creative content itself.
func ValidateResponse(template Template, content string) error {
	content = strings.TrimSpace(content)
	if content == "" {
		return fmt.Errorf("модель вернула пустой ответ")
	}

	minimum := 400
	required := []string{}
	switch template.ID {
	case "video-angles":
		minimum = 2_500
		required = []string{"№1", "№2", "№3", "№4", "№5", "Что я бы снял первым"}
	case "thumbnail-prompt":
		minimum = 500
	case "long-video-script":
		minimum = 2_500
		required = []string{"ЧАСТЬ 1", "ЧАСТЬ 2", "ЧАСТЬ 3", "ПОЛНЫЙ СЦЕНАРИЙ"}
	case "short-video-script":
		minimum = 500
		required = []string{"Название ролика:", "Главная мысль:", "Фразы:", "|"}
	case "algorithm-short-script":
		minimum = 500
		required = []string{"Название ролика:", "Алгоритмический паттерн:", "Сложность:", "Фразы:", "|"}
	}

	if utf8.RuneCountInString(content) < minimum {
		return fmt.Errorf("ответ слишком короткий: %d символов, требуется не менее %d", utf8.RuneCountInString(content), minimum)
	}
	var missing []string
	for _, marker := range required {
		if !strings.Contains(strings.ToLower(content), strings.ToLower(marker)) {
			missing = append(missing, marker)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("отсутствуют обязательные элементы: %s", strings.Join(missing, ", "))
	}

	return nil
}

// RetryInstruction appends a concrete correction without including the bad
// response and consuming more context.
func RetryInstruction(validationError error) string {
	return fmt.Sprintf(`

---

# ОБЯЗАТЕЛЬНАЯ КОРРЕКЦИЯ

Предыдущая попытка не прошла автоматическую проверку: %s.
Сгенерируй результат заново и полностью. Не обсуждай ошибку проверки, не возвращай промпт или источники вместо результата. Соблюди все обязательные разделы и не обрывай ответ.`, validationError)
}
