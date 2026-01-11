package i_loghelper;

type ILogHelper interface {
	Log(exception error);
}

var iLogHelper ILogHelper;

func Set(_iLogHelper ILogHelper) {
	iLogHelper = _iLogHelper;
}

func Log(exception error) {
	if iLogHelper == nil {
		return;
	}
	iLogHelper.Log(exception);
}