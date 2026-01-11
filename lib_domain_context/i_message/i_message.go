package i_message;

import (
	//message "golang/lib_domain_context/message";
)

type IMessage interface {
	Show(value string, _type int) bool;
}

var iMessage IMessage;

func Set(_iMessage IMessage) {
	iMessage = _iMessage;
}

func Show(value string, _type int) bool {
	if iMessage == nil {
		return false;
	}
	return iMessage.Show(value, _type);
}