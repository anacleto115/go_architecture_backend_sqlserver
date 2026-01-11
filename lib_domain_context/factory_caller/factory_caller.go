package factory_caller;

import (
	i_factory "golang/lib_domain_context/i_factory";
	i_caller "golang/lib_domain_context/i_caller";
)

var IFactoryCaller i_factory.IFactory[i_caller.ICaller];

func Get(data map[string]any) i_caller.ICaller {
	if IFactoryCaller == nil {
		return nil;
	}
	return IFactoryCaller.Get(data);
}