package communications_caller_ut;

import (
	"fmt";
	"strconv";
	caller_ut "golang/ut_persons/core/caller_ut";
	persons_ut "golang/ut_persons/unittests/communications/persons_ut";
	person_types_ut "golang/ut_persons/unittests/communications/person_types_ut";
)

type CommunicationsCallerUT struct {
	*caller_ut.CallerUT;
}

func (x *CommunicationsCallerUT) Constructor() *CommunicationsCallerUT {
	x.CallerUT = new(caller_ut.CallerUT).Constructor();
	return x;
}

func (x *CommunicationsCallerUT) Execute() {
	x.Process((new(persons_ut.PersonsUT).Constructor()).Execute());
	x.Process((new(person_types_ut.PersonTypesUT).Constructor()).Execute());
	fmt.Println("Unit Tests, Communications Succeed: " + strconv.Itoa(x.Succeed)+ ", Failed: " + strconv.Itoa(x.Failed));
}