package app;

import (
	"strconv";
	i_parser "golang/lib_domain_context/i_parser";
	i_repository "golang/lib_domain_context/i_repository";
	i_application "golang/lib_domain_context/i_application";
	factory_repository "golang/lib_data_core/core/factory_repository";
	factory_repository_context "golang/lib_data_context/core/factory_repository_context";
)

type App[T any] struct {
	i_application.IApplication;
	Parser				i_parser.IParser[T];
	IRepository			i_repository.IRepository;
}

func (x *App[T]) Constructor() *App[T] {
	return x;
}

func (x *App[T]) Load(data map[string]any) map[string]any {
	if factory_repository.IFactoryRepository == nil {
		factory_repository.IFactoryRepository = new(factory_repository_context.FactoryRepositoryContext);
	}
	if data["IRepository"] != nil {
		x.IRepository = data["IRepository"].(i_repository.IRepository);
	}
	return data;
}

func (x *App[T]) Select(data map[string]any) map[string]any {	
	var response = make(map[string]any, 0);
	x.IApplication.Load(data);
	response = x.IRepository.Select(data);
	if x.Parser != nil && response["Entities"] != nil {
		var list []T = response["Entities"].([]T);
		var dict = make(map[string]any, 0);
		var count int64 = 0;
		for _, item := range list {
			dict[strconv.FormatInt(count, 2)] = x.Parser.ToDictionary(item);
			count++;
		}
		response["Entities"] = dict;
	}
	return response;
}

func (x *App[T]) Insert(data map[string]any) map[string]any {
	var response = make(map[string]any, 0);
	x.IApplication.Load(data);
	if data["Entity"] == nil {
		response["Error"] = "lbMissingInfo";
		return response;
	}
	if x.Parser != nil {
		data["Entity"] = x.Parser.ToEntity(data["Entity"].(map[string]any));
	}
	if x.Parser != nil && !x.Parser.Validate(data["Entity"].(T)) {
		response["Error"] = "lbMissingInfo";
		return response;
	}
	response = x.IRepository.Insert(data);
	if x.Parser != nil && response["Entity"] != nil {
		response["Entity"] = x.Parser.ToDictionary(response["Entity"].(T));
	}
	return response;
}

func (x *App[T]) Update(data map[string]any) map[string]any {
	var response = make(map[string]any, 0);
	x.IApplication.Load(data);
	if data["Entity"] == nil {
		response["Error"] = "lbMissingInfo";
		return response;
	}
	if x.Parser != nil {
		data["Entity"] = x.Parser.ToEntity(data["Entity"].(map[string]any));
	}
	if x.Parser != nil && !x.Parser.Validate(data["Entity"].(T)) {
		response["Error"] = "lbMissingInfo";
		return response;
	}
	response = x.IRepository.Update(data);
	if x.Parser != nil && response["Entity"] != nil {
		response["Entity"] = x.Parser.ToDictionary(response["Entity"].(T));
	}
	return response;
}

func (x *App[T]) Delete(data map[string]any) map[string]any {
	var response = make(map[string]any, 0);
	x.IApplication.Load(data);
	if data["Entity"] == nil {
		response["Error"] = "lbMissingInfo";
		return response;
	}
	if x.Parser != nil {
		data["Entity"] = x.Parser.ToEntity(data["Entity"].(map[string]any));
	}
	if x.Parser != nil && !x.Parser.Validate(data["Entity"].(T)) {
		response["Error"] = "lbMissingInfo";
		return response;
	}
	response = x.IRepository.Delete(data);
	if x.Parser != nil && response["Entity"] != nil {
		response["Entity"] = x.Parser.ToDictionary(response["Entity"].(T));
	}
	return response;
}