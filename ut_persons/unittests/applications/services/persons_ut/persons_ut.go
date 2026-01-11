package persons_ut;

import (
	enumerables "golang/lib_domain_context/enumerables";
	unittests "golang/ut_persons/core/unittests";
	persons "golang/lib_domain_entities/models/persons";
	applications_ut_serv "golang/ut_persons/core/applications_ut_serv";
	entities_helper "golang/ut_persons/utilities/entities_helper";
	persons_parser "golang/lib_infrastructure/implementations/persons_parser";
)

type PersonsUT struct {
	*applications_ut_serv.ApplicationsUTServ[persons.Persons];
	unittests.UnitTests[persons.Persons];
}

func (x *PersonsUT) Constructor() *PersonsUT {
	x.ApplicationsUTServ = new(applications_ut_serv.ApplicationsUTServ[persons.Persons]).Constructor();
	x.ApplicationsUTServ.UnitTests = x;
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
	if x.IApplication != nil {
		return;
	}
	x.IParser = new(persons_parser.PersonsParser).Constructor();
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