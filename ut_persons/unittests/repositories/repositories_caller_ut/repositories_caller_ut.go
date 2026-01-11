package repositories_caller_ut;

import (
	"fmt";
	"strconv";
	caller_ut "golang/ut_persons/core/caller_ut";
	persons_ut "golang/ut_persons/unittests/repositories/persons_ut";
	person_types_ut "golang/ut_persons/unittests/repositories/person_types_ut";
)

type RepositoriesCallerUT struct {
	*caller_ut.CallerUT;
}

func (x *RepositoriesCallerUT) Constructor() *RepositoriesCallerUT {
	x.CallerUT = new(caller_ut.CallerUT).Constructor();
	return x;
}

func (x *RepositoriesCallerUT) Execute() {
	x.Process((new(persons_ut.PersonsUT).Constructor()).Execute());
	x.Process((new(person_types_ut.PersonTypesUT).Constructor()).Execute());
	fmt.Println("Unit Tests, Repositories Succeed: " + strconv.Itoa(x.Succeed)+ ", Failed: " + strconv.Itoa(x.Failed));
}