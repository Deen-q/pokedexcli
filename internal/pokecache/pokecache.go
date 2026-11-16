package pokecache

// import using `import "pokedexcli/internal/pokecache"` I think

// blueprint = doesnt build anything -> define/build it elsewhere
type Cache struct {
	cache map[string][]byte
}

// proving it works with tests only, not touching the previous logic at all. for now
func NewCache() *Cache {
	// ch := Cache{}
	// ch := make(map[string][]byte)
	// THANK YOU SYNTAX: the only way to make an instance AND satisfy the return type...
	// a maps default is the exception i.e., "no cabinet/hash map"
	ch := Cache{
		cache: make(map[string][]byte), // repeating the type is NORMAL
	}
	return &ch
}

// working with bytes would mean I would need to make a new GET request to API, and NOT io.ReadAll the data?
// also unsure how OR if I'm supposed to grab the existing cfg map in main.go. but we're in a different package??

func (c *Cache) Add(key string, val []byte) {
	// "adding existing key replaces its value"
	c.cache[key] = val
}

func (c *Cache) Get(key string) ([]byte, bool) {
	// "return stored bytes and true when key exists"
	// "or nil and false when it doesnt"

	// WHERE/HOW AM I ACCESSING THE THIS NEW CACHE?????????????????
	// cache, ok := c[key]
	cache, ok := c.cache[key]
	if !ok {
		return nil, false
	} else {
		return cache, true
	}
}
