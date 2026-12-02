package timeago

var (
	// cacheVersion is incremented every time the cache is cleared. It is
	// protected by cacheMu. A Parse call stores a language set in the cache
	// only if the version did not change since the call started, so a call
	// that used an old configuration can't repopulate a cleared cache.
	cacheVersion uint64

	// cachedJsonRes saves parsed JSON translations to prevent
	// parsing the same JSON file multiple times.
	cachedJsonRes = map[string]*LangSet{}
)

func clearCache() {
	cacheMu.Lock()
	cachedJsonRes = map[string]*LangSet{}
	cacheVersion++
	cacheMu.Unlock()
}

func currentCacheVersion() uint64 {
	cacheMu.RLock()
	defer cacheMu.RUnlock()

	return cacheVersion
}
