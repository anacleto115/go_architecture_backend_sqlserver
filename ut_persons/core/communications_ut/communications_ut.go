package communications_ut;

import (
	"errors";
	i_communication "golang/lib_domain_context/i_communication";
	i_parser "golang/lib_domain_context/i_parser";
	unittests "golang/ut_persons/core/unittests";
	factory_communication "golang/lib_communication_core/core/factory_communication";
	factory_communication_context "golang/lib_communication_context/core/factory_communication_context";
	factory_caller "golang/lib_domain_context/factory_caller";
	factory_caller_context "golang/lib_communication_context/core/factory_caller_context";
)

type CommunicationsUT[T any] struct {
	unittests.UnitTests[T];
	Entity				*T;
	ICommunication		i_communication.ICommunication;
	IParser				i_parser.IParser[*T];
}

func (x *CommunicationsUT[T]) Constructor() *CommunicationsUT[T] {
	return x;
}

func (x *CommunicationsUT[T]) Execute() int {
	x.LoadSettings();
	x.LoadInterfaces(x.GetData());
	_, exception := x.AllExecute();
	if (exception == nil) {
		return 1;
	}
	return 0;
}

func (x *CommunicationsUT[T]) GetEntity() *T {
	return x.UnitTests.GetEntity();
}

func (x *CommunicationsUT[T]) GetData() map[string]any {
	var data = x.UnitTests.GetData();
	return data;
}

func (x *CommunicationsUT[T]) LoadSettings() {
	if factory_caller.IFactoryCaller == nil {
		factory_caller.IFactoryCaller = new(factory_caller_context.FactoryCallerContext);
	}
	if factory_communication.IFactoryCommunication == nil {
		factory_communication.IFactoryCommunication = new(factory_communication_context.FactoryCommunicationContext);
	}
	x.UnitTests.LoadSettings();
}

func (x *CommunicationsUT[T]) LoadInterfaces(data map[string]any) {
	if (x.ICommunication != nil) {
		return;
	}
	if data == nil {
		data = make(map[string]any, 0);
	}
	x.UnitTests.LoadInterfaces(data);
	x.ICommunication = factory_communication.Get(data);
}

func (x *CommunicationsUT[T]) AllExecute() (bool, error) {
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

func (x *CommunicationsUT[T]) Insert() error {
	var exception error = nil;

	var data = x.GetData();
	data["Entity"] = x.IParser.ToDictionary(x.GetEntity());
	var response = x.ICommunication.Insert(data);
	if (response == nil ||
		response["Error"] != nil ||
		response["Entity"] == nil) {
		exception = errors.New("Error Unit test");
		return exception;
	}

	x.Entity = x.IParser.ToEntity(response["Entity"].(map[string]any));
	return exception;
}

func (x *CommunicationsUT[T]) Update() error {
	var exception error = nil;

	var data = x.GetData();
	data["Entity"] = x.IParser.ToDictionary(x.GetEntity());
	var response = x.ICommunication.Update(data);
	if (response == nil ||
		response["Error"] != nil ||
		response["Entity"] == nil) {
		exception = errors.New("Error Unit test");
		return exception;
	}

	x.Entity = x.IParser.ToEntity(response["Entity"].(map[string]any));
	return exception;	
}

func (x *CommunicationsUT[T]) Select() error {
	var exception error = nil;

	var data = x.GetData();
	var response = x.ICommunication.Select(data);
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

func (x *CommunicationsUT[T]) Delete() error {
	var exception error = nil;

	var data = x.GetData();
	data["Entity"] = x.IParser.ToDictionary(x.GetEntity());
	var response = x.ICommunication.Delete(data);
	if (response == nil ||
		response["Error"] != nil ||
		response["Entity"] == nil) {
		exception = errors.New("Error Unit test");
		return exception;
	}

	x.Entity = x.IParser.ToEntity(response["Entity"].(map[string]any));
	return exception;
}