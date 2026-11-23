package pokecache

import (
	"testing"
	"time"
)

// `go test ./...` at repo root

// improvement(s):
// use %q instead of %s to print the value in quotes; makes empty or whitespace values easy to spot
// `[]byte("Hi")` does the conversion for me... i.e., that is equal to `[]byte{0x48, 0x69}`; the {} refers to "composite literals"

// add a value, get it back, and check it matches
func TestAddRetrieveMatch(t *testing.T) {
	// interval := time.Duration.Seconds(5) // another very fun GOTCHA
	// interpreted as: *drooling* "5? after inspection, 5 means 5 nanoseconds" *more drooling*
	// time.Duration.Seconds == "unbound method expression", valid but not best practice

	interval := 5 * time.Second
	// c := NewCache(interval)
	c := NewCache(time.Duration(interval))

	key1Value := []byte{0x48, 0x65, 0x6C, 0x6C, 0x6F}          // "Hello" in ASCII
	newKey1Value := []byte{0x48, 0x65, 0x6C, 0x6C, 0x6F, 0x21} // "Hello!" in ASCII

	c.Add("key1", key1Value)
	value1, ok1 := c.Get("key1")
	if !ok1 {
		t.Fatalf("failed to add 'Hello' to key 'key1'")
	}
	// if value != []byte{0x48, 0x65, 0x6C, 0x6C, 0x6F} { // `==` doesnt work on slices
	if string(value1) != string(key1Value) {
		t.Errorf("expected 'Hello', got: %s", string(value1))
	}

	// add the same key twice and check that the second value wins
	c.Add("key1", newKey1Value)
	value2, ok2 := c.Get("key1")
	if !ok2 {
		t.Fatalf("failed to add 'Hello!' to key 'key1'")
	}
	if string(value2) != string(newKey1Value) {
		t.Errorf("expected 'Hello!', got: %s", string(value2))
	}
}

// get a missing key and check for false
func TestGetFalseForMissingKey(t *testing.T) {
	interval := 5 * time.Second

	c := NewCache(time.Duration(interval))
	_, ok := c.Get("key1")
	if ok {
		t.Errorf("obtained a key that does not exist")
	}
}

// add two different keys and check that both survive
func TestAddNewKey(t *testing.T) {
	interval := 5 * time.Second

	c := NewCache(time.Duration(interval))
	key1 := []byte{0x46, 0x69, 0x72, 0x73, 0x74}       // "First"
	key2 := []byte{0x53, 0x65, 0x63, 0x6f, 0x6e, 0x64} // "Second"

	c.Add("key1", key1)
	c.Add("key2", key2)

	value1, ok1 := c.Get("key1")
	value2, ok2 := c.Get("key2")

	if !ok1 {
		t.Fatalf("failed to add 'key1' key")
	}
	if string(key1) != string(value1) {
		t.Errorf("expected 'First', got: %s", value1)
	}

	if !ok2 {
		t.Fatalf("failed to add 'key2' key")
	}
	if string(key2) != string(value2) {
		t.Errorf("expected 'Second', got: %s", value2)
	}
}

// check fresh entries stay available + old entries are removed
func TestReapLoop(t *testing.T) {
	// interval := time.Duration.Seconds(5)
	// c := NewCache(time.Duration(interval))
	// >> do not use time.Duration.UNIT syntax <<
	baseTime := 5 * time.Millisecond
	waitTime := baseTime + 5*time.Millisecond
	c := NewCache(baseTime)

	c.Add("key1", []byte("val1"))
	_, ok1 := c.Get("key1")
	if !ok1 {
		t.Fatalf("failed to retrieve 'key1' key")
	}

	// c.reapLoop(time.Duration(interval))
	// reapLoop is already running via NewCache as a goroutine
	time.Sleep(waitTime)
	_, ok2 := c.Get("key1")
	if ok2 {
		t.Fatalf("stale entry should have been deleted")
	}
}
