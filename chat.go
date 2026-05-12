// Package chat — клієнтська бібліотека для шкільного чат-месенджера.
// Ховає мережеву логіку за зрізами та структурами, щоб учні працювали
// з простими типами без знання HTTP.
package chat

import (
	"fmt"
	"net/http"
	"sort"
	"time"
)

// Message — одне повідомлення в чаті.
// Поля Author та SentAt заповнюють engine і сервер автоматично — учневі
// не треба їх ставити при відправці.
type Message struct {
	Room     string            `json:"room"`
	Author   string            `json:"author"`
	Text     string            `json:"text"`
	Metadata map[string]string `json:"metadata,omitempty"`
	SentAt   string            `json:"sent_at"` // RFC3339Nano, проставляє сервер
}

// Engine — підключення до чат-сервера.
//
// Не є goroutine-safe: викликай методи послідовно з main().
type Engine struct {
	serverURL  string
	username   string
	joined     map[string]time.Time
	httpClient *http.Client
}

// NewEngine створює engine, підключений до сервера за URL.
// username стає полем Author у всіх повідомленнях, відправлених через цей engine.
// Не робить мережевих викликів — помилка підключення з'явиться при першому
// Join/Send/Poll.
func NewEngine(serverURL string, username string) *Engine {
	return &Engine{
		serverURL:  serverURL,
		username:   username,
		joined:     make(map[string]time.Time),
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

// Join підписує engine на кімнату.
// Після Join, Poll() буде повертати нові повідомлення з цієї кімнати.
// Ідемпотентна — повторний Join тієї ж кімнати нічого не змінює.
func (e *Engine) Join(room string) error {
	if _, ok := e.joined[room]; ok {
		return nil
	}
	nowStr, err := e.fetchServerTime()
	if err != nil {
		return fmt.Errorf("не вдалося приєднатися до кімнати %q: %w", room, err)
	}
	now, err := time.Parse(time.RFC3339Nano, nowStr)
	if err != nil {
		return fmt.Errorf("не вдалося розпарсити час сервера: %w", err)
	}
	e.joined[room] = now
	return nil
}

// Leave відписує engine від кімнати. Ідемпотентна.
func (e *Engine) Leave(room string) error {
	delete(e.joined, room)
	return nil
}

// Send відправляє повідомлення в кімнату, вказану в msg.Room.
// Поля Author та SentAt заповнює engine і сервер — учневі не треба їх ставити.
func (e *Engine) Send(msg Message) error {
	msg.Author = e.username
	msg.SentAt = ""
	if err := e.postSend(msg); err != nil {
		return fmt.Errorf("не вдалося відправити повідомлення: %w", err)
	}
	return nil
}

// Poll повертає всі нові повідомлення з підписаних кімнат, отримані з моменту
// попереднього Poll() (або з моменту Join, якщо це перший виклик).
// Повертає порожній зріз (не nil), коли нічого нового немає.
// Повідомлення відсортовані за SentAt у порядку зростання.
func (e *Engine) Poll() ([]Message, error) {
	all := make([]Message, 0)
	for room, since := range e.joined {
		sinceStr := since.UTC().Format(time.RFC3339Nano)
		batch, err := e.getPoll(room, sinceStr)
		if err != nil {
			return nil, fmt.Errorf("не вдалося отримати повідомлення з кімнати %q: %w", room, err)
		}
		latest := since
		for _, m := range batch {
			t, perr := time.Parse(time.RFC3339Nano, m.SentAt)
			if perr == nil && t.After(latest) {
				latest = t
			}
		}
		e.joined[room] = latest
		all = append(all, batch...)
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].SentAt < all[j].SentAt
	})
	return all, nil
}
