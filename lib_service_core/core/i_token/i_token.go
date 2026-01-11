package i_token;

import (
	"net/http";
)

type IToken interface {
	Validate(data map[string]any) bool;
	Authenticate(w http.ResponseWriter, r *http.Request);
}