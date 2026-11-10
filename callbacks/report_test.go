package callbacks

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func TestReportDeleteVoteMessage(t *testing.T) {
	for _, tc := range []struct{ name, response, want string }{
		{"success", `{"ok":true,"result":true}`, "Vote message deleted!"},
		{"rejected", `{"ok":false,"error_code":400,"description":"Bad Request: message can't be deleted"}`, "Error delete vote message Bad Request: message can't be deleted"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.URL.Path != "/bottest/deleteMessage" {
					t.Errorf("unexpected path: %s", r.URL.Path)
				}
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				if r.Form.Get("chat_id") != "-100123" || r.Form.Get("message_id") != "42" {
					t.Errorf("unexpected parameters: %v", r.Form)
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, tc.response)
			}))
			defer server.Close()
			bot := &tg.BotAPI{Token: "test", Client: server.Client()}
			bot.SetAPIEndpoint(server.URL + "/bot%s/%s")
			var output bytes.Buffer
			original := log.Writer()
			log.SetOutput(&output)
			defer log.SetOutput(original)
			cb := Callback{Bot: bot, CallbackQuery: &tg.CallbackQuery{Data: "report:1:up", Message: &tg.Message{MessageID: 42, Chat: &tg.Chat{ID: -100123}}}}
			cb.Report()
			if calls != 1 {
				t.Errorf("got %d requests, want 1", calls)
			}
			if !strings.Contains(output.String(), tc.want) {
				t.Errorf("log = %q, want %q", output.String(), tc.want)
			}
		})
	}
}
