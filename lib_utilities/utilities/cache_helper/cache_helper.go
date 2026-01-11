package cache_helper;

type ICacheHelper interface {
	Add(key string, value any);
	Instance();
	Contains(key string) bool;
	Get(key string) any;
	Remove(key string);
}

type CacheDictionary struct {
	ICacheHelper;
	data			map[string]any;
}

func (x *CacheDictionary) Add(key string, value any) {
	x.Instance();
	x.data[key] = value;
}

func (x *CacheDictionary) Instance() {
	if x.data != nil {
		return;
	}
	x.data = make(map[string]any, 0);
}

func (x *CacheDictionary) Contains(key string) bool {
	x.Instance();
	if x.data[key] != nil {
		return true;
	}
	return false;
}

func (x *CacheDictionary) Get(key string) any {
	x.Instance();
	if !x.Contains(key) {
		return nil;
	}
	return x.data[key];
}

func (x *CacheDictionary) Remove(key string) {
	x.Instance();
	if !x.Contains(key) {
		return;
	}
	delete(x.data, key);
}

var iCacheHelper ICacheHelper;

func Add(key string, value any) {
	CreateInstance(nil);
	iCacheHelper.Add(key, value);
}

func CreateInstance(i_CacheHelper ICacheHelper) {
	if iCacheHelper != nil {
		return;
	}
	if iCacheHelper != nil {
		iCacheHelper = i_CacheHelper;
	} else if iCacheHelper == nil {
		iCacheHelper = new(CacheDictionary);
	}
}

func Contains(key string) bool {
	CreateInstance(nil);
	return iCacheHelper.Contains(key);
}

func Get(key string) any {
	CreateInstance(nil);
	return iCacheHelper.Get(key);
}

func Remove(key string) {
	CreateInstance(nil);
	iCacheHelper.Remove(key);
}