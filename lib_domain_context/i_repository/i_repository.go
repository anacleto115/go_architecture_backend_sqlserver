package i_repository;

type IRepository interface {
	Select(data map[string]any) map[string]any;
	Insert(data map[string]any) map[string]any;
	Update(data map[string]any) map[string]any;
	Delete(data map[string]any) map[string]any;
}