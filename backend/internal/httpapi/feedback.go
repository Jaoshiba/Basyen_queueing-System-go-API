package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"unicode/utf8"

	"basyen/internal/team"
)

// Stay under the email provider's free daily quota.
const emailsPerDay = 80

func feedback(mux *http.ServeMux, s *sessions, teams *team.Service) {
	key, to := os.Getenv("RESEND_API_KEY"), os.Getenv("FEEDBACK_TO")

	mux.HandleFunc("POST /api/feedback", s.authed(func(r *http.Request, me team.User, _ int64, in input) error {
		message := strings.TrimSpace(in.Message)
		if message == "" || utf8.RuneCountInString(message) > 500 {
			return team.Error("พิมพ์ข้อความ 1-500 ตัวอักษร")
		}
		today, err := teams.AddFeedback(r.Context(), me.ID, message)
		if err != nil {
			return err
		}
		if key != "" && to != "" && today <= emailsPerDay {
			// Already saved, so a mail failure is only logged.
			go sendEmail(key, to, fmt.Sprintf("จาก %s (#%d)\n\n%s", me.Name, me.ID, message))
		}
		return nil
	}))
}

// sendEmail uses Resend's HTTPS API, since free hosts often block SMTP.
func sendEmail(key, to, text string) {
	body, err := json.Marshal(map[string]any{
		"from":    "Basyen <onboarding@resend.dev>",
		"to":      []string{to},
		"subject": "Basyen feedback",
		"text":    text,
	})
	if err != nil {
		log.Print("feedback email: ", err)
		return
	}
	req, err := http.NewRequest(http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(body))
	if err != nil {
		log.Print("feedback email: ", err)
		return
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	res, err := lineClient.Do(req) // shared client with a timeout
	if err != nil {
		log.Print("feedback email: ", err)
		return
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		log.Print("feedback email: ", res.Status)
	}
}
