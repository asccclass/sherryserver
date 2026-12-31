package SryOPA

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	SherryServer "github.com/asccclass/sherryserver"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
)

type SryOpa struct {
	Srv     *SherryServer.Server
	Path    string
	OpaFile string
	Secret  string
}

func NewOpa(srv *SherryServer.Server, path string) (*SryOpa, error) {
	if srv == nil {
		return nil, fmt.Errorf("server is nil")
	}
	if path == "" {
		return nil, fmt.Errorf("pool path is empty")
	}
	opafile := os.Getenv("OPAFile")
	if opafile == "" {
		return nil, fmt.Errorf("OPAFile is not set in envfile")
	}
	secret := os.Getenv("OPAJWTSecret")
	if secret == "" {
		return nil, fmt.Errorf("OPA JWT secret is not set in OPAJWTSecret")
	}
	return &SryOpa{Srv: srv, Path: path, OpaFile: opafile, Secret: secret}, nil
}

func (app *SryOpa) AddRouter(router *mux.Router) {
	router.HandleFunc("/accesstoken", app.getAccessTokenFromWeb).Methods(http.MethodGet)
	router.HandleFunc("/authorize", app.CheckRightsFromWeb).Methods(http.MethodPost)
}

const opaTokenAudience = "sherryserver-opa"

func (app *SryOpa) newToken(system, user string) (string, error) {
	claims := jwt.MapClaims{
		"iss": system,
		"sub": user,
		"aud": opaTokenAudience,
		"exp": time.Now().Add(15 * time.Minute).Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(app.Secret))
}

func (app *SryOpa) parseToken(token string) (jwt.MapClaims, error) {
	t, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(app.Secret), nil
	})
	if err != nil || !t.Valid {
		if err == nil {
			err = fmt.Errorf("invalid JWT token")
		}
		return nil, err
	}
	claims, ok := t.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid JWT claims")
	}
	if err := validateOPAClaims(claims); err != nil {
		return nil, err
	}
	return claims, nil
}

// validateOPAClaims 要求 exp 存在且未過期、aud 必須為 opaTokenAudience、iss/sub 非空。
func validateOPAClaims(claims jwt.MapClaims) error {
	exp, err := claims.GetExpirationTime()
	if err != nil || exp == nil {
		return fmt.Errorf("JWT missing exp")
	}
	if time.Now().Unix() >= exp.Unix() {
		return fmt.Errorf("JWT expired")
	}
	aud, err := claims.GetAudience()
	if err != nil || len(aud) == 0 || aud[0] != opaTokenAudience {
		return fmt.Errorf("JWT audience mismatch")
	}
	if _, ok := claims["iss"].(string); !ok || claims["iss"] == "" {
		return fmt.Errorf("JWT missing iss")
	}
	if _, ok := claims["sub"].(string); !ok || claims["sub"] == "" {
		return fmt.Errorf("JWT missing sub")
	}
	return nil
}

func bearer(r *http.Request) (string, error) {
	v := strings.TrimSpace(r.Header.Get("Authorization"))
	if v == "" {
		return "", fmt.Errorf("Authorization header is required")
	}
	p := strings.Fields(v)
	if len(p) != 2 || !strings.EqualFold(p[0], "Bearer") {
		return "", fmt.Errorf("invalid Authorization header")
	}
	return p[1], nil
}

func randomClientToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
