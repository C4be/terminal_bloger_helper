# Отчёт о состоянии проекта terminal-bloger-helper

Дата отчёта: 30 августа 2026 года.

## 1. Итоговый статус

Текущая стадия: **функционально полный beta / release candidate для личного
использования**.

Основные пользовательские сценарии реализованы, проект собирается, unit-тесты,
`go vet`, race detector и cross-build проходят. До публичного production-релиза
нужны end-to-end и визуальные проверки на машине с FFmpeg, native smoke tests
на Linux/Windows, выпуск versioned binaries и подпись артефактов.

## 2. Реализованный объём

### LLM-приложение

| Возможность | Статус | Комментарий |
|---|---|---|
| Offline через Ollama | Готово | Получение моделей, выбор, сохранение выбора |
| Online через Cloud.ru | Готово | OpenAI-compatible endpoint, API key/config/env |
| Проверка Cloud.ru key | Готово | Ошибка до начала генерации |
| Пять prompt-сценариев | Готово | Материалы встроены в бинарник |
| Уточняющие вопросы | Готово | Сценарий-зависимые поля, multiline input |
| Полноценный сценарий вместо нового prompt | Готово | Структурная проверка и один corrective retry |
| Сохранение результатов | Готово | Markdown в invocation directory |
| Маскирование ключа | Готово | Config summary не показывает secret |

### Web research

| Возможность | Статус | Комментарий |
|---|---|---|
| DuckDuckGo HTML search | Готово | Получение актуальных ссылок без отдельного API key |
| Обязательный поиск трендов для видео-углов | Готово | YouTube/Trends/Reddit/trend queries |
| Parsing предоставленных URL | Готово | Извлечение текста и source URL |
| SSRF-защита | Готово | Блокируются local/private destinations и redirects |
| robots.txt | Готово | Учитывается до чтения страницы |
| Ограничение размера/числа страниц | Готово | Защита памяти и контекста модели |
| Отображение этапов | Готово | Queries, найденные ссылки, parsing, final generation |

### Генератор видео печатания кода

| Возможность | Статус | Комментарий |
|---|---|---|
| `video` interactive wizard | Готово | Scan, table, selection/ranges, config, confirmation |
| `render-file` | Готово | Включая plain text для неизвестного расширения |
| `render-all` | Готово | Сохранение дерева, skip/overwrite/fail-fast |
| `list-files/themes/resolutions` | Готово | Диагностические команды |
| `validate` | Готово | Config, source, output, font, audio, FFmpeg |
| Unicode/tab timeline | Готово | Работа по runes, tab stops |
| Uniform/natural typing | Готово | Seed и punctuation pauses |
| Intro/typing/outro | Готово | Полный текст гарантирован к последнему typing frame |
| Dark/light theme | Готово | Цветовые схемы из исходного задания |
| Chroma syntax highlighting | Готово | Fallback на plain text |
| TTF/TTC | Готово | System font discovery и explicit path |
| Auto/fixed font size | Готово | Ограничения min/max |
| Cursor/line numbers/wrap/scrollbar | Готово | Вертикальная и горизонтальная прокрутка |
| Поток RGB24 → FFmpeg | Готово | Один процесс, без временных PNG |
| H.264/ProRes | Готово | Codec/quality mappings |
| Keyboard audio | Готово | MP3 встроен через `go:embed` |
| Audio loop/trim/fade/delay | Готово | Звук только в typing phase |
| Atomic MOV output | Готово | Старый output сохраняется при ошибке |
| Progress/speed/ETA/log | Готово | UTF-8 log по явному пути |

### Установка и удаление

| Возможность | Статус | Комментарий |
|---|---|---|
| macOS/Linux installer | Готово | User-level prefix, build metadata, manifest |
| macOS/Linux uninstaller | Готово | Config purge и явная очистка результатов |
| Windows installer | Готово | LocalAppData, user PATH, manifest |
| Windows uninstaller | Готово | PATH cleanup, purge и explicit output removal |
| Проверка зависимостей | Готово | `doctor`, установка только с подтверждением |
| Полное руководство | Готово | `docs/USER_GUIDE.md` |

## 3. Архитектурное состояние

Проект разделён на CLI, application layer и инфраструктурные пакеты:

```text
cmd/                    Cobra command tree
internal/app/           координация пользовательских workflow
internal/config/        Cloud.ru/Ollama config
internal/llm/           provider abstraction
internal/research/      search, URL extraction и parsing
internal/prompts/       catalog, composition и response validation
internal/output/        безопасное сохранение Markdown
internal/video/         config, scanner, timeline, renderer, FFmpeg, service
internal/deps/          platform dependency checks/install plans
internal/tui/           terminal input/output
assets/                 embedded keyboard MP3
materials/              embedded author prompts
scripts/                installers/uninstallers
docs/                   user guide и status report
```

Ключевые решения:

- Python и cgo не используются;
- FFmpeg получает кадры через stdin и не использует промежуточные PNG;
- static и working frame переиспользуются, весь ролик в RAM не хранится;
- external commands получают argument array без shell interpolation;
- config и output заменяются атомарно;
- generated Markdown содержит marker для безопасной выборочной очистки;
- MOV не удаляются автоматически без явно указанного output directory.

## 4. Проверки, выполненные к дате отчёта

Успешно выполнены:

```text
gofmt
go test ./...
go vet ./...
go test -race ./...
go build (macOS host)
GOOS=linux GOARCH=amd64 go build
GOOS=windows GOARCH=amd64 go build
```

Дополнительно проверено:

- `doctor` видит установленный Ollama и системный monospace font;
- при отсутствии FFmpeg приложение показывает конкретное предложение
  `brew install ffmpeg` и не запускает его без подтверждения;
- CLI help содержит video commands и compatibility flags;
- failed encoder test сохраняет старый MOV и удаляет temporary output;
- integration test корректно помечается `SKIP`, если FFmpeg отсутствует.

## 5. Что не было подтверждено на текущем host

На машине подготовки отчёта отсутствовали `ffmpeg` и `ffprobe`. Поэтому не был
создан и визуально просмотрен реальный итоговый MOV. Integration-тест написан:
после установки FFmpeg он создаёт 320×240 video+audio MOV и проверяет streams,
FPS, dimensions и duration через ffprobe.

Также cross-build подтверждает компиляцию, но не заменяет native runtime tests
на Windows и Linux.

## 6. Известные ограничения

### Функциональные

1. DuckDuckGo HTML и обычный HTML parser не видят часть JavaScript-only данных.
2. Google Trends, YouTube и социальные сети могут скрывать точные метрики без
   официальных API или authentication.
3. Качество и соблюдение формата зависят от выбранной LLM. Маленькая coder-модель
   остаётся плохим выбором для длинного творческого сценария.
4. Full HD/2K, 90 FPS и длинный source создают значительную CPU-нагрузку.
5. Приложение не ведёт глобальный индекс всех MOV/log paths. Деинсталлятор
   удаляет их только по явно указанному пути.

### Release engineering

1. Нет CI workflow для нескольких OS.
2. Нет опубликованных release archives/checksums.
3. Нет macOS notarization, Windows Authenticode и package-manager packages.
4. Install scripts собирают из локального checkout, а не скачивают versioned
   release artifact.
5. Нет automatic self-update.

### Тестирование

1. Нужен реальный visual QA dark/light, horizontal/vertical, scroll/wrap.
2. Желательны golden-frame tests для renderer.
3. Нужны native smoke tests installers/uninstallers на macOS, Linux и Windows.
4. Нужен benchmark длинных source и 2K rendering.
5. Нужен controlled integration test Cloud.ru на отдельном test account.

## 7. Риски

| Риск | Влияние | Текущее снижение риска |
|---|---|---|
| FFmpeg build без libx264/prores | Рендер не запустится | Предметный stderr и validate |
| Site blocks/parser restrictions | Меньше source data | Явные ошибки и несколько запросов |
| Слабая local model | Короткий/неверный ответ | Warning и corrective retry |
| Очень тяжёлый render | Долгое выполнение | Preview quality, custom size/FPS |
| Удаление пользовательского output | Потеря данных | Только explicit path + confirmation |
| API key в config | Локальная утечка | Permission 0600 и environment option |

## 8. Рекомендованный план до публичного релиза

### P0 — release blocking

1. Установить FFmpeg на чистом macOS host.
2. Выполнить integration test и создать реальные ролики:
   - H.264 с аудио;
   - muted H.264;
   - ProRes;
   - vertical dark/light;
   - длинный source со scroll/wrap.
3. Просмотреть video/audio sync, final frame, fades, cursor и цвета.
4. Выполнить installers/uninstallers в disposable user environments.
5. Исправить найденные platform/runtime differences.

### P1 — первый публичный релиз

1. Добавить CI для `test`, `vet`, `race`, Linux/Windows/macOS build.
2. Выпустить tagged version, archives и SHA-256 checksums.
3. Добавить release notes и compatibility matrix.
4. Проверить работу с актуальными Ollama/Cloud.ru endpoints.
5. Подписать Windows binary и notarize macOS binary при необходимости.

### P2 — развитие

1. Golden-frame suite и renderer benchmarks.
2. Опциональный artifact registry для удобной полной очистки output.
3. Official YouTube/Trends integrations при наличии API keys.
4. Дополнительные темы, fonts и template profiles.
5. Package-manager distribution: Homebrew tap, deb/rpm, WinGet manifest.

## 9. Критерий готовности для личного использования

Проект можно использовать после установки зависимостей и выполнения:

```bash
terminal-bloger-helper doctor
terminal-bloger-helper config init
terminal-bloger-helper video validate <source-file>
```

Для LLM-функций текущая реализация готова к обычному использованию. Для video
рекомендуется сначала сделать короткий preview 640×360, затем переходить к
финальному Full HD/2K render.

## 10. Вывод

Проект вышел из стадии прототипа: есть разделение ответственности, безопасная
работа с config/output, тестируемая бизнес-логика, user documentation и
platform installers. Текущий главный незакрытый пункт — не разработка базовой
функции, а release validation: реальный FFmpeg render, visual/audio QA и native
проверка установщиков на всех заявленных OS.
