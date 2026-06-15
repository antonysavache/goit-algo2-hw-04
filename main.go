package main

import (
	"fmt"
	"strings"
)

func main() {
	runMaxFlowDemo()
	fmt.Println()
	runTrieDemo()
}

func runMaxFlowDemo() {
	graph := BuildLogisticsGraph()
	maxFlow, steps := graph.EdmondsKarp(sourceNode, sinkNode)
	table := TerminalShopTable(steps)

	fmt.Printf("Максимальний потік: %d\n", maxFlow)
	fmt.Println("\nКроки алгоритму Едмондса-Карпа:")
	for index, step := range steps {
		fmt.Printf(
			"%2d. %s: +%d (разом %d)\n",
			index+1,
			strings.Join(step.Path, " -> "),
			step.Flow,
			step.Total,
		)
	}

	fmt.Println("\nТермінал,Магазин,Фактичний потік")
	for _, terminal := range SortedTerminals() {
		for _, shop := range SortedShops() {
			fmt.Printf("%s,%s,%d\n", terminal, shop, table[terminal][shop])
		}
	}
}

func runTrieDemo() {
	trie := NewHomework()
	words := []string{"apple", "application", "banana", "cat"}
	for index, word := range words {
		must(trie.Put(word, index))
	}

	assertInt(countWordsWithSuffix(trie, "e"), 1)
	assertInt(countWordsWithSuffix(trie, "ion"), 1)
	assertInt(countWordsWithSuffix(trie, "a"), 1)
	assertInt(countWordsWithSuffix(trie, "at"), 1)

	assertBool(hasPrefixInTrie(trie, "app"), true)
	assertBool(hasPrefixInTrie(trie, "bat"), false)
	assertBool(hasPrefixInTrie(trie, "ban"), true)
	assertBool(hasPrefixInTrie(trie, "ca"), true)

	fmt.Println("All Trie checks passed.")
}

func countWordsWithSuffix(trie *Homework, suffix string) int {
	value, err := trie.CountWordsWithSuffix(suffix)
	must(err)
	return value
}

func hasPrefixInTrie(trie *Homework, prefix string) bool {
	value, err := trie.HasPrefix(prefix)
	must(err)
	return value
}

func assertInt(value int, expected int) {
	if value != expected {
		panic(fmt.Sprintf("expected %d, got %d", expected, value))
	}
}

func assertBool(value bool, expected bool) {
	if value != expected {
		panic(fmt.Sprintf("expected %t, got %t", expected, value))
	}
}
