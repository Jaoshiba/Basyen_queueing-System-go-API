package httpapi

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"basyen/internal/team"
)

const flowCookie = "line_flow"

var lineClient = &http.Client{Timeout: 10 * time.Second}

// postForm calls a LINE endpoint and decodes the JSON answer.
func postForm(endpoint string, form url.Values, out any) error {
	res, err := lineClient.PostForm(endpoint, form)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return errors.New("LINE: " + res.Status)
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// lineLogin is the OAuth authorization code flow with state, nonce and PKCE.
func lineLogin(mux *http.ServeMux, s *sessions, teams *team.Service) {
	id, secret := os.Getenv("LINE_CHANNEL_ID"), os.Getenv("LINE_CHANNEL_SECRET")
	base := strings.TrimRight(os.Getenv("PUBLIC_URL"), "/")
	if id == "" || secret == "" || base == "" {
		log.Print("LINE login is off: set LINE_CHANNEL_ID, LINE_CHANNEL_SECRET and PUBLIC_URL")
		return
	}
	callback := base + "/api/auth/line/callback"

	mux.HandleFunc("GET /api/auth/line/login", func(w http.ResponseWriter, r *http.Request) {
		state, nonce, verifier := rand.Text(), rand.Text(), rand.Text()+rand.Text()
		http.SetCookie(w, &http.Cookie{Name: flowCookie, Value: state + "." + nonce + "." + verifier,
			Path: "/api/auth", MaxAge: 600, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
		sum := sha256.Sum256([]byte(verifier))
		q := url.Values{
			"response_type":         {"code"},
			"client_id":             {id},
			"redirect_uri":          {callback},
			"state":                 {state},
			"nonce":                 {nonce},
			"scope":                 {"openid profile"},
			"code_challenge":        {base64.RawURLEncoding.EncodeToString(sum[:])},
			"code_challenge_method": {"S256"},
		}
		http.Redirect(w, r, "https://access.line.me/oauth2/v2.1/authorize?"+q.Encode(), http.StatusFound)
	})

	mux.HandleFunc("GET /api/auth/line/callback", func(w http.ResponseWriter, r *http.Request) {
		fail := func(reason any) {
			log.Print("LINE login failed: ", reason)
			http.Error(w, "เข้าสู่ระบบไม่สำเร็จ กรุณาลองใหม่", http.StatusUnauthorized)
		}
		c, err := r.Cookie(flowCookie)
		if err != nil {
			fail(err)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: flowCookie, Path: "/api/auth", MaxAge: -1})
		flow := strings.Split(c.Value, ".")
		code := r.URL.Query().Get("code")
		if len(flow) != 3 || r.URL.Query().Get("state") != flow[0] || code == "" {
			fail("bad state or no code")
			return
		}
		var token struct {
			IDToken string `json:"id_token"`
		}
		err = postForm("https://api.line.me/oauth2/v2.1/token", url.Values{
			"grant_type":    {"authorization_code"},
			"code":          {code},
			"redirect_uri":  {callback},
			"client_id":     {id},
			"client_secret": {secret},
			"code_verifier": {flow[2]},
		}, &token)
		if err != nil {
			fail(err)
			return
		}
		// LINE checks the signature, audience, expiry and nonce.
		var claims struct {
			Sub  string `json:"sub"`
			Name string `json:"name"`
		}
		err = postForm("https://api.line.me/oauth2/v2.1/verify", url.Values{
			"id_token": {token.IDToken}, "client_id": {id}, "nonce": {flow[1]},
		}, &claims)
		if err != nil || claims.Sub == "" {
			fail(err)
			return
		}
		u, err := teams.LoginLINE(r.Context(), claims.Sub, claims.Name)
		if err != nil {
			fail(err)
			return
		}
		if err := s.start(w, r, u); err != nil {
			fail(err)
			return
		}
		http.Redirect(w, r, base+"/", http.StatusFound)
	})
}
