package factory_repository;

import (
	i_factory "golang/lib_domain_context/i_factory";
	i_repository "golang/lib_domain_context/i_repository";
)

var IFactoryRepository i_factory.IFactory[i_repository.IRepository];

func Get(data map[string]any) i_repository.IRepository {
	if IFactoryRepository == nil {
		return nil;
	}
	return IFactoryRepository.Get(data);
}