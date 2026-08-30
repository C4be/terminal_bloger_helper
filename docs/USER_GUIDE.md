# Руководство пользователя terminal-bloger-helper

Документ описывает установку, настройку, ежедневное использование, обновление
и полное удаление приложения на macOS, Linux и Windows.

## 1. Что умеет приложение

`terminal-bloger-helper` объединяет две группы функций:

1. Генерация материалов для YouTube через локальный Ollama или Cloud.ru:
   исследование видео-углов, промпт обложки, большой сценарий, короткий
   сценарий и короткая алгоритмическая задача.
2. Создание MOV-видео, в котором содержимое файла с кодом печатается в
   стилизованном редакторе под звук клавиатуры.

Ответы LLM сохраняются в Markdown в текущей директории. Видео по умолчанию
сохраняются в `OUT` относительно директории запуска команды.

## 2. Системные требования

### Для установки из исходников

- Go версии, совместимой с директивой из `go.mod`;
- доступ к интернету для первой загрузки Go-модулей;
- Git желателен для версии/commit metadata, но не обязателен, если исходники
  уже находятся на компьютере.

После сборки Go не нужен для запуска готового бинарника.

### Для работы приложения

| Функция | Обязательная зависимость |
|---|---|
| Offline-генерация | Ollama и хотя бы одна generation-модель |
| Online-генерация | Cloud.ru API key; Ollama не нужен |
| Генерация MOV | FFmpeg и ffprobe |
| Системный шрифт | SF Mono/Menlo, DejaVu Sans Mono, Consolas или `--font-path` |

Проверить окружение:

```bash
terminal-bloger-helper doctor
```

Предложить установку недостающих поддерживаемых зависимостей:

```bash
terminal-bloger-helper doctor --install
```

Перед выполнением внешнего установщика приложение всегда спрашивает
разрешение. Ollama и FFmpeg не входят в бинарник приложения и при удалении
программы автоматически не удаляются.

## 3. Установка на macOS и Linux

Откройте терминал в корне репозитория:

```bash
chmod +x scripts/install-unix.sh scripts/uninstall-unix.sh
./scripts/install-unix.sh
```

По умолчанию будут установлены:

```text
~/.local/bin/terminal-bloger-helper
~/.local/bin/terminal-bloger-helper-uninstall
```

Если `~/.local/bin` отсутствует в `PATH`, установщик покажет строку, которую
нужно добавить в `~/.zshrc`, `~/.bashrc` или другой shell profile:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

После изменения profile откройте новое окно терминала или выполните:

```bash
source ~/.zshrc
```

Другой пользовательский префикс:

```bash
./scripts/install-unix.sh --prefix "$HOME/apps"
```

Сразу после сборки предложить установку Ollama/FFmpeg:

```bash
./scripts/install-unix.sh --install-dependencies
```

Скрипт не использует `sudo`, не меняет shell profile и не удаляет существующую
конфигурацию при повторной установке.

## 4. Установка на Windows

Откройте PowerShell в корне репозитория. Если политика выполнения блокирует
локальные скрипты, разрешите их только для текущего процесса:

```powershell
Set-ExecutionPolicy -Scope Process Bypass
```

Установка:

```powershell
.\scripts\install-windows.ps1
```

По умолчанию файлы попадут в:

```text
%LOCALAPPDATA%\Programs\terminal-bloger-helper\terminal-bloger-helper.exe
%LOCALAPPDATA%\Programs\terminal-bloger-helper\uninstall.ps1
```

Каталог добавляется в пользовательский `PATH`. Откройте новый PowerShell,
чтобы обновлённый `PATH` гарантированно применился.

Установить в другой каталог:

```powershell
.\scripts\install-windows.ps1 -InstallDir "D:\Apps\terminal-bloger-helper"
```

Не менять пользовательский `PATH`:

```powershell
.\scripts\install-windows.ps1 -NoPath
```

Предложить установку зависимостей:

```powershell
.\scripts\install-windows.ps1 -InstallDependencies
```

## 5. Ручная установка

Собрать проект:

```bash
go build -trimpath -o terminal-bloger-helper .
```

На Windows:

```powershell
go build -trimpath -o terminal-bloger-helper.exe .
```

Получившийся файл можно переместить в любой каталог из `PATH`. Звук клавиатуры
встроен в бинарник, поэтому каталог `assets` рядом с готовой программой не
нужен.

## 6. Первый запуск

Проверить версию и команды:

```bash
terminal-bloger-helper --version
terminal-bloger-helper --help
terminal-bloger-helper doctor
```

Создать пользовательский config:

```bash
terminal-bloger-helper config init
```

Посмотреть config без отображения API key:

```bash
terminal-bloger-helper config
```

## 7. Где хранятся данные

### Конфигурация

| Платформа | Путь |
|---|---|
| macOS | `~/Library/Application Support/terminal-bloger-helper/config.yaml` |
| Linux | `${XDG_CONFIG_HOME:-~/.config}/terminal-bloger-helper/config.yaml` |
| Windows | `%APPDATA%\terminal-bloger-helper\config.yaml` |

Установщики также создают рядом `install-manifest.txt`, необходимый
деинсталлятору для нестандартного install path.

### Пользовательские результаты

- LLM-ответы: `YYYYMMDD-HHMMSS-<scenario>.md` в директории запуска;
- видео: `OUT/<relative-source>.mov` или заданный `--output-dir`;
- video log: только если указан `--log-file PATH`;
- временный встроенный MP3: системный temp, удаляется после команды;
- временный MOV: каталог результата, удаляется при успехе, ошибке или отмене.

Приложение не ведёт глобальный реестр всех пользовательских output. Это
сделано, чтобы не следить за файлами пользователя за пределами config-каталога.

## 8. Offline-режим с Ollama

По умолчанию запускается локальный режим:

```bash
terminal-bloger-helper
```

Ollama должен быть запущен, а generation-модель — загружена:

```bash
ollama serve
ollama pull qwen3:8b
```

Приложение получает список моделей, исключает embedding-модели и предлагает
выбор. Выбранная модель запоминается.

Изменить endpoint или размер контекста:

```bash
terminal-bloger-helper config set-ollama --base-url http://localhost:11434
terminal-bloger-helper config set-ollama --context-length 32768
```

Для длинных русскоязычных сценариев рекомендуется instruct-модель от 8B.
Небольшие coder-модели могут сокращать ответ или хуже выполнять творческий
формат.

## 9. Online-режим Cloud.ru

Настройка API key с вводом без отображения в терминале:

```bash
terminal-bloger-helper config setup-online
```

Одновременно задать модель:

```bash
terminal-bloger-helper config setup-online --model openai/gpt-oss-120b
```

Запуск:

```bash
terminal-bloger-helper --online
```

Вместо записи ключа в config можно использовать environment variable:

```bash
export CLOUD_API_KEY="ваш-ключ"
terminal-bloger-helper --online
```

PowerShell:

```powershell
$env:CLOUD_API_KEY = "ваш-ключ"
terminal-bloger-helper --online
```

Environment variable имеет приоритет над config. Не добавляйте файл config или
ключ в Git.

## 10. Генерация контента

Запустите offline или online режим, затем выберите один из сценариев:

1. Обзор перспективных видео-углов.
2. Промпт для обложки.
3. Сценарий большого видео.
4. Сценарий короткого видео.
5. Короткое видео с алгоритмической задачей.

Программа задаёт вопросы, выполняет web research при необходимости, формирует
единый prompt и отправляет модели. Если ответ похож на новый prompt вместо
готового сценария или не соответствует обязательной структуре, выполняется
одна корректирующая генерация.

Многострочный ввод заканчивается отдельной строкой с точкой:

```text
Первая строка
Вторая строка
.
```

Отключить интернет-исследование:

```bash
terminal-bloger-helper --no-web
terminal-bloger-helper --online --no-web
```

При отключённом web приложение сообщает модели, что актуальные источники не
проверялись.

## 11. Web research

Для видео-углов поиск выполняется принудительно. Запросы включают нишу,
аудиторию, тему, географию, YouTube, Google Trends, Reddit и свежие трендовые
публикации. Для сценариев поиск включается при отсутствии предоставленных URL.

В терминале показываются:

- текущий поисковый запрос;
- количество найденных ссылок;
- открываемый сайт;
- удачный или неудачный parsing;
- количество материалов, переданных модели;
- начало финальной генерации.

HTML-поиск не равен официальным API платформ. Динамические страницы, robots.txt
и защита сайтов могут ограничивать доступные данные.

## 12. Видео печатания кода

### Интерактивный режим

```bash
terminal-bloger-helper video
```

Мастер запросит входной каталог, покажет найденные файлы, примет `1`, `1,3,5`,
`1-5` или `all`, затем спросит resolution, theme, duration, FPS, output и sound.
Перед рендером показывается итоговый YAML и запрашивается подтверждение.

### Один файл

```bash
terminal-bloger-helper video render-file ./main.go
```

Если `input-dir` не указан, для одного файла используется его родительский
каталог. Результат по умолчанию: `./OUT/main.mov`.

Вертикальное видео:

```bash
terminal-bloger-helper video render-file ./main.go \
  --resolution vertical-full-hd \
  --duration 12 \
  --intro-duration 1 \
  --outro-duration 1 \
  --fps 60 \
  --natural-typing
```

Видео без звука и декоративной рамки:

```bash
terminal-bloger-helper video render-file ./main.go \
  --mute --no-window-frame --no-line-numbers
```

### Каталог исходников

```bash
terminal-bloger-helper video render-all \
  --input-dir ./IN \
  --output-dir ./OUT
```

Относительное дерево сохраняется: `IN/pkg/demo.go` превращается в
`OUT/pkg/demo.mov`.

### Диагностические команды

```bash
terminal-bloger-helper video list-files --input-dir ./IN
terminal-bloger-helper video list-themes
terminal-bloger-helper video list-resolutions
terminal-bloger-helper video validate ./main.go
terminal-bloger-helper video --help
```

### Основные video-настройки

| Группа | Флаги |
|---|---|
| Пути | `--input-dir`, `--output-dir`, `--config` |
| Размер | `--resolution`, `--width`, `--height`, `--fps` |
| Время | `--duration`, `--intro-duration`, `--outro-duration` |
| Кодек | `--codec h264|prores`, `--quality preview|standard|high` |
| Вид | `--theme`, `--font-path`, `--font-size`, `--wrap-lines` |
| Печать | `--natural-typing`, `--uniform-typing`, `--seed` |
| Курсор | `--cursor`, `--no-cursor`, `--cursor-blink-interval` |
| Аудио | `--keyboard-sound`, `--keyboard-volume`, `--mute` |
| Batch | `--recursive`, `--include`, `--exclude`, `--fail-fast` |
| Output | `--overwrite`, `--skip-existing` |
| Диагностика | `--verbose`, `--debug`, `--log-file` |

Точный актуальный список:

```bash
terminal-bloger-helper video render-file --help
```

### YAML

Полный пример: `video.example.yaml` в корне репозитория.

```bash
terminal-bloger-helper video render-file ./main.go \
  --config ./video.example.yaml
```

Приоритет: явный CLI-флаг → YAML → встроенный default. Неизвестные поля YAML
считаются ошибкой.

### Поддерживаемые исходники

Python, JavaScript, TypeScript, Java, Kotlin, C, C++, C#, Go, Rust, SQL, HTML,
CSS, JSON, YAML, Bash, PHP, Ruby, Swift, Dart и Markdown. В `render-file`
неизвестное расширение отображается как plain text.

### Производительность

Full HD 90 FPS × 20 секунд — это 1800 полноразмерных кадров. Для первой
проверки используйте короткий ролик, низкий FPS, custom size и preview:

```bash
terminal-bloger-helper video render-file ./main.go \
  --width 640 --height 360 --fps 15 --duration 4 \
  --intro-duration 0.5 --outro-duration 0.5 \
  --quality preview
```

## 13. Обновление

Перейдите в обновлённый checkout и повторно запустите установщик. Config и
пользовательские результаты сохраняются:

```bash
git pull
./scripts/install-unix.sh
```

Windows:

```powershell
git pull
.\scripts\install-windows.ps1
```

Перед обновлением рекомендуется выполнить `go test ./...`.

## 14. Удаление на macOS/Linux

Если install path находится в `PATH`:

```bash
terminal-bloger-helper-uninstall
```

Или напрямую:

```bash
~/.local/bin/terminal-bloger-helper-uninstall
```

Обычное удаление удаляет бинарник и установленный деинсталлятор, но сохраняет
config и результаты.

Удалить также config и сохранённый API key:

```bash
terminal-bloger-helper-uninstall --purge-config
```

Удалить только созданные приложением Markdown в указанном дереве. Скрипт
проверяет первую строку-маркер и не удаляет обычные `.md`:

```bash
terminal-bloger-helper-uninstall \
  --remove-generated-markdown "$HOME/Videos/project"
```

Удалить явно указанный output-каталог с MOV и конкретный log:

```bash
terminal-bloger-helper-uninstall \
  --remove-output-dir "$HOME/Videos/project/OUT" \
  --remove-log-file "$HOME/Videos/project/logs/video.log"
```

Полная явно заданная очистка:

```bash
terminal-bloger-helper-uninstall \
  --purge-config \
  --remove-generated-markdown "$HOME/Videos/project" \
  --remove-output-dir "$HOME/Videos/project/OUT" \
  --remove-log-file "$HOME/Videos/project/logs/video.log"
```

`--yes` отключает вопросы, но не отменяет проверки опасных путей.

## 15. Удаление на Windows

```powershell
& "$env:LOCALAPPDATA\Programs\terminal-bloger-helper\uninstall.ps1"
```

Удалить config и API key:

```powershell
& "$env:LOCALAPPDATA\Programs\terminal-bloger-helper\uninstall.ps1" -PurgeConfig
```

Полная явно заданная очистка:

```powershell
& "$env:LOCALAPPDATA\Programs\terminal-bloger-helper\uninstall.ps1" `
  -PurgeConfig `
  -RemoveGeneratedMarkdownFrom "C:\Users\me\Videos\project" `
  -RemoveOutputDir "C:\Users\me\Videos\project\OUT" `
  -RemoveLogFile "C:\Users\me\Videos\project\logs\video.log"
```

При нестандартном install path деинсталлятор использует
`%APPDATA%\terminal-bloger-helper\install-manifest.txt`.

## 16. Что деинсталлятор намеренно не удаляет

- Ollama и загруженные модели;
- FFmpeg/ffprobe;
- Go и Git;
- исходный Git-репозиторий;
- произвольные Markdown без маркера приложения;
- MOV-каталоги, которые не были явно переданы через remove option;
- Cloud.ru account или server-side данные.

Такое поведение защищает внешние программы и пользовательские материалы от
неожиданного удаления.

## 17. Решение проблем

### Команда не найдена после установки

Откройте новый terminal/PowerShell и проверьте `PATH`. На Unix:

```bash
export PATH="$HOME/.local/bin:$PATH"
which terminal-bloger-helper
```

### Ollama не отвечает

```bash
ollama serve
ollama list
terminal-bloger-helper doctor
```

### Нет generation-моделей

```bash
ollama pull qwen3:8b
```

### FFmpeg не найден

```bash
terminal-bloger-helper doctor --install
```

Либо установите FFmpeg вручную и проверьте:

```bash
ffmpeg -version
ffprobe -version
```

### Cloud.ru сообщает об отсутствии ключа

```bash
terminal-bloger-helper config setup-online
```

Проверьте, что environment variable не содержит старое значение.

### Рендер слишком медленный

Снизьте resolution/FPS/duration, используйте `--quality preview`, сократите
исходник или сначала создайте небольшой тест 640×360.

### Output уже существует

Используйте `--overwrite` для атомарной замены или оставьте
`--skip-existing=true` для безопасного пропуска.

### Сайт не удалось распарсить

Причиной могут быть robots.txt, JavaScript-only content, redirect, защита от
ботов или network error. Передайте альтернативный публичный URL либо повторите
без web и проверьте факты вручную.

## 18. Безопасность

- API key вводится без echo и config создаётся с ограниченными permissions;
- при выводе config ключ маскируется;
- web parser блокирует localhost/private network destinations;
- FFmpeg запускается через argument array, а не shell-string;
- готовый MOV заменяется только после успешного кодирования;
- uninstall scripts блокируют удаление корневых и системных каталогов;
- удаление пользовательских output требует явных путей.

Перед публикацией log-файла всё равно проверьте его содержимое и не храните
секреты в пользовательских prompt/context полях.

## 19. Проверка исходников разработчиком

```bash
gofmt -w $(find . -name '*.go')
go test ./...
go vet ./...
go test -race ./...
go build .
```

Integration-тест MOV автоматически пропускается без FFmpeg. При наличии
FFmpeg/ffprobe он создаёт короткий video+audio MOV и проверяет metadata.

## 20. Справка CLI

```bash
terminal-bloger-helper --help
terminal-bloger-helper config --help
terminal-bloger-helper doctor --help
terminal-bloger-helper video --help
terminal-bloger-helper video render-file --help
terminal-bloger-helper video render-all --help
```

Исходный пример video-config: `video.example.yaml`. Информация о текущей
готовности и ограничениях находится в `docs/PROJECT_STATUS.md`.
