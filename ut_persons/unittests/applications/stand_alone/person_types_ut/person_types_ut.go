package person_types_ut;

import (
	enumerables "golang/lib_domain_context/enumerables";
	unittests "golang/ut_persons/core/unittests";
	person_types "golang/lib_domain_entities/models/person_types";
	applications_ut_stand "golang/ut_persons/core/applications_ut_stand";
	entities_helper "golang/ut_persons/utilities/entities_helper";
)

type PersonTypesUT struct {
	*applications_ut_stand.ApplicationsUTStand[person_types.PersonTypes];
	unittests.UnitTests[person_types.PersonTypes];
}

func (x *PersonTypesUT) Constructor() *PersonTypesUT {
	x.ApplicationsUTStand = new(applications_ut_stand.ApplicationsUTStand[person_types.PersonTypes]).Constructor();
	x.ApplicationsUTStand.UnitTests = x;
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