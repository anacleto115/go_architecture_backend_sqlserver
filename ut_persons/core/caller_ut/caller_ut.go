package caller_ut;

type CallerUT struct {
	Succeed			int;
	Failed			int;
	Count			int;
}

func (x *CallerUT) Constructor() *CallerUT {
	x.Count = 0;
	x.Failed = 0;
	x.Succeed = 0;
	return x;
}

func (x *CallerUT) Execute() {
	
}

func (x *CallerUT) Process(executed int) {
	x.Count++;
	if (executed == 0) {
		x.Failed++;
		return;
	}
	x.Succeed++;
}