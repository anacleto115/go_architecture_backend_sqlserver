package repositories_ut;

import (
	"errors";
	i_repository "golang/lib_domain_context/i_repository";
	unittests "golang/ut_persons/core/unittests";
	configuration "golang/ut_persons/utilities/configuration";
	i_configuration "golang/lib_domain_context/i_configuration";
	factory_repository "golang/lib_data_core/core/factory_repository";
	factory_repository_context "golang/lib_data_context/core/factory_repository_context";
)

type RepositoriesUT[T any] struct {
	unittests.UnitTests[T];
	Entity				*T;
	IConfiguration		i_configuration.IConfiguration;
	IRepository			i_repository.IRepository;
}

func (x *RepositoriesUT[T]) Constructor() *RepositoriesUT[T] {
	return x;
}

func (x *RepositoriesUT[T]) Execute() int {
	x.LoadSettings();
	x.LoadInterfaces(x.GetData());
	_, exception := x.AllExecute();
	if (exception == nil) {
		return 1;
	}
	return 0;
}

func (x *RepositoriesUT[T]) GetEntity() *T {
	return x.UnitTests.GetEntity();
}

func (x *RepositoriesUT[T]) GetData() map[string]any {
	var data = x.UnitTests.GetData();
	data["stringConnection"] = x.IConfiguration.Get("Default");
	return data;
}

func (x *RepositoriesUT[T]) LoadSettings() {
	if factory_repository.IFactoryRepository == nil {
		factory_repository.IFactoryRepository = new(factory_repository_context.FactoryRepositoryContext);
	}
	if x.IConfiguration == nil {
		x.IConfiguration = new(configuration.Configuration).Constructor();
	}
	x.UnitTests.LoadSettings();
}

func (x *RepositoriesUT[T]) LoadInterfaces(data map[string]any) {
	if (x.IRepository != nil) {
		return;
	}
	if data == nil {
		data = make(map[string]any, 0);
	}
	x.UnitTests.LoadInterfaces(data);
	x.IRepository = factory_repository.Get(data);
}

func (x *RepositoriesUT[T]) AllExecute() (bool, error) {
	call, exception := x.UnitTests.AllExecute();
	if (!call || exception != nil) {
		return true, exception;
	}
	exception = x.Insert();
	if (exception != nil) {
		return true, exception;
	}
	exception = x.Update();
	if (exception != nil) {
		return true, exception;
	}
	exception = x.Select();
	if (exception != nil) {
		return true, exception;
	}
	exception = x.Delete();
	if (exception != nil) {
		return true, exception;
	}
	return true, exception;
}

func (x *RepositoriesUT[T]) Insert() error {
	var exception error = nil;

	var data = x.GetData();
	data["Entity"] = x.GetEntity();
	var response = x.IRepository.Insert(data);
	if (response == nil ||
		response["Error"] != nil ||
		response["Entity"] == nil) {
		exception = errors.New("Error Unit test");
		return exception;
	}

	x.Entity = response["Entity"].(*T);
	return exception;
}

func (x *RepositoriesUT[T]) Update() error {
	var exception error = nil;

	var data = x.GetData();
	data["Entity"] = x.GetEntity();
	var response = x.IRepository.Update(data);
	if (response == nil ||
		response["Error"] != nil ||
		response["Entity"] == nil) {
		exception = errors.New("Error Unit test");
		return exception;
	}

	x.Entity = response["Entity"].(*T);
	return exception;	
}

func (x *RepositoriesUT[T]) Select() error {
	var exception error = nil;

	var data = x.GetData();
	var response = x.IRepository.Select(data);
	if (response == nil ||
		response["Error"] != nil ||
		response["Entities"] == nil) {
		exception = errors.New("Error Unit test");
		return exception;
	}

	var list []*T = response["Entities"].([]*T);
	if (len(list) <= 0) {
		exception = errors.New("Error Unit test");
		return exception;
	}
	return exception;
}

func (x *RepositoriesUT[T]) Delete() error {
	var exception error = nil;

	var data = x.GetData();
	data["Entity"] = x.GetEntity();
	var response = x.IRepository.Delete(data);
	if (response == nil ||
		response["Error"] != nil ||
		response["Entity"] == nil) {
		exception = errors.New("Error Unit test");
		return exception;
	}

	x.Entity = response["Entity"].(*T);
	return exception;
}