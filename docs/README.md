# API documentation

Каноническая спецификация проекта — [openapi.json](openapi.json), OpenAPI 3.1.0.
Формат JSON поддерживается Swagger Editor, Postman и генераторами OpenAPI-клиентов.

## Открыть документацию

Запустите приложение из корня репозитория:

```sh
go run ./cmd/forum
```

- Swagger UI: http://localhost:8080/docs
- Спецификация: http://localhost:8080/openapi.json

При другом `PORT` используйте соответствующий адрес. В спецификации сервер задан
относительным URL `/`, поэтому запросы Swagger UI идут на текущий сервер.
Документация доступна без входа. JSON и HTML встроены в бинарник через `go:embed`;
после изменения файлов требуется пересобрать или перезапустить `go run`.

Swagger UI загружает JS и CSS версии 5.36.0 с `cdn.jsdelivr.net`. Для интерфейса
нужен доступ к CDN; сам файл OpenAPI доступен без внешних сервисов.
Онлайн-валидация Swagger отключена через `validatorUrl: null`.

## Авторизация

Форум использует cookie `session_id`, а не Bearer token. Вход и регистрация
возвращают `Set-Cookie` с `HttpOnly`, `SameSite=Lax`, `Path=/` и сроком 24 часа.

В Swagger UI выполните `POST /auth/login` либо `POST /auth/register`.
Браузер сохранит cookie и отправит её при следующих запросах на тот же сервер.
Ввод cookie вручную через `Authorize` не заменяет этот вход: браузер управляет
HttpOnly cookie самостоятельно. Если вы вошли через обычную страницу форума
на том же origin, Swagger UI использует эту сессию.

Смена пароля отзывает предыдущие сессии и устанавливает новую cookie.
Выход удаляет текущую сессию; удаление аккаунта удаляет все его сессии.

## Пример с curl

Запускайте команды в одной оболочке. `jq` нужен только для извлечения UUID
из ответов. Cookie-файл содержит действующую сессию.

```sh
BASE_URL=http://localhost:8080
FORUM_COOKIE_JAR=$(mktemp)

# Регистрация одновременно создаёт сессию.
curl --fail-with-body -sS -c "$FORUM_COOKIE_JAR" \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","email":"alice@example.com","password":"secret123"}' \
  "$BASE_URL/auth/register"

# Для уже существующего аккаунта используйте вход.
curl --fail-with-body -sS -c "$FORUM_COOKIE_JAR" \
  -H 'Content-Type: application/json' \
  -d '{"usernameOrEmail":"alice","password":"secret123"}' \
  "$BASE_URL/auth/login"

# Список категорий открыт. Поля ответа: ID, Name, CreatedAt.
FORUM_CATEGORY_ID=$(curl --fail-with-body -sS "$BASE_URL/categories" | jq -r '.[0].ID')

FORUM_POST_ID=$(curl --fail-with-body -sS -b "$FORUM_COOKIE_JAR" \
  -H 'Content-Type: application/json' \
  -d "{\"title\":\"A new topic\",\"content\":\"A longer body of text for discussion.\",\"categoryID\":\"$FORUM_CATEGORY_ID\"}" \
  "$BASE_URL/posts" | jq -r '.id')

curl --fail-with-body -sS -b "$FORUM_COOKIE_JAR" \
  -H 'Content-Type: application/json' \
  -d '{"content":"This is a useful discussion."}' \
  "$BASE_URL/posts/$FORUM_POST_ID/comments"

curl --fail-with-body -sS -b "$FORUM_COOKIE_JAR" \
  -H 'Content-Type: application/json' \
  -d '{"type":1}' \
  "$BASE_URL/posts/$FORUM_POST_ID/reaction"

# Чтение поста возвращает HTML.
curl --fail-with-body -sS "$BASE_URL/post/$FORUM_POST_ID"

curl --fail-with-body -sS -b "$FORUM_COOKIE_JAR" -c "$FORUM_COOKIE_JAR" \
  -X POST "$BASE_URL/auth/logout"
rm -f "$FORUM_COOKIE_JAR"
```

## Форматы и правила

| Операции | Формат успешного ответа |
| --- | --- |
| `GET /categories` | JSON-массив с полями `ID`, `Name`, `CreatedAt` |
| `GET /home`, `/post`, `/post/{id}`, `/profile`, `/admin/categories` | HTML |
| `GET /auth/login`, `/auth/register` | HTML или `303` на `/home` при действующей сессии |
| `GET /` | `303` на `/home` |
| `POST`, `PUT` операций API | JSON |
| `DELETE` операций API | `204` без тела |

Параметр `Accept: application/json` не превращает HTML-страницы в JSON.
Отдельных `GET /posts`, `GET /posts/{id}`, `GET /comments/{id}` и JSON-профиля
в текущем API нет. Фильтры и пагинация ленты описаны у `GET /home`,
пагинация комментариев — у `GET /post/{id}`.

JSON-тела требуют `Content-Type: application/json`; разрешён ровно один объект,
неизвестные поля отклоняются. Лимит тела — 1 MiB. `DELETE` и выход тела не требуют.
UUID ресурса или категории не может быть нулевым.

Текстовые ограничения применяются после нормализации, указанной в схеме:

| Поле | Ограничение |
| --- | --- |
| Username | 3–35 ASCII-символов: буквы, цифры, `_`, `-`; trim и нижний регистр |
| Email | 6–50 UTF-8 байт; trim и нижний регистр |
| Новый пароль | 6–50 UTF-8 байт после trim для проверки; сам пароль хешируется без trim |
| Заголовок поста | 5–50 UTF-8 байт; trim и Capitalize |
| Текст поста | 10–400 UTF-8 байт после trim |
| Комментарий | 10–300 UTF-8 байт после trim |
| Имя категории | 1–80 UTF-8 байт после trim; затем Capitalize |

`Capitalize` приводит текст к нижнему регистру и делает первую ASCII-букву
заглавной. Для строк с кириллицей число UTF-8 байт отличается от числа символов.
Поэтому ограничения байтов описаны в `x-utf8-byte-length`, а не ошибочно
заданы через JSON Schema `minLength`/`maxLength`, которые считают символы.

`PUT /posts/{id}` и `PUT /profile` обновляют только переданные ненулевые поля.
`null` пропускает поле; `{}` и объект только с `null` возвращают `400`.
У комментария обязательный `content`, у категории — `name`.

Реакция `1` — лайк, `-1` — дизлайк. Повтор той же реакции снимает её,
противоположная заменяет текущую. Значение `0` явно снимает реакцию,
включая случай, когда её уже нет. Ответ содержит `likes`, `dislikes` и `type`
текущего пользователя после операции.

Автор и администратор могут менять и удалять контент. Категории меняет только
администратор. Назначение роли описано в [основном README](../README.md).
Удаление категории каскадно удаляет её посты и зависимые данные.

## Ошибки

Ошибки JSON API имеют вид:

```json
{"error":"invalid argument","error_code":400}
```

| Статус | Значение |
| --- | --- |
| `400` | Некорректное тело, поля, UUID, значения; также превышение лимита тела |
| `401` | Нет действующей сессии или неверные данные входа |
| `403` | Не хватает прав автора или администратора |
| `404` | Ресурс не найден |
| `409` | Имя пользователя, email или категория уже существуют |
| `415` | JSON-запрос отправлен с неподходящим `Content-Type` |
| `500` | Внутренняя ошибка |

Текст `error` может уточнять причину; ориентируйтесь на HTTP-статус и
`error_code`. Ошибки HTML-страниц могут возвращать HTML, ошибки шаблона —
`text/plain`. Неверный UUID у `GET /post/{id}` возвращает JSON.
Неизвестный маршрут и неподдерживаемый метод обрабатываются стандартным
`http.ServeMux` как `404` и `405` с текстовым телом.

## Поддержка документации

После изменения API обновляйте `openapi.json` вместе с обработчиками.

```sh
go test ./docs ./internal/http/handler
go test ./...
go vet ./...
```

Тесты сверяют список операций с регистрацией маршрутов, уникальность
`operationId`, локальные `$ref`, cookie-схему и доступность документации.
Спецификация не добавляет зависимостей к Go-приложению.

Для полной проверки OpenAPI отдельным валидатором можно использовать временную
Python-среду:

```sh
python3 -m venv /tmp/forum-openapi-check
/tmp/forum-openapi-check/bin/pip install openapi-spec-validator
/tmp/forum-openapi-check/bin/openapi-spec-validator docs/openapi.json
```

Swagger UI настроен по [официальной инструкции установки](https://swagger.io/docs/open-source-tools/swagger-ui/usage/installation/)
и [документации параметров](https://swagger.io/docs/open-source-tools/swagger-ui/usage/configuration/).
