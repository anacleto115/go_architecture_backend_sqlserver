package persons_ut;

import (
	enumerables "golang/lib_domain_context/enumerables";
	unittests "golang/ut_persons/core/unittests";
	persons "golang/lib_domain_entities/models/persons";
	communications_ut "golang/ut_persons/core/communications_ut";
	entities_helper "golang/ut_persons/utilities/entities_helper";
	persons_parser "golang/lib_infrastructure/implementations/persons_parser";
)

type PersonsUT struct {
	*communications_ut.CommunicationsUT[persons.Persons];
	unittests.UnitTests[persons.Persons];
}

func (x *PersonsUT) Constructor() *PersonsUT {
	x.CommunicationsUT = new(communications_ut.CommunicationsUT[persons.Persons]).Constructor();
	x.CommunicationsUT.UnitTests = x;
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
	if x.ICommunication != nil {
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