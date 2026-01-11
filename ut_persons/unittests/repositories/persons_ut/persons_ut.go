package persons_ut;

import (
	enumerables "golang/lib_domain_context/enumerables";
	unittests "golang/ut_persons/core/unittests";
	persons "golang/lib_domain_entities/models/persons";
	repositories_ut "golang/ut_persons/core/repositories_ut";
	entities_helper "golang/ut_persons/utilities/entities_helper";
)

type PersonsUT struct {
	*repositories_ut.RepositoriesUT[persons.Persons];
	unittests.UnitTests[persons.Persons];
}

func (x *PersonsUT) Constructor() *PersonsUT {
	x.RepositoriesUT = new(repositories_ut.RepositoriesUT[persons.Persons]).Constructor();
	x.RepositoriesUT.UnitTests = x;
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