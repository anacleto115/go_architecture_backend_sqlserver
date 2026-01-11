package configuration;

import (
	i_configuration "golang/lib_domain_context/i_configuration";
)

type Configuration struct {
	i_configuration.IConfiguration;
}

func (x *Configuration) Constructor() *Configuration {
	return x;
}

func (x *Configuration) Get(key string) string {
	return "server=localhost\\INS2019;user id=sa;password=ATSCI8915!+;port=1433;database=db_persons;";
}