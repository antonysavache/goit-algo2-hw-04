package main

import "testing"

func buildHomeworkTrie(t *testing.T) *Homework {
	t.Helper()

	trie := NewHomework()
	words := []string{"apple", "application", "banana", "cat"}
	for index, word := range words {
		if err := trie.Put(word, index); err != nil {
			t.Fatalf("put failed: %v", err)
		}
	}
	return trie
}

func TestCountWordsWithSuffix(t *testing.T) {
	trie := buildHomeworkTrie(t)

	cases := map[string]int{
		"e":       1,
		"ion":     1,
		"a":       1,
		"at":      1,
		"missing": 0,
	}

	for pattern, expected := range cases {
		got, err := trie.CountWordsWithSuffix(pattern)
		if err != nil {
			t.Fatalf("unexpected error for %q: %v", pattern, err)
		}
		if got != expected {
			t.Fatalf("suffix %q: expected %d, got %d", pattern, expected, got)
		}
	}
}

func TestHasPrefix(t *testing.T) {
	trie := buildHomeworkTrie(t)

	cases := map[string]bool{
		"app": true,
		"bat": false,
		"ban": true,
		"ca":  true,
	}

	for prefix, expected := range cases {
		got, err := trie.HasPrefix(prefix)
		if err != nil {
			t.Fatalf("unexpected error for %q: %v", prefix, err)
		}
		if got != expected {
			t.Fatalf("prefix %q: expected %t, got %t", prefix, expected, got)
		}
	}
}

func TestTrieCaseSensitive(t *testing.T) {
	trie := NewHomework()
	must(trie.Put("Apple", 1))
	must(trie.Put("application", 2))

	assertPrefix(t, trie, "App", true)
	assertPrefix(t, trie, "app", true)
	assertPrefix(t, trie, "APP", false)
	assertSuffix(t, trie, "le", 1)
	assertSuffix(t, trie, "LE", 0)
}

func TestInvalidInput(t *testing.T) {
	trie := buildHomeworkTrie(t)

	if _, err := trie.CountWordsWithSuffix(""); err == nil {
		t.Fatalf("expected error for empty suffix")
	}
	if _, err := trie.HasPrefix(""); err == nil {
		t.Fatalf("expected error for empty prefix")
	}
	if err := trie.Put("", 1); err == nil {
		t.Fatalf("expected error for empty key")
	}
}

func assertPrefix(t *testing.T, trie *Homework, prefix string, expected bool) {
	t.Helper()
	got, err := trie.HasPrefix(prefix)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != expected {
		t.Fatalf("prefix %q: expected %t, got %t", prefix, expected, got)
	}
}

func assertSuffix(t *testing.T, trie *Homework, suffix string, expected int) {
	t.Helper()
	got, err := trie.CountWordsWithSuffix(suffix)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != expected {
		t.Fatalf("suffix %q: expected %d, got %d", suffix, expected, got)
	}
}
