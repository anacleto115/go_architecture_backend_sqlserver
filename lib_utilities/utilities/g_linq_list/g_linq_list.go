package g_linq_list

import (
	"sort"
)  

type GLinqList[T any] struct {
	listGeneric []*T;
}

func (x *GLinqList[T]) Constructor(list []*T) *GLinqList[T] {
	return &GLinqList[T]{listGeneric: list}
}

func (x *GLinqList[T]) ToList() []*T {
	return x.listGeneric
}
func (x *GLinqList[T]) ToArray() []*T {
	return x.listGeneric
}

func (x *GLinqList[T]) Where(expresion func(x T) bool) *GLinqList[T] {
	var response []*T = []*T{}
	for _, item := range x.listGeneric {
		if expresion != nil && !expresion(*item) {
			continue
		}
		response = append(response, item)
	}
	return &GLinqList[T]{listGeneric: response}
}

func (x *GLinqList[T]) Select(expresion func(x T) bool) []bool {
	var response []bool = []bool{}
	for _, item := range x.listGeneric {
		if expresion != nil && !expresion(*item) {
			response = append(response, false)
			continue
		}
		response = append(response, true)
	}
	return response
}

func (x *GLinqList[T]) SelectMany(expresion func(x T) *T) []*T {
	var response []*T = []*T{}
	for _, item := range x.listGeneric {
		response = append(response, expresion(*item))
	}
	return response
}

func (x *GLinqList[T]) OrderBy(expresion func(x1 T, x2 T) bool) []*T {
	var temp []*T = []*T{}
	temp = append(temp, x.listGeneric...)
	sort.Slice(temp, func(i, j int) bool {
		return expresion(*temp[i], *temp[j])
	})
	return temp
}

func (x *GLinqList[T]) OrderByDescending(expresion func(x1 T, x2 T) bool) []*T {
	var temp []*T = []*T{}
	temp = append(temp, x.listGeneric...)
	sort.Slice(temp, func(i, j int) bool {
		return expresion(*temp[j], *temp[i])
	})
	return temp
}

func (x *GLinqList[T]) Join(list []*T) []*T {
	var temp []*T = []*T{}
	temp = append(x.listGeneric, list...)
	return temp
}

func (x *GLinqList[T]) GroupBy(expresion func(x T) string) map[string]any {
	var response map[string]any = make(map[string]any, 0)
	for _, item := range x.listGeneric {
		var key = expresion(*item)
		if response[key] == nil {
			response[key] = []T{}
		}
		var temp = response[key].([]*T)
		temp = append(temp, item)
	}
	return response
}

func (x *GLinqList[T]) ToLookup(expresion func(x T) int) map[int]any {
	var response map[int]any = make(map[int]any, 0)
	for _, item := range x.listGeneric {
		var key = expresion(*item)
		if response[key] == nil {
			response[key] = [](interface{}){}
		}
		var temp = response[key].([]interface{})
		temp = append(temp, item)
	}
	return response
}

func (x *GLinqList[T]) Take(size int) *GLinqList[T] {
	var response []*T = []*T{}
	var count int = 0
	for _, item := range x.listGeneric {
		count++
		response = append(response, item)
		if count >= size {
			break
		}
	}
	return &GLinqList[T]{listGeneric: response}
}

func (x *GLinqList[T]) Skip(size int) *GLinqList[T] {
	var response []*T = []*T{}
	var count int = 0
	for _, item := range x.listGeneric {
		count++
		if count <= size {
			continue
		}
		response = append(response, item)
	}
	return &GLinqList[T]{listGeneric: response}
}

func (x *GLinqList[T]) TakeWhile(expresion func(x T) bool) *GLinqList[T] {
	return x.Where(expresion)
}

func (x *GLinqList[T]) SkipWhile(expresion func(x T) bool) *GLinqList[T] {
	var response []*T = []*T{}
	for _, item := range x.listGeneric {
		if expresion(*item) {
			continue
		}
		response = append(response, item)
	}
	return &GLinqList[T]{listGeneric: response}
}

func (x *GLinqList[T]) Union(list []*T) []*T {
	return x.Join(list)
}

func (x *GLinqList[T]) Distinct() *GLinqList[T] {
	var keys map[any]bool = make(map[any]bool)
	temp := []*T{}
	for _, entry := range x.listGeneric {
		if _, value := keys[entry]; !value {
			keys[entry] = true
			temp = append(temp, entry)
		}
	}
	return &GLinqList[T]{listGeneric: temp}
}

func (x *GLinqList[T]) Intersect(list []*T) []*T {
	var temp []*T = []*T{}
	for _, item := range x.listGeneric {
		for _, sub := range list {
			if item != sub {
				continue
			}
			temp = append(temp, item)
		}
	}
	return temp
}

func (x *GLinqList[T]) Except(list []*T) []*T {
	var temp []*T = []*T{}
	for _, item := range x.listGeneric {
		for _, sub := range list {
			if item == sub {
				continue
			}
			temp = append(temp, item)
		}
	}
	return temp
}

func (x *GLinqList[T]) Any(expresion func(x T) bool) bool {
	var temp = x.FirstOrDefault(expresion);
	if &temp != nil {
		return true;
	}
	return false;
}

func (x *GLinqList[T]) Index(expresion func(x T) bool) int {
	var count = 0; 
	var index = -1; 
	if expresion == nil {
		return index;
	}
	for _, item := range x.listGeneric {
		if expresion(*item) {
			index = count;
			break;
		}
		count++
	}
	return index;
}

func (x *GLinqList[T]) First(expresion func(x T) bool) *T {
	return x.FirstOrDefault(expresion)
}

func (x *GLinqList[T]) FirstOrDefault(expresion func(x T) bool) *T {
	for _, item := range x.listGeneric {
		if expresion == nil || expresion(*item) {
			return item
		}
	}
	return nil
}

func (x *GLinqList[T]) Last(expresion func(x T) bool) *T {
	return x.LastOrDefault(expresion)
}

func (x *GLinqList[T]) LastOrDefault(expresion func(x T) bool) *T {
	for count := len(x.listGeneric) - 1; count >= 0; count-- {
		var item = x.listGeneric[count]
		if expresion == nil || expresion(*item) {
			return item
		}
	}
	return nil
}

func (x *GLinqList[T]) ElementAt(value int) *T {
	return x.ElementAtDefault(value)
}

func (x *GLinqList[T]) ElementAtDefault(value int) *T {
	return x.listGeneric[value]
}

func (x *GLinqList[T]) Single(expresion func(x T) bool) *T {
	return x.SingleOrDefault(expresion)
}

func (x *GLinqList[T]) SingleOrDefault(expresion func(x T) bool) *T {
	var temp *T = nil
	for _, item := range x.listGeneric {
		if expresion == nil || expresion(*item) {
			if &temp != nil {
				return nil
			}
			temp = item
		}
	}
	return temp
}

func (x *GLinqList[T]) Count(expresion func(x T) bool) int {
	return len(x.Where(expresion).ToList())
}

func (x *GLinqList[T]) Sum(expresion func(x T) float64) float64 {
	var result float64 = 0
	for _, item := range x.listGeneric {
		result += expresion(*item)
	}
	return result
}

func (x *GLinqList[T]) Min(expresion func(x T) float64) float64 {
	var result float64 = 0
	var min float64 = expresion(*x.listGeneric[0])
	for _, item := range x.listGeneric {
		result = expresion(*item)
		if min < result {
			continue
		}
		min = result
	}
	return min
}

func (x *GLinqList[T]) Max(expresion func(x T) float64) float64 {
	var result float64 = 0
	var max float64 = expresion(*x.listGeneric[0])
	for _, item := range x.listGeneric {
		result = expresion(*item)
		if result < max {
			continue
		}
		max = result
	}
	return max
}

func (x *GLinqList[T]) Average(expresion func(x T) float64) float64 {
	var result float64 = 0
	for _, item := range x.listGeneric {
		result += expresion(*item)
	}
	return result / float64(len(x.listGeneric))
}

func (x *GLinqList[T]) ToDictionary(expresion func(x T) string) map[string]any {
	var response map[string]any = make(map[string]any, 0)
	for _, item := range x.listGeneric {
		response[expresion(*item)] = *item
	}
	return response
}
