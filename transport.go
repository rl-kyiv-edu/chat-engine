package chat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type timeResponse struct {
	Now string `json:"now"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (e *Engine) fetchServerTime() (string, error) {
	resp, err := e.httpClient.Get(e.serverURL + "/time")
	if err != nil {
		return "", fmt.Errorf("запит /time: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("сервер повернув статус %d", resp.StatusCode)
	}
	var tr timeResponse
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return "", fmt.Errorf("розбір відповіді /time: %w", err)
	}
	return tr.Now, nil
}

func (e *Engine) postSend(msg Message) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("кодування повідомлення: %w", err)
	}
	resp, err := e.httpClient.Post(e.serverURL+"/send", "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("запит /send: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return readServerError(resp)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

func (e *Engine) getPoll(room, since string) ([]Message, error) {
	q := url.Values{}
	q.Set("room", room)
	q.Set("since", since)
	resp, err := e.httpClient.Get(e.serverURL + "/poll?" + q.Encode())
	if err != nil {
		return nil, fmt.Errorf("запит /poll: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, readServerError(resp)
	}
	var msgs []Message
	if err := json.NewDecoder(resp.Body).Decode(&msgs); err != nil {
		return nil, fmt.Errorf("розбір відповіді /poll: %w", err)
	}
	if msgs == nil {
		msgs = []Message{}
	}
	return msgs, nil
}

func readServerError(resp *http.Response) error {
	var er errorResponse
	if err := json.NewDecoder(resp.Body).Decode(&er); err == nil && er.Error != "" {
		return fmt.Errorf("сервер: %s (статус %d)", er.Error, resp.StatusCode)
	}
	return fmt.Errorf("сервер повернув статус %d", resp.StatusCode)
}
