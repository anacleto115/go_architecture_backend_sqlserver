package i_service;

import (
	"net/http";
)

type IService interface {
	Load(data map[string]any) map[string]any;
	Select(w http.ResponseWriter, r *http.Request);
	Insert(w http.ResponseWriter, r *http.Request);
	Update(w http.ResponseWriter, r *http.Request);
	Delete(w http.ResponseWriter, r *http.Request);
}