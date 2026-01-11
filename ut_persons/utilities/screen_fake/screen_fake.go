package screen_fake;

import (
	i_screen "golang/lib_domain_context/i_screen";
)

type ScreenFake struct {
	i_screen.IScreen;
}

func (x *ScreenFake) Constructor() *ScreenFake {
	return x;
}

func (x *ScreenFake)Loading(action int) {
	
}

func (x *ScreenFake)MoveFocus(){
	
}

func (x *ScreenFake)Change(data map[string]any){
	
}