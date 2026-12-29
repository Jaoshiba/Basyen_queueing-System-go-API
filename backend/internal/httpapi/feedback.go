package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"basyen/internal/team"
)

const feedbacksPerDay = 80

func feedback(mux *http.ServeMux, s *sessions, teams *team.Service) {
	webhookURL := strings.TrimSpace(os.Getenv("DISCORD_WEBHOOK_URL"))

	mux.HandleFunc("POST /api/feedback", s.authed(func(r *http.Request, me team.User, _ int64, in input) error {
		message := strings.TrimSpace(in.Message)
		if message == "" || utf8.RuneCountInString(message) > 500 {
			return team.Error("พิมพ์ข้อความ 1-500 ตัวอักษร")
		}
		today, err := teams.AddFeedback(r.Context(), me.ID, message)
		if err != nil {
			return err
		}
		if webhookURL != "" && today <= feedbacksPerDay {
			go sendDiscord(webhookURL, fmt.Sprintf("**Basyen feedback** จาก %s (#%d)\n%s", me.Name, me.ID, message))
		}
		return nil
	}))
}

func sendDiscord(webhookURL, content string) {
	body, err := json.Marshal(map[string]any{
		"content": content,
	})
	if err != nil {
		log.Print("feedback discord: ", err)
		return
	}

	for attempt := 0; attempt < 2; attempt++ {
		req, err := http.NewRequest(http.MethodPost, webhookURL, bytes.NewReader(body))
		if err != nil {
			log.Print("feedback discord: ", err)
			return
		}
		req.Header.Set("Content-Type", "application/json")

		res, err := lineClient.Do(req)
		if err != nil {
			log.Print("feedback discord: ", err)
			return
		}
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		res.Body.Close()

		if res.StatusCode >= 200 && res.StatusCode < 300 {
			return
		}
		if res.StatusCode == http.StatusTooManyRequests && attempt == 0 {
			wait := 2 * time.Second
			if ra := res.Header.Get("Retry-After"); ra != "" {
				if sec, err := strconv.ParseFloat(ra, 64); err == nil && sec > 0 && sec <= 15 {
					wait = time.Duration(sec * float64(time.Second))
				}
			}
			time.Sleep(wait)
			continue
		}
		log.Printf("feedback discord: %s (%s)", res.Status, strings.TrimSpace(string(msg)))
		return
	}
}
