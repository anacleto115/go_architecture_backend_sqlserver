package configuration;

import (
	i_configuration "golang/lib_domain_context/i_configuration";
)

type Configuration struct {
	i_configuration.IConfiguration
}

func (x *Configuration) Get(data string) string {
	return "server=localhost;user id=sa;password=*****;port=1433;database=db_persons;"; 
}