# chat-engine

Бібліотека для нашого класного чат-месенджера. Ховає всю мережеву логіку — ти працюєш зі зрізами і структурами.

## Встановлення

Зазвичай вже встановлено у твоєму `chat-client`. Якщо ні:

    go get github.com/rl-kyiv-edu/chat-engine

## Оновлення до нової версії

    go get -u github.com/rl-kyiv-edu/chat-engine
    go mod tidy

## Тип Message

```go
type Message struct {
    Room     string
    Author   string
    Text     string
    Metadata map[string]string
    SentAt   string
}
```

Поля:
- `Room` — назва кімнати
- `Author` — хто відправив (engine ставить сам)
- `Text` — текст повідомлення
- `Metadata` — додаткові дані (для фішок типу кольору, реакцій, тощо)
- `SentAt` — час відправки (сервер ставить сам)

## API

### NewEngine

Створює підключення до сервера. Імʼя стане полем `Author` у твоїх повідомленнях.

```go
var engine = chat.NewEngine("http://localhost:8080", "Roman")
```

### Join / Leave

`Join` підписує тебе на кімнату — після цього `Poll()` повертатиме її повідомлення. `Leave` відписує. Обидві ідемпотентні.

```go
var err = engine.Join("general")
if err != nil {
    fmt.Println("Помилка:", err)
}

// пізніше
err = engine.Leave("general")
```

### Send

Відправляє повідомлення в кімнату, вказану в `msg.Room`. `Author` і `SentAt` engine ставить сам.

```go
var msg = chat.Message{
    Room: "general",
    Text: "Привіт!",
}
var err = engine.Send(msg)
if err != nil {
    fmt.Println("Не вдалося відправити:", err)
}
```

### Poll

Повертає нові повідомлення з підписаних кімнат, які з'явилися з моменту попереднього `Poll()` (або з моменту `Join`, якщо це перший виклик). Якщо нічого нового — порожній зріз.

```go
var messages, err = engine.Poll()
if err != nil {
    fmt.Println("Помилка:", err)
    return
}
var i int
for i = 0; i < len(messages); i = i + 1 {
    var m = messages[i]
    fmt.Println(m.Author + ": " + m.Text)
}
```

## Кімнати

При першому `Send` у кімнату, якої не існує, вона створюється автоматично.
Стартові кімнати: `general`, `pytannya`, `muzyka`, `code-help`.
