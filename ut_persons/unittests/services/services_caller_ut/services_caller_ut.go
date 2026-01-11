package services_caller_ut;

import (
	"fmt";
	"strconv";
	caller_ut "golang/ut_persons/core/caller_ut";
)

type ServicesCallerUT struct {
	*caller_ut.CallerUT;
}

func (x *ServicesCallerUT) Constructor() *ServicesCallerUT {
	x.CallerUT = new(caller_ut.CallerUT).Constructor();
	return x;
}

func (x *ServicesCallerUT) Execute() {
	// In this case, it is not possible test srw or web services
	fmt.Println("Unit Tests, Services Succeed: " + strconv.Itoa(x.Succeed)+ ", Failed: " + strconv.Itoa(x.Failed));
}