package main

import (
	repositories_caller_ut "golang/ut_persons/unittests/repositories/repositories_caller_ut";
	applications_caller_ut "golang/ut_persons/unittests/applications/applications_caller_ut";
	services_caller_ut "golang/ut_persons/unittests/services/services_caller_ut";
	communications_caller_ut "golang/ut_persons/unittests/communications/communications_caller_ut";
)

func main() {
	(new(repositories_caller_ut.RepositoriesCallerUT).Constructor()).Execute();
	(new(applications_caller_ut.ApplicationsCallerUT).Constructor()).Execute();
	(new(services_caller_ut.ServicesCallerUT).Constructor()).Execute();
	(new(communications_caller_ut.CommunicationsCallerUT).Constructor()).Execute();
}
