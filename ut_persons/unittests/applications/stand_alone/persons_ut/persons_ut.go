package persons_ut;

import (
	enumerables "golang/lib_domain_context/enumerables";
	unittests "golang/ut_persons/core/unittests";
	persons "golang/lib_domain_entities/models/persons";
	applications_ut_stand "golang/ut_persons/core/applications_ut_stand";
	entities_helper "golang/ut_persons/utilities/entities_helper";
)

type PersonsUT struct {
	*applications_ut_stand.ApplicationsUTStand[persons.Persons];
	unittests.UnitTests[persons.Persons];
}

func (x *PersonsUT) Constructor() *PersonsUT {
	x.ApplicationsUTStand = new(applications_ut_stand.ApplicationsUTStand[persons.Persons]).Constructor();
	x.ApplicationsUTStand.UnitTests = x;
	return x;
}

func (x *PersonsUT) GetData() map[string]any {
	var data = make(map[string]any, 0);
	data["Type"] = enumerables.Persons;
	return data;
}

func (x *PersonsUT) LoadSettings() {
	
}

func (x *PersonsUT) LoadInterfaces(data map[string]any) {
	
}

func (x *PersonsUT) AllExecute() (bool, error) {
	return true, nil;
}

func (x *PersonsUT) GetEntity() *persons.Persons {
	if (x.Entity == nil) {
		x.Entity = entities_helper.GetPersons();
	}
	return x.Entity;
}