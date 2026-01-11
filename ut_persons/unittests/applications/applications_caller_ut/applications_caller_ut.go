package applications_caller_ut;

import (
	"fmt";
	"strconv";
	caller_ut "golang/ut_persons/core/caller_ut";
	persons_ut_serv "golang/ut_persons/unittests/applications/services/persons_ut";
	person_types_ut_serv "golang/ut_persons/unittests/applications/services/person_types_ut";
	persons_ut_stand "golang/ut_persons/unittests/applications/stand_alone/persons_ut";
	person_types_ut_stand "golang/ut_persons/unittests/applications/stand_alone/person_types_ut";
)

type ApplicationsCallerUT struct {
	*caller_ut.CallerUT;
}

func (x *ApplicationsCallerUT) Constructor() *ApplicationsCallerUT {
	x.CallerUT = new(caller_ut.CallerUT).Constructor();
	return x;
}

func (x *ApplicationsCallerUT) Execute() {
	x.Process((new(persons_ut_serv.PersonsUT).Constructor()).Execute());
	x.Process((new(person_types_ut_serv.PersonTypesUT).Constructor()).Execute());

	x.Process((new(persons_ut_stand.PersonsUT).Constructor()).Execute());
	x.Process((new(person_types_ut_stand.PersonTypesUT).Constructor()).Execute());
	fmt.Println("Unit Tests, Applications Succeed: " + strconv.Itoa(x.Succeed)+ ", Failed: " + strconv.Itoa(x.Failed));
}