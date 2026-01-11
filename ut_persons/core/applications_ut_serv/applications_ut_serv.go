package applications_ut_serv;

import (
	"errors";
	architecture "golang/lib_domain_context/architecture";
	i_application "golang/lib_domain_context/i_application";
	i_parser "golang/lib_domain_context/i_parser";
	unittests "golang/ut_persons/core/unittests";
	configuration "golang/ut_persons/utilities/configuration";
	i_configuration "golang/lib_domain_context/i_configuration";
	factory_repository "golang/lib_data_core/core/factory_repository";
	factory_repository_context "golang/lib_data_context/core/factory_repository_context";
	factory_application "golang/lib_application_core/core/factory_application";
	factory_application_context "golang/lib_application_context/core/factory_application_context";
)

type ApplicationsUTServ[T any] struct {
	unittests.UnitTests[T];
	Entity				*T;
	IConfiguration		i_configuration.IConfiguration;
	IApplication		i_application.IApplication;
	IParser				i_parser.IParser[*T];
}

func (x *ApplicationsUTServ[T]) Constructor() *ApplicationsUTServ[T] {
	return x;
}

func (x *ApplicationsUTServ[T]) Execute() int {
	x.LoadSettings();
	x.LoadInterfaces(x.GetData());
	_, exception := x.AllExecute();
	if (exception == nil) {
		return 1;
	}
	return 0;
}

func (x *ApplicationsUTServ[T]) GetEntity() *T {
	return x.UnitTests.GetEntity();
}

func (x *ApplicationsUTServ[T]) GetData() map[string]any {
	var data = x.UnitTests.GetData();
	data["Architecture"] = architecture.Services;
	data["stringConnection"] = x.IConfiguration.Get("Default");
	return data;
}

func (x *ApplicationsUTServ[T]) LoadSettings() {
	if factory_repository.IFactoryRepository == nil {
		factory_repository.IFactoryRepository = new(factory_repository_context.FactoryRepositoryContext);
	}
	if factory_application.IFactoryApplication == nil {
		factory_application.IFactoryApplication = new(factory_application_context.FactoryApplicationContext);
	}
	if x.IConfiguration == nil {
		x.IConfiguration = new(configuration.Configuration).Constructor();
	}
	x.UnitTests.LoadSettings();
}

func (x *ApplicationsUTServ[T]) LoadInterfaces(data map[string]any) {
	if (x.IApplication != nil) {
		return;
	}
	if data == nil {
		data = make(map[string]any, 0);
	}
	x.UnitTests.LoadInterfaces(data);
	x.IApplication = factory_application.Get(data);
}

func (x *ApplicationsUTServ[T]) AllExecute() (bool, error) {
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

func (x *ApplicationsUTServ[T]) Insert() error {
	var exception error = nil;

	var data = x.GetData();
	data["Entity"] = x.IParser.ToDictionary(x.GetEntity());
	var response = x.IApplication.Insert(data);
	if (response == nil ||
		response["Error"] != nil ||
		response["Entity"] == nil) {
		exception = errors.New("Error Unit test");
		return exception;
	}

	x.Entity = x.IParser.ToEntity(response["Entity"].(map[string]any));
	return exception;
}

func (x *ApplicationsUTServ[T]) Update() error {
	var exception error = nil;

	var data = x.GetData();
	data["Entity"] = x.IParser.ToDictionary(x.GetEntity());
	var response = x.IApplication.Update(data);
	if (response == nil ||
		response["Error"] != nil ||
		response["Entity"] == nil) {
		exception = errors.New("Error Unit test");
		return exception;
	}

	x.Entity = x.IParser.ToEntity(response["Entity"].(map[string]any));
	return exception;	
}

func (x *ApplicationsUTServ[T]) Select() error {
	var exception error = nil;

	var data = x.GetData();
	var response = x.IApplication.Select(data);
	if (response == nil ||
		response["Error"] != nil ||
		response["Entities"] == nil) {
		exception = errors.New("Error Unit test");
		return exception;
	}

	var list map[string]any = response["Entities"].(map[string]any);
	if (len(list) <= 0) {
		exception = errors.New("Error Unit test");
		return exception;
	}
	return exception;
}

func (x *ApplicationsUTServ[T]) Delete() error {
	var exception error = nil;

	var data = x.GetData();
	data["Entity"] = x.IParser.ToDictionary(x.GetEntity());
	var response = x.IApplication.Delete(data);
	if (response == nil ||
		response["Error"] != nil ||
		response["Entity"] == nil) {
		exception = errors.New("Error Unit test");
		return exception;
	}

	x.Entity = x.IParser.ToEntity(response["Entity"].(map[string]any));
	return exception;
}