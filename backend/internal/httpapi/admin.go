package httpapi

import (
	"log"
	"net/http"

	"basyen/internal/match"
	"basyen/internal/team"
)

func admin(mux *http.ServeMux, s *sessions, teams *team.Service, m *match.Service) {
	actions := map[string]func(string) error{
		"finish":  m.AdminFinish,
		"checkin": m.AdminCheckIn,
		"remove":  m.AdminRemove,
		"front":   m.AdminFront,
		"unban":   m.AdminUnban,
	}
	for name, do := range actions {
		mux.HandleFunc("POST /api/admin/"+name, s.authed(func(r *http.Request, me team.User, _ int64, in input) error {
			ok, err := teams.IsAdmin(r.Context(), me.ID)
			if err != nil {
				return err
			}
			if !ok {
				return team.Error("เฉพาะ admin")
			}
			err = do(in.Name)
			log.Printf("admin user=%d action=%s team=%q err=%v", me.ID, name, in.Name, err)
			return err
		}))
	}
}
