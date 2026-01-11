package i_application;

type IApplication interface {
	Load(data map[string]any) map[string]any;
	Select(data map[string]any) map[string]any;
	Insert(data map[string]any) map[string]any;
	Update(data map[string]any) map[string]any;
	Delete(data map[string]any) map[string]any;
}