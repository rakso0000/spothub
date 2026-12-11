# SpotHub

Веб-платформа с интерактивной картой для скейтеров, самокатчиков, роллеров и BMX-райдеров: споты с оценками безопасности, чат, статус «Я здесь», клипы (как в TikTok), профили и новости.

## Структура

- `backend/` — API на Go (chi, PostgreSQL + PostGIS, WebSocket)
- `frontend/` — клиент (HTML, CSS, JS, Яндекс.Карты) — **все страницы сайта**
- `docs/` — документация API (`api.md`, `websocket.md`)
- `uploads/` — видео клипов и аватары (не в Git)

## Запуск бэкенда

Нужен только Docker (запущенный Docker Desktop).

**Шаг 1.** Перейдите в корень проекта (там, где лежит `docker-compose.yml`):

    cd spothub   # или полный путь, например: cd ~/Downloads/spothub

**Шаг 2.** Запустите контейнеры:

    docker compose up -d --build
    curl localhost:8080/health

Ответ `ok` значит, что всё работает. API: `http://localhost:8080`.

Остановить: `docker compose down`. Остановить и стереть данные: `docker compose down -v`.

## Запуск фронтенда

**Важно:** сервер нужно запускать **из папки `frontend/`**. Если запустить из корня проекта, браузер покажет «Directory listing» или 404 на страницах (`news.html`, `clips.html` и т.д.), потому что все HTML-файлы лежат в `frontend/`.

**Шаг 1.** Перейдите в папку `frontend/`:

    cd frontend

**Шаг 2.** Запустите локальный сервер:

    python3 -m http.server 5501

**Шаг 3.** Откройте в браузере:

    http://localhost:5501/index.html

> ⚠️ Именно с `index.html`, а не просто `http://localhost:5501/`.
>
> Если порт 5501 занят, возьмите другой: `python3 -m http.server 5502` (и открывайте `http://localhost:5502/index.html`).
>
> Найти и убить процесс на порту: `lsof -i :5501` → `kill -9 <PID>`.

## Тестовые аккаунты

Зарегистрируйте пользователей через кнопку «Войти → Создать аккаунт» на главной или через API:

    curl -X POST localhost:8080/api/auth/register \
      -H "Content-Type: application/json" \
      -d '{"nickname":"rider","email":"rider@test.ru","password":"rider12345"}'

    curl -X POST localhost:8080/api/auth/register \
      -H "Content-Type: application/json" \
      -d '{"nickname":"admin","email":"admin@test.ru","password":"admin12345"}'

Сделать `admin` модератором:

    docker compose exec db psql -U spothub -d spothub -c "UPDATE users SET is_moderator=true WHERE email='admin@test.ru';"

## Возможности

- **Карта:** споты с оценками (покрытие, освещение, охрана), фильтр по видам спорта, «Я здесь», чат спота (WebSocket).
- **Клипы:** загрузка видео (mp4/webm/mov, до 200 МБ), лента с лайками, комментариями, кастомным фуллскрином, звуком и перемоткой. Привязка к споту, дата ставится автоматически.
- **Профили:** аватар, отображаемое имя, био, город, виды спорта, уровень. Счётчики клипов и спотов.
- **Новости:** публикация, редактирование и удаление модераторами.
- **Модерация:** жалобы, скрытие спотов/сообщений, бан и мьют со сроком (1/7/30 дней или навсегда).

## Полезные команды для разработки

Новые споты по умолчанию ждут модерации и не видны на карте. Одобрить все:

    docker compose exec db psql -U spothub -d spothub -c "UPDATE spots SET status='approved' WHERE status='pending';"

Сделать пользователя модератором (подставьте email):

    docker compose exec db psql -U spothub -d spothub -c "UPDATE users SET is_moderator=true WHERE email='you@example.com';"

Логи API: `docker compose logs -f api`

## Загрузка клипа через curl

1. Получить токен:

       curl -s -X POST localhost:8080/api/auth/login \
         -H "Content-Type: application/json" \
         -d '{"email":"rider@test.ru","password":"rider12345"}'

2. Загрузить видео (замените `ТОКЕН` и путь к файлу):

       curl -X POST localhost:8080/api/clips/upload \
         -H "Authorization: Bearer ТОКЕН" \
         -F "video=@/path/to/clip.mp4" \
         -F "title=Мой трюк" \
         -F "spot_id=1"

> `spot_id` и `title` — необязательные. Если не указать спот, клип загрузится без привязки.

## Наказания (бан/мьют)

Только для модераторов. Нужен токен модератора.

    # Замутить на 1 день (type: ban или mute; days: 1/7/30/0 — 0 = навсегда)
    curl -X POST localhost:8080/api/admin/users/26/punish \
      -H "Authorization: Bearer ТОКЕН_МОДЕРАТОРА" \
      -H "Content-Type: application/json" \
      -d '{"type":"mute","days":1,"reason":"Спам"}'

    # Снять наказание
    curl -X POST localhost:8080/api/admin/users/26/unpunish \
      -H "Authorization: Bearer ТОКЕН_МОДЕРАТОРА"

## Ветки

`main` не трогаем напрямую. Работаем в ветках (`feature/...`) и вливаем через Pull Request.
