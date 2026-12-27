package pokecache

type Cache struct {
	records map[string][]byte
}

func NewCache() Cache {
	newCache := Cache{
		records: map[string][]byte{},
	}

	return newCache
}

func (c *Cache) Add(key string, value []byte) error {
	c.records[key] = value

	return nil
}

func (c *Cache) Get(key string, value []byte) ([]byte, bool) {
	var record []byte

	record, ok := c.records[key]
	if !ok {
		return nil, ok
	}

	return record, true
}
