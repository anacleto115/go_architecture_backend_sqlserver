package person_types;

import (
	i_entities "golang/lib_domain_context/i_entities";
)

type PersonTypes struct {
	i_entities.IEntities;
	id			int64;
	name		string;
}

func (x *PersonTypes) Constructor() *PersonTypes {
	x.IEntities = x;
	return x;
}

func (x *PersonTypes) GetId() int64 {
	return x.id;
}

func (x *PersonTypes) SetId(v int64) {
	x.id = v;
}

func (x *PersonTypes) GetName() string {
	return x.name;
}

func (x *PersonTypes) SetName(v string) {
	x.name = v;
}

func (x *PersonTypes) Get_Id() int64 {
	return x.id;
}
func (x *PersonTypes) GetClone() any {
	var copy = new(PersonTypes);
	copy.id = x.id;
	copy.name = x.name;
	return copy;
}