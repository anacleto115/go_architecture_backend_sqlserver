package entities_helper;

import (
	"fmt";
	"time";
	persons "golang/lib_domain_entities/models/persons";
	person_types "golang/lib_domain_entities/models/person_types";
)

func GetPersonTypes() *person_types.PersonTypes {
	var date = time.Now();
	var complement = fmt.Sprintf("%d-%02d-%02d %02d:%02d:%02d", date.Year(), date.Month(), date.Day(), date.Hour(), date.Minute(), date.Second());
	
	var entity = new(person_types.PersonTypes).Constructor();
	entity.SetId(0);
	entity.SetName("Unit Test-" + complement);
	return entity;
}

func GetPersons() *persons.Persons {
	var date = time.Now();
	var complement = fmt.Sprintf("%d-%02d-%02d %02d:%02d:%02d", date.Year(), date.Month(), date.Day(), date.Hour(), date.Minute(), date.Second());
	
	var _type = new(person_types.PersonTypes).Constructor();
	_type.SetId(1);
	_type.SetName("Unit Test-" + complement);

	var entity = new(persons.Persons).Constructor();
	entity.SetId(0);
	entity.SetSsn("124546");
	entity.SetName("Unit Test-" + complement);
	entity.SetType(_type.GetId());
	entity.SetBorn(time.Now());
	entity.SetState(true);
	entity.SetFile("HHG1325KDVb12nvg654fd654j64s64df121sd32f79");
	entity.SetPersonType(_type);

	return entity;
}