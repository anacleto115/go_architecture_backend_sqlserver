package message_ut;

import (
	i_message "golang/lib_domain_context/i_message";
)

type MessageUT struct {
	i_message.IMessage;
}

func (x *MessageUT) Constructor() *MessageUT {
	return x;
}

func (x *MessageUT) Show(value string, _type int) bool {
	return true;
}