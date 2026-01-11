package token_service;

import (
	"encoding/json";
	"net/http";
	"time";
	"fmt";
	"github.com/gorilla/mux";
	i_token "golang/lib_service_core/core/i_token";
	service_data "golang/lib_domain_context/service_data";
)

type TokenService struct {
	i_token.IToken;
}

func (x *TokenService) Constructor() *TokenService {
	return x;
}

func (x *TokenService) Paths(router *mux.Router) {
	router.HandleFunc("/Token/Authenticate", x.Authenticate).Methods("POST");
}

func (x *TokenService) Authenticate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json");
	var response = map[string](interface{}){};
	response["Token"] = service_data.KeyToken();
	var date = time.Now();
	response["Expires"] = fmt.Sprintf("%d-%02d-%02d %02d:%02d:%02d", date.Year(), date.Month(), date.Day(), date.Hour(), date.Minute(), date.Second());
	json.NewEncoder(w).Encode(response);
}

func (x *TokenService) Validate(data map[string]any) bool {
	if data == nil || data["Bearer"] == nil {
		return false;
	}
	var bearer string = data["Bearer"].(string);
	if bearer != service_data.KeyToken() {
		return false;
	}
	return true;
}