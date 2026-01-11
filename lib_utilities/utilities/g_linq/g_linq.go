package g_linq

import (
	g_linq_list "golang/lib_utilities/utilities/g_linq_list";
)

func From[T any](list []*T) *g_linq_list.GLinqList[T] {
	return new(g_linq_list.GLinqList[T]).Constructor(list)
}
