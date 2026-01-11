package i_screen;

type IScreen interface {
	Loading(action int);
	MoveFocus();
	Change(data map[string]any);
}