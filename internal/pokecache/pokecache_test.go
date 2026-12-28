package pokecache

import (
	"fmt"
	"testing"
	"time"
)

type inputData struct {
	key   string
	value []byte
}

type testCase struct {
	input    inputData
	expected []byte
}

type timeTestCase struct {
	condition string
	interval  time.Duration
}

var tickerInterval = 5 * time.Second
var keys = []string{
	"http://example.com/api/v1/path1",
	"http://example.com/api/v1/path2",
	"http://example.com/api/v1/path2",
}

var values = [][]byte{
	[]byte(`
			"count": 1233,
			"nextUrl": http://example.com/api/v1/path2",
			"previousUrl": null,
			"results": [{"name": place, "url": http:example.com/api/v1/places_place},]`,
	),
	[]byte(`
			"count": 1233,
			"nextUrl": http://example.com/api/v1/path3",
			"previousUrl": http://example.com/api/v1/path1,
			"results": [{"name": home, "url": http:example.com/api/v1/places_home},]`,
	),
	[]byte(`
			"count": 1233,
			"nextUrl": http://example.com/api/v1/pathz",
			"previousUrl": http://example.com/api/v1/pathx,
			"results": [{"name": home, "url": http:example.com/api/v1/places_y},]`,
	),
}

var getTests = []string{"Hit", "Miss"}

func TestAdd(t *testing.T) {
	cache := NewCache(tickerInterval)
	tests := []testCase{
		{
			input:    inputData{key: keys[0], value: values[0]},
			expected: values[0],
		},
		{
			input:    inputData{key: keys[1], value: values[1]},
			expected: values[1],
		},
		{
			input:    inputData{key: keys[2], value: values[2]},
			expected: values[2],
		},
	}

	for _, test := range tests {
		cache.Add(test.input.key, test.input.value)
		value, ok := cache.records[test.input.key]

		if !ok {
			t.Errorf("Expected: %s\nGot: %s", test.expected, value.val)
		}
	}
}

func TestGet(t *testing.T) {
	cache := NewCache(tickerInterval)
	for idx, value := range values {
		cache.Add(keys[idx], value)
	}

	for _, scenario := range getTests {
		switch scenario {
		case "Hit":
			value, _ := cache.Get(keys[0])
			if string(value) != string(values[0]) {
				t.Errorf("Cache hit test expected: %s\nGot: %s", values[0], cache.records[keys[0]].val)
			}
		case "Miss":
			value, ok := cache.Get("http://non.existent.com")
			if ok {
				t.Errorf("Cache miss test expected: nil\nGot: %v", value)
			}
		}
	}
}

func TestReapLoop(t *testing.T) {
	loopTestInterval := 3 * time.Second
	tests := []timeTestCase{
		timeTestCase{condition: "Lives", interval: 1 * time.Second},
		timeTestCase{condition: "Dies", interval: 1 * time.Second},
	}

	for _, testCase := range tests {
		switch testCase.condition {
		case "Lives":
			cache := NewCache(loopTestInterval)
			for idx, key := range keys {
				cache.Add(key, values[idx])
				time.Sleep(testCase.interval)
				_, ok := cache.Get(key)
				if !ok {
					t.Errorf("Expected entry %s to exist in cache after %d milliseconds\n", key, testCase.interval)
				}
			}
		case "Dies":
			cache := NewCache(loopTestInterval)
			for idx, key := range keys {
				cache.Add(key, values[idx])
				time.Sleep(loopTestInterval * 2)
				value, ok := cache.Get(key)
				if ok && string(value) == string(values[idx]) {
					fmt.Println(len(cache.records))
					fmt.Println(string(value))
					t.Errorf("Expected entry %s to not exist in cache after %d milliseconds\n", key, loopTestInterval+loopTestInterval)
				}
			}
		}
	}

}
