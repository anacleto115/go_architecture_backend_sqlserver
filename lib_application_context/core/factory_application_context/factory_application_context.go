package factory_application_context;

import (
	i_factory "golang/lib_domain_context/i_factory";
	enumerables "golang/lib_domain_context/enumerables";
	i_application "golang/lib_domain_context/i_application";
	person_types_app "golang/lib_application_context/implementations/person_types_app";
)

type FactoryApplicationContext struct {
	i_factory.IFactory[i_application.IApplication];
}

func (x *FactoryApplicationContext) Get(data map[string]any) i_application.IApplication {
	var _type = data["Type"].(int);	
	switch {
	case _type == enumerables.PersonTypes:
		return new(person_types_app.PersonTypesApp).Constructor(data);
	default:
		return nil;
	}
}