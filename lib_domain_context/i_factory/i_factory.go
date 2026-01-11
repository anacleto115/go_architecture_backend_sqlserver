package i_factory;

type IFactory[T any] interface {
	Get(data map[string]any) T;
}