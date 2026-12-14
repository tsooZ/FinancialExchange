package storage

import "testing"

func TestStoreDelete(t *testing.T) {
	store := NewStore[string, int](2)
	store.Put("a", 1)

	if !store.Delete("a") {
		t.Fatal("existing key was not deleted")
	}
	if _, ok := store.Get("a"); ok {
		t.Fatal("deleted key is still present")
	}
	if store.Delete("missing") {
		t.Fatal("missing key was reported as deleted")
	}
}

func TestIndexedStorageDeleteKeepsOrder(t *testing.T) {
	store := NewIndexedStorage[string, int](3)
	store.Put("a", 1)
	store.Put("b", 2)
	store.Put("c", 3)

	store.Delete("b")
	ordered := store.Ordered()
	if len(ordered) != 2 || ordered[0] != 1 || ordered[1] != 3 {
		t.Fatalf("unexpected order after delete: %v", ordered)
	}
}
