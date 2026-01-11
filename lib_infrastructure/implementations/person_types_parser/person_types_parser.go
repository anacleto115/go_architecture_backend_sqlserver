package person_types_parser;

import (
	convert "golang/lib_utilities/utilities/convert";
	i_parser "golang/lib_domain_context/i_parser";
	person_types "golang/lib_domain_entities/models/person_types";
)

type PersonTypesParser struct {
	i_parser.IParser[*person_types.PersonTypes];
}

func (x *PersonTypesParser) Constructor() *PersonTypesParser {
	return x;
}

func (x *PersonTypesParser) CreateEntity(ItemArray []any) *person_types.PersonTypes {
	var entity = new(person_types.PersonTypes).Constructor();
	entity.SetId(ItemArray[0].(int64));
	if ItemArray[1] != nil {
		entity.SetName(ItemArray[1].(string));
	}
	return entity;
}
 
func (x *PersonTypesParser) ToEntity(data map[string]any) *person_types.PersonTypes {
	var entity = new(person_types.PersonTypes).Constructor();
	entity.SetId(convert.ToInt(data["Id"]));
	if data["Name"] != nil {
		entity.SetName(data["Name"].(string));
	}
	return entity;
}
 
func (x *PersonTypesParser) ToDictionary(entity *person_types.PersonTypes) map[string]any {
	var response = make(map[string]any, 0);
	response["Id"] = entity.GetId();
	if entity.GetName() != "" {
		response["Name"] = entity.GetName();
	}
	return response;
}
 
func (x *PersonTypesParser) Validate(entity *person_types.PersonTypes) bool {
	if entity.GetName() == "" {
		return false;
	}
	return true;
}