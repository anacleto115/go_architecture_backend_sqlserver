package main;

import (
	"fmt";
	"net/http";
	"github.com/gorilla/mux";
	token_service "golang/srw_persons/implementations/token_service";
	person_types_service "golang/srw_persons/implementations/person_types_service";
)

func Index(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "");
}

func main() {
	var router = mux.NewRouter().StrictSlash(true);
	router.HandleFunc("/", Index);

	var service0 = new(token_service.TokenService).Constructor();
	service0.Paths(router);
	var service1 = new(person_types_service.PersonTypesService).Constructor();
	service1.Paths(router);

	http.ListenAndServe(":3002", router);
}