package encoding_helper;

import (
	hex "encoding/hex";
)

func ToString(data []byte) string {
	response := hex.EncodeToString(data);
	return response;
}

func ToBytes(data string) []byte {
	response, _ := hex.DecodeString(data);
	return response;
}