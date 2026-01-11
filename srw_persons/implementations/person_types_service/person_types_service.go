package person_types_service;

import (
	"github.com/gorilla/mux";
	"net/http";
	service_base "golang/srw_persons/core/service_base";
	enumerables "golang/lib_domain_context/enumerables";
	factory_application "golang/lib_application_core/core/factory_application";
	i_person_types_service "golang/lib_service_core/interfaces/i_person_types_service";
)

type PersonTypesService struct {
	*service_base.ServiceBase;
	i_person_types_service.IPersonTypesService;
}

func (x *PersonTypesService) Constructor() *PersonTypesService {
	x.ServiceBase = new(service_base.ServiceBase).Constructor();
	x.ServiceBase.IService = x;
	return x;
}

func (x *PersonTypesService) Paths(router *mux.Router) {
	router.HandleFunc("/PersonTypes/Select", x.ServiceBase.Select).Methods("POST");
}

func (x *PersonTypesService) Load(data map[string]any) map[string]any {
	data = x.ServiceBase.Load(data);
	data["Type"] = enumerables.PersonTypes;
	if x.IApp == nil {
		x.IApp = factory_application.Get(data);
	}
	return data;
}

func (x *PersonTypesService) Select(w http.ResponseWriter, r *http.Request) {
	x.ServiceBase.Select(w, r);
}

func (x *PersonTypesService) Insert(w http.ResponseWriter, r *http.Request) {
	
}

func (x *PersonTypesService) Update(w http.ResponseWriter, r *http.Request) {
	
}

func (x *PersonTypesService) Delete(w http.ResponseWriter, r *http.Request) {
	
}