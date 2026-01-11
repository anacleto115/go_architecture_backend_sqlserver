package parameters;

const (
	NVarChar 	   = iota
	Int    		   = iota
	DateTime 	   = iota
	Bit 	   	   = iota
);

type Parameters struct {
	name			string;
	_type			int;
	value			any;
	direction		bool;
}

func (x *Parameters) Constructor(name string, _type int, value any, direction bool) *Parameters {
	x.name = name;
	x._type = _type;
	x.value = value;
	x.direction = direction;
	return x;
}

func (x *Parameters) GetName() string {
	return x.name;
}

func (x *Parameters) SetName(v string) {
	x.name = v;
}

func (x *Parameters) GetType() int {
	return x._type;
}

func (x *Parameters) SetType(v int) {
	x._type = v;
}

func (x *Parameters) GetValue() any {
	return x.value;
}

func (x *Parameters) SetValue(v any) {
	x.value = v;
}

func (x *Parameters) GetDirection() bool {
	return x.direction;
}

func (x *Parameters) SetDirection(v bool) {
	x.direction = v;
}