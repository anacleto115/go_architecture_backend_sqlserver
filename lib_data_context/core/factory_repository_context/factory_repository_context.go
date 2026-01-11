package factory_repository_context;

import (
	i_factory "golang/lib_domain_context/i_factory";
	enumerables "golang/lib_domain_context/enumerables";
	i_repository "golang/lib_domain_context/i_repository";
	person_types_repository "golang/lib_data_context/implementations/person_types_repository";
)

type FactoryRepositoryContext struct {
	i_factory.IFactory[i_repository.IRepository];
}

func (x *FactoryRepositoryContext) Get(data map[string]any) i_repository.IRepository {
	var _type = data["Type"].(int);	
	switch {
	case _type == enumerables.PersonTypes:
		return new(person_types_repository.PersonTypesRepository).Constructor(data);
	default:
		return nil;
	}
}