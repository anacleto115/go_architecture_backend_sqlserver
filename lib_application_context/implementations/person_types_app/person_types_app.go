package person_types_app;

import (
	app "golang/lib_application_context/core/app";
	person_types "golang/lib_domain_entities/models/person_types";
	factory_repository "golang/lib_data_core/core/factory_repository";
	person_types_parser "golang/lib_infrastructure/implementations/person_types_parser";
	i_person_types_app "golang/lib_application_core/interfaces/i_person_types_app";
	architecture "golang/lib_domain_context/architecture";
)

type PersonTypesApp struct {
	*app.App[*person_types.PersonTypes];
	i_person_types_app.IPersonTypesApp;
}

func (x *PersonTypesApp) Constructor(data map[string]any) *PersonTypesApp {
	x.App = new(app.App[*person_types.PersonTypes]).Constructor();
	x.IPersonTypesApp = x;
	x.App.IApplication = x;
	return x;
}

func (x *PersonTypesApp) Load(data map[string]any) map[string]any {
	data = x.App.Load(data);
	if data["Architecture"] != nil && data["Architecture"] == architecture.Services {
		x.App.Parser = new(person_types_parser.PersonTypesParser).Constructor();
	}
	if data["IRepository"] == nil {
		x.App.IRepository = factory_repository.Get(data);
		x.IRepository = x.App.IRepository;
	}
	return data;
}

func (x *PersonTypesApp) Select(data map[string]any) map[string]any {
	return x.App.Select(data);
}

func (x *PersonTypesApp) Insert(data map[string]any) map[string]any {
	return x.App.Insert(data);
}

func (x *PersonTypesApp) Update(data map[string]any) map[string]any {
	return x.App.Update(data);
}

func (x *PersonTypesApp) Delete(data map[string]any) map[string]any {
	return x.App.Delete(data);
}