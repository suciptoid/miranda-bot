package commands

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func TestReportOldMessageShowsNotice(t *testing.T) {
	for _, age := range []time.Duration{48 * time.Hour, 96 * time.Hour} {
		t.Run(age.String(), func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.URL.Path != "/bottest/sendMessage" {
					t.Errorf("unexpected path: %s", r.URL.Path)
				}
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				if r.Form.Get("chat_id") != "-100123" || r.Form.Get("reply_to_message_id") != "42" {
					t.Errorf("unexpected parameters: %v", r.Form)
				}
				if !strings.Contains(r.Form.Get("text"), "48 jam") || !strings.Contains(r.Form.Get("text"), "manual") {
					t.Errorf("unexpected notice: %s", r.Form.Get("text"))
				}
				if r.Form.Get("reply_markup") != "" {
					t.Error("expired report should not have voting buttons")
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"ok":true,"result":{"message_id":43}}`)
			}))
			defer server.Close()
			bot := &tg.BotAPI{Token: "test", Client: server.Client()}
			bot.SetAPIEndpoint(server.URL + "/bot%s/%s")
			// No database: an expired report must return before creating a report or voter.
			c := Command{Bot: bot, Message: &tg.Message{MessageID: 42, Chat: &tg.Chat{ID: -100123}, ReplyToMessage: &tg.Message{Date: int(time.Now().Add(-age).Unix())}}}
			c.Report()
			if calls != 1 {
				t.Errorf("got %d requests, want 1 notice", calls)
			}
		})
	}
}
