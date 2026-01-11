package i_caller;

type ICaller interface {
	Execute(data map[string]any) map[string]any;
}