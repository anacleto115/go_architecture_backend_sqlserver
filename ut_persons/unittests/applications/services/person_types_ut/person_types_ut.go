package person_types_ut;

import (
	enumerables "golang/lib_domain_context/enumerables";
	unittests "golang/ut_persons/core/unittests";
	person_types "golang/lib_domain_entities/models/person_types";
	applications_ut_serv "golang/ut_persons/core/applications_ut_serv";
	entities_helper "golang/ut_persons/utilities/entities_helper";
	person_types_parser "golang/lib_infrastructure/implementations/person_types_parser";
)

type PersonTypesUT struct {
	*applications_ut_serv.ApplicationsUTServ[person_types.PersonTypes];
	unittests.UnitTests[person_types.PersonTypes];
}

func (x *PersonTypesUT) Constructor() *PersonTypesUT {
	x.ApplicationsUTServ = new(applications_ut_serv.ApplicationsUTServ[person_types.PersonTypes]).Constructor();
	x.ApplicationsUTServ.UnitTests = x;
	return x;
}

func (x *PersonTypesUT) GetData() map[string]any {
	var data = make(map[string]any, 0);
	data["Type"] = enumerables.PersonTypes;
	return data;
}

func (x *PersonTypesUT) LoadSettings() {
	
}

func (x *PersonTypesUT) LoadInterfaces(data map[string]any) {
	if x.IApplication != nil {
		return;
	}
	x.IParser = new(person_types_parser.PersonTypesParser).Constructor();
}

func (x *PersonTypesUT) AllExecute() (bool, error) {
	var exception error = nil;
	exception = x.Select();
	if (exception != nil) {
		return false, exception;
	}
	return false, exception;
}

func (x *PersonTypesUT) GetEntity() *person_types.PersonTypes {
	if (x.Entity == nil) {
		x.Entity = entities_helper.GetPersonTypes();
	}
	return x.Entity;
}