package i_parser;

type IParser[T any] interface {
	CreateEntity(ItemArray []any) T;
	ToEntity(data map[string]any) T;
	ToDictionary(entity T) map[string]any;
	Validate(entity T) bool;
}