package authmw

import (
	"net/http"

	"github.com/ra4nd0m/merchshop-go/internal/middleware"
	"github.com/ra4nd0m/merchshop-go/internal/security"
)

type StaticTokenParser struct {
	Claims    *security.Claims
	Err       error
	LastToken string
}

func (p *StaticTokenParser) ParseToken(tokenStr string) (*security.Claims, error) {
	p.LastToken = tokenStr
	if p.Err != nil {
		return nil, p.Err
	}

	return p.Claims, nil
}

func Wrap(next http.Handler, parser *StaticTokenParser) http.Handler {
	return middleware.NewAuthMiddleware(parser)(next)
}
