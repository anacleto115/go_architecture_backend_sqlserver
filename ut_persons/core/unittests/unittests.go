package unittests;

type UnitTests[T any] interface {
	GetEntity() *T;
	GetData() map[string]any;
	LoadSettings();
	LoadInterfaces(data map[string]any);
	AllExecute() (bool, error);
}
