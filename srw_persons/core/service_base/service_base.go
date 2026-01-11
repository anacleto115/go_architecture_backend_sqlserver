package service_base;

import (
	"encoding/json";
	"io/ioutil";
	"net/http";
	i_service "golang/lib_domain_context/i_service";
	i_application "golang/lib_domain_context/i_application";
	i_token "golang/lib_service_core/core/i_token";
	i_configuration "golang/lib_domain_context/i_configuration";
	configuration "golang/srw_persons/configuration";
	token_service "golang/srw_persons/implementations/token_service";
	factory_application "golang/lib_application_core/core/factory_application";
	factory_application_context "golang/lib_application_context/core/factory_application_context";
	architecture "golang/lib_domain_context/architecture";
)

type ServiceBase struct {
	i_service.IService;
	IApp i_application.IApplication;
	IToken i_token.IToken;
	IConfiguration i_configuration.IConfiguration;
	encoder 		*json.Encoder;
}

func (x *ServiceBase) Constructor() *ServiceBase {
	return x;
}

func (x *ServiceBase) Load(data map[string]any) map[string]any {
	if x.IConfiguration == nil {
		x.IConfiguration = new(configuration.Configuration);
	}
	data["stringConnection"] = x.IConfiguration.Get("Default"); 
	if factory_application.IFactoryApplication == nil {
		factory_application.IFactoryApplication = new(factory_application_context.FactoryApplicationContext);
	}
	x.IToken = new(token_service.TokenService);
	data["Architecture"] = architecture.Services;
	return data;
}

func (x *ServiceBase) Select(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json");
	var response = map[string](interface{}){};
	var data = x.loadData(w, r);
	data = x.IService.Load(data);
	if data["Error"] != nil {
		json.NewEncoder(w).Encode(data);
		return;
	}
	if !x.IToken.Validate(data)  {
		response["Error"] = "NoAuthenticate";
		json.NewEncoder(w).Encode(response);
		return;
	}
	response = x.IApp.Select(data);
	json.NewEncoder(w).Encode(response);
}

func (x *ServiceBase) Insert(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json");
	var response = map[string](interface{}){};
	var data = x.loadData(w, r);
	data = x.IService.Load(data);
	if data["Error"] != nil {
		json.NewEncoder(w).Encode(data);
		return;
	}
	if !x.IToken.Validate(data)  {
		response["Error"] = "NoAuthenticate";
		json.NewEncoder(w).Encode(response);
		return;
	}
	response = x.IApp.Insert(data);
	json.NewEncoder(w).Encode(response);
}

func (x *ServiceBase) Update(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json");
	var response = map[string](interface{}){};
	var data = x.loadData(w, r);
	data = x.IService.Load(data);
	if data["Error"] != nil {
		json.NewEncoder(w).Encode(data);
		return;
	}
	if !x.IToken.Validate(data)  {
		response["Error"] = "NoAuthenticate";
		json.NewEncoder(w).Encode(response);
		return;
	}
	response = x.IApp.Update(data);
	json.NewEncoder(w).Encode(response);
}

func (x *ServiceBase) Delete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json");
	var response = map[string](interface{}){};
	var data = x.loadData(w, r);
	data = x.IService.Load(data);
	if data["Error"] != nil {
		json.NewEncoder(w).Encode(data);
		return;
	}
	if !x.IToken.Validate(data)  {
		response["Error"] = "NoAuthenticate";
		json.NewEncoder(w).Encode(response);
		return;
	}
	response = x.IApp.Delete(data);
	json.NewEncoder(w).Encode(response);
}

func (x *ServiceBase) loadData(w http.ResponseWriter, r *http.Request) map[string]any {
	var rqBody, err = ioutil.ReadAll(r.Body);
	var response = map[string]any{};

	if err != nil {
		response["Error"] = err.Error();
		return response;
	}

	var data = map[string]any{};
	json.Unmarshal([]byte(string(rqBody)), &data);

	if data == nil {
		response["Error"] = "lbMissingInfo";
		return response;
	}
	return data;
}