package factory_application;

import (
	i_factory "golang/lib_domain_context/i_factory";
	i_application "golang/lib_domain_context/i_application";
)

var IFactoryApplication i_factory.IFactory[i_application.IApplication];

func Get(data map[string]any) i_application.IApplication {
	if IFactoryApplication == nil {
		return nil;
	}
	return IFactoryApplication.Get(data);
}