package main

import (
	"errors"
	"fmt"
	"strings"
)

type TrieNode struct {
	Children     map[rune]*TrieNode
	Value        any
	IsEnd        bool
	SubtreeWords int
}

type Trie struct {
	Root *TrieNode
}

type Homework struct {
	Trie
	reversed Trie
}

func NewTrie() Trie {
	return Trie{Root: NewTrieNode()}
}

func NewTrieNode() *TrieNode {
	return &TrieNode{Children: make(map[rune]*TrieNode)}
}

func NewHomework() *Homework {
	return &Homework{
		Trie:     NewTrie(),
		reversed: NewTrie(),
	}
}

func (t *Trie) Put(key string, value any) error {
	if err := validatePattern("key", key); err != nil {
		return err
	}

	node := t.Root
	path := []*TrieNode{node}
	for _, char := range key {
		if node.Children[char] == nil {
			node.Children[char] = NewTrieNode()
		}
		node = node.Children[char]
		path = append(path, node)
	}

	isNewWord := !node.IsEnd
	node.IsEnd = true
	node.Value = value

	if isNewWord {
		for _, item := range path {
			item.SubtreeWords++
		}
	}

	return nil
}

func (t *Trie) Get(key string) (any, bool, error) {
	if err := validatePattern("key", key); err != nil {
		return nil, false, err
	}

	node := t.findNode(key)
	if node == nil || !node.IsEnd {
		return nil, false, nil
	}
	return node.Value, true, nil
}

func (t *Trie) Contains(key string) (bool, error) {
	_, ok, err := t.Get(key)
	return ok, err
}

func (t *Trie) findNode(pattern string) *TrieNode {
	node := t.Root
	for _, char := range pattern {
		node = node.Children[char]
		if node == nil {
			return nil
		}
	}
	return node
}

func (h *Homework) Put(key string, value any) error {
	if err := h.Trie.Put(key, value); err != nil {
		return err
	}
	return h.reversed.Put(reverseRunes(key), value)
}

func (h *Homework) CountWordsWithSuffix(pattern string) (int, error) {
	if err := validatePattern("pattern", pattern); err != nil {
		return 0, err
	}

	node := h.reversed.findNode(reverseRunes(pattern))
	if node == nil {
		return 0, nil
	}
	return node.SubtreeWords, nil
}

func (h *Homework) HasPrefix(prefix string) (bool, error) {
	if err := validatePattern("prefix", prefix); err != nil {
		return false, err
	}

	node := h.findNode(prefix)
	return node != nil && node.SubtreeWords > 0, nil
}

func validatePattern(name, value string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("argument name must not be empty")
	}
	if value == "" {
		return fmt.Errorf("%s must not be empty", name)
	}
	return nil
}

func reverseRunes(value string) string {
	runes := []rune(value)
	for left, right := 0, len(runes)-1; left < right; left, right = left+1, right-1 {
		runes[left], runes[right] = runes[right], runes[left]
	}
	return string(runes)
}

func hasPrefix(value, prefix string) bool {
	return strings.HasPrefix(value, prefix)
}
