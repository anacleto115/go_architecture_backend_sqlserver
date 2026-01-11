package person_types_repository;

import (
	parameters "golang/lib_data_core/core/parameters";
	repository "golang/lib_data_context/core/repository";
	person_types "golang/lib_domain_entities/models/person_types";
	person_types_parser "golang/lib_infrastructure/implementations/person_types_parser";
	i_person_types_repository "golang/lib_data_core/interfaces/i_person_types_repository";
)

type PersonTypesRepository struct {
	*repository.Repository[*person_types.PersonTypes];
	i_person_types_repository.IPersonTypesRepository;
}

func (x *PersonTypesRepository) Constructor(data map[string]any) *PersonTypesRepository {
	x.Repository = new(repository.Repository[*person_types.PersonTypes]).Constructor();
	x.Repository.Parser = new(person_types_parser.PersonTypesParser).Constructor();
	x.IPersonTypesRepository = x;
	return x;
}

func (x *PersonTypesRepository) Select(data map[string]any) map[string]any {
	var response = make(map[string]any, 0);
	var parameters []*parameters.Parameters = []*parameters.Parameters{};
	data["Parameters"] = parameters;
	data["Procedure"] = "sp_select_per_types";
	response = x.Repository.Execute(data);
	if response == nil {
		response = make(map[string]any, 0);
		response["Error"] = "lbNoAnswerDB";
		return response;
	}
	if response["Error"] != nil {
		return response;
	}
	response["Response"] = "OK";
	return response;
}

func (x *PersonTypesRepository) Insert(data map[string]any) map[string]any {
	data["Error"] = "NotImplemented";
	return data;
}

func (x *PersonTypesRepository) Update(data map[string]any) map[string]any {
	data["Error"] = "NotImplemented";
	return data;
}

func (x *PersonTypesRepository) Delete(data map[string]any) map[string]any {
	data["Error"] = "NotImplemented";
	return data;
}