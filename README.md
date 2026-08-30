# terminal-bloger-helper

Терминальное Go-приложение для подготовки YouTube-контента с помощью LLM и
создания MOV-видео, в котором исходный код печатается в стилизованном редакторе
со звуком клавиатуры.
Пять авторских сценариев из `materials/` встроены в бинарник:

- поиск перспективных видео-углов;
- промпт для генерации обложки;
- сценарий большого видео;
- сценарий обычного короткого видео;
- сценарий короткого видео с алгоритмической задачей.

Приложение задаёт вопросы выбранного сценария, формирует итоговый промпт,
отправляет его модели и сохраняет ответ в Markdown-файл в той директории,
из которой была запущена команда.

## Документация

- [Полное руководство пользователя](docs/USER_GUIDE.md) — требования,
  установка, настройка, все рабочие сценарии, обновление и безопасное удаление.
- [Отчёт о состоянии проекта](docs/PROJECT_STATUS.md) — готовые функции,
  проверки, ограничения, риски и план до публичного релиза.
- [Пример video YAML](video.example.yaml).

## Быстрая установка

macOS/Linux из корня репозитория:

```bash
chmod +x scripts/install-unix.sh scripts/uninstall-unix.sh
./scripts/install-unix.sh
```

Windows PowerShell:

```powershell
Set-ExecutionPolicy -Scope Process Bypass
.\scripts\install-windows.ps1
```

Установщики собирают бинарник из текущего checkout, создают install manifest и
устанавливают самостоятельный деинсталлятор. Полная инструкция и нестандартные
install paths описаны в руководстве пользователя.

Удаление macOS/Linux:

```bash
terminal-bloger-helper-uninstall
```

Удаление Windows:

```powershell
& "$env:LOCALAPPDATA\Programs\terminal-bloger-helper\uninstall.ps1"
```

По умолчанию деинсталлятор сохраняет config и пользовательские результаты.
Очистка API key, созданных Markdown, MOV-каталога и logs включается отдельными
явными параметрами, чтобы не удалить пользовательские данные случайно.

## Режимы работы

По умолчанию используется локальный Ollama:

```bash
go run .
```

Приложение получает установленные модели через `GET /api/tags` и предлагает
выбрать модель перед каждым запуском. Embedding-модели исключаются из списка,
а для маленьких и coder-моделей показывается предупреждение: они часто плохо
следуют длинным творческим промптам. Выбранная модель запоминается в конфиге.
Перед запуском должен работать Ollama и должна быть установлена хотя бы одна
модель:

```bash
ollama serve
ollama pull qwen3:8b
```

Online-режим Cloud.ru включается явно:

```bash
go run . --online
```

Cloud.ru используется через OpenAI-совместимый endpoint
`https://foundation-models.api.cloud.ru/v1/chat/completions`. Перед началом
интерактивного сценария приложение проверяет наличие API-ключа и модели.

## Видео печатания кода

Самый простой интерактивный запуск:

```bash
go run . video
```

Сгенерировать видео из одного файла:

```bash
go run . video render-file ./main.go
```

По умолчанию результат будет создан в `./OUT/main.mov`, то есть относительно
директории, из которой запущена команда. Задать каталог явно:

```bash
go run . video render-file ./main.go --output-dir ./videos
```

Пакетно обработать дерево исходников с сохранением его структуры:

```bash
go run . video render-all --input-dir ./IN --output-dir ./OUT
```

Генератор:

- рисует VS Code-подобное окно, имя файла, номера строк, курсор и scrollbar;
- подсвечивает только уже набранный префикс через Chroma;
- корректно печатает Unicode и раскрывает табы до tab stop;
- поддерживает плавную прокрутку, перенос строк и natural typing;
- передаёт RGB24-кадры в FFmpeg через stdin без временных PNG;
- создаёт H.264 или ProRes в контейнере MOV;
- зацикливает звук, оставляя intro/outro без звука печати;
- сначала кодирует во временный файл и только затем атомарно публикует результат.

Звук `assets/keyboard.mp3` встроен в бинарник. Поэтому стандартный звук работает
и после переноса собранной программы в другой каталог. Свой файл можно указать
флагом `--sound`.

Быстрый вертикальный ролик с естественными паузами:

```bash
go run . video render-file ./main.go \
  --resolution vertical-full-hd \
  --duration 12 --intro 1 --outro 1 \
  --fps 60 --natural-typing
```

Отключить звук, курсор или декоративную рамку можно отдельными флагами:

```bash
go run . video render-file ./main.go --mute --no-cursor --no-window-frame
```

Совместимые с исходным сценарием имена `--keyboard-sound`,
`--keyboard-volume`, `--intro-duration`, `--outro-duration`,
`--uniform-typing` и отрицательные `--no-*` также поддерживаются. Прогресс
показывает текущий файл, готовые кадры, скорость, прошедшее и примерное
оставшееся время. `--log-file ./logs/video.log` дублирует сообщения в UTF-8,
а `--debug` печатает итоговую конфигурацию.

Все параметры можно хранить в строгом YAML. Пример находится в
`video.example.yaml`:

```bash
go run . video render-file ./main.go --config ./video.example.yaml
```

Неизвестные поля YAML считаются ошибкой. Явно переданные CLI-флаги имеют
приоритет над YAML, а YAML — над встроенными значениями. Для булевых значений
поддерживается явное отключение, например `--line-numbers=false`,
`--audio=false` или `--window-frame=false`.

Полезные команды:

```bash
go run . video list-files --input-dir ./IN
go run . video list-themes
go run . video list-resolutions
go run . video validate ./main.go
go run . video --help
```

## Проверка внешних утилит

Для offline-режима нужен Ollama, а для видео — `ffmpeg` и `ffprobe`. Перед
запуском соответствующей функции приложение проверяет именно необходимые ей
утилиты. Если зависимости нет и для платформы известен пакетный менеджер,
программа показывает точную команду и спрашивает разрешение перед установкой.
Без явного подтверждения никакой установщик не запускается.

Проверить всё сразу:

```bash
go run . doctor
```

Проверить и получить предложение установить отсутствующие утилиты:

```bash
go run . doctor --install
```

Поддержаны Homebrew на macOS, WinGet на Windows и распространённые Linux
package managers для FFmpeg. Если безопасная автоматическая установка
недоступна, программа выводит ссылку на официальный установщик.

### Решение частых проблем

- `FFmpeg is required` — запустите `go run . doctor --install` или установите
  FFmpeg вручную и убедитесь, что `ffmpeg` и `ffprobe` находятся в `PATH`.
- `no monospace TTF/TTC font found` — передайте путь через `--font-path`.
- `typing duration must be greater than zero` — общая длительность должна быть
  больше суммы intro и outro.
- `output already exists` — используйте `--overwrite`, либо оставьте
  `--skip-existing=true`.
- Медленный Full HD preview — сначала проверьте настройки на маленьком размере,
  низком FPS и `--quality preview`, затем запускайте финальный рендер.

## Архитектура переноса Python → Go

Python и cgo не используются. Рендер, сканирование, конфигурация и управление
процессом реализованы на Go; внешним остаётся только FFmpeg.

| Возможность исходной версии | Реализация в Go |
|---|---|
| Чтение YAML и defaults | `internal/video/config.go`, строгий `yaml.v3` |
| Поиск исходников | `internal/video/scanner.go`, безопасный recursive scan |
| Равномерная/natural печать | `internal/video/timeline.go`, Unicode runes и seed |
| Подсветка кода | Chroma v2 с fallback на plain text |
| VS Code-подобный кадр | стандартные `image/draw` и `x/image/font` |
| TTF/TTC и auto-size | `x/image/font/opentype`, системный поиск шрифта |
| Клавиатурный звук | `go:embed` + FFmpeg audio filter |
| Сборка MOV | один `exec.CommandContext`, RGB24 через stdin |
| Пакетная обработка | `video.Service`, fail-fast/continue и атомарный output |
| Проверка окружения | `internal/deps`, `doctor` и подтверждаемая установка |

Потоковая схема держит в памяти статический кадр и переиспользуемый рабочий
кадр, но не весь ролик. Исходники не изменяются, shell-строки не собираются,
а незавершённый временный MOV удаляется.

## Конфигурация

Создать конфиг со значениями по умолчанию:

```bash
go run . config init
```

Безопасно ввести Cloud.ru API-ключ без отображения в терминале:

```bash
go run . config setup-online
```

Одновременно можно указать модель:

```bash
go run . config setup-online --model openai/gpt-oss-120b
```

Посмотреть настройки с замаскированным ключом:

```bash
go run . config
```

Вместо хранения ключа в файле поддерживается переменная окружения, которая
имеет приоритет:

```bash
export CLOUD_API_KEY="..."
go run . --online
```

Конфиг хранится в каталоге, возвращаемом `os.UserConfigDir()`, на macOS обычно:

```text
~/Library/Application Support/terminal-bloger-helper/config.yaml
```

Файл создаётся с правами `0600`. Начальная структура:

```yaml
cloudru:
  base_url: https://foundation-models.api.cloud.ru/v1
  model: openai/gpt-oss-120b
  api_key: ""
ollama:
  base_url: http://localhost:11434
  model: ""
  context_length: 32768
```

Поменять endpoint Ollama можно командой:

```bash
go run . config set-ollama --base-url http://localhost:11434
go run . config set-ollama --context-length 32768
```

## Веб-исследование

Для сценария поиска видео-углов приложение выполняет поиск через HTML-версию
DuckDuckGo. Поиск строится из указанной пользователем ниши, тем, аудитории,
географии и формата. Отдельные обязательные запросы проверяют результаты
YouTube, Google Trends, Reddit и свежие трендовые публикации.

Для сценариев большого и короткого видео приложение автоматически ищет
дополнительные источники, когда пользователь не предоставил URL. Если URL
указаны, их содержимое извлекается напрямую.

Парсер:

- принимает только публичные HTTP(S)-адреса;
- блокирует локальные и private-network адреса;
- проверяет редиректы и `robots.txt`;
- ограничивает число страниц, размер ответа и объём текста;
- удаляет скрипты, навигацию и другие служебные элементы;
- передаёт модели URL каждого источника и явные сообщения об ошибках доступа.

В терминале отображается ход работы: каждый поисковый запрос, число найденных
ссылок, проверяемые страницы, успехи и ошибки парсинга, итоговое число успешно
прочитанных источников и начало генерации финального ответа.

Веб-исследование можно отключить:

```bash
go run . --no-web
go run . --online --no-web
```

HTML-поиск не заменяет официальные API YouTube, Google Trends или социальных
сетей. Часть метрик и динамического содержимого может быть недоступна; промпты
явно запрещают модели выдумывать отсутствующие данные.

## Результаты

Ответ показывается в терминале и сохраняется в текущей директории, например:

```text
20260830-153000-short-video-script.md
```

API-ключи в файлы ответов и логи не записываются.

Перед сохранением приложение проверяет структуру результата. Если модель
вернула новый промпт вместо сценария, пропустила обязательные части или
оборвала TOP-5, выполняется одна автоматическая корректирующая генерация.

## Сборка и проверки

```bash
make build
make check
```

Стандартные команды без Make:

```bash
# macOS / Linux
go build -o terminal-bloger-helper .
go test ./...
go vet ./...

# Windows PowerShell
go build -o terminal-bloger-helper.exe .
go test ./...
go vet ./...
```

Проверить кросс-сборку из macOS/Linux:

```bash
GOOS=linux GOARCH=amd64 go build -o terminal-bloger-helper-linux .
GOOS=windows GOARCH=amd64 go build -o terminal-bloger-helper.exe .
```

Integration-тест FFmpeg автоматически пропускается, если `ffmpeg`/`ffprobe`
не установлены. При их наличии он создаёт короткий MOV и проверяет наличие
video/audio streams.

Бинарник создаётся как `bin/terminal-bloger-helper`. Информация о версии
встраивается через `-ldflags`:

```bash
make build VERSION=0.1.0
./bin/terminal-bloger-helper version
```

Справка по командам:

```bash
go run . --help
go run . config --help
go run . video --help
go run . doctor --help
```

## API-документация

- [Cloud.ru Foundation Models: одиночные запросы](https://cloud.ru/docs/foundation-models/ug/topics/guides__llm-prompt-request)
- [Ollama: список моделей](https://docs.ollama.com/api/tags)
- [Ollama: генерация ответа](https://docs.ollama.com/api/generate)
- [FFmpeg: загрузка и платформенные пакеты](https://ffmpeg.org/download.html)
