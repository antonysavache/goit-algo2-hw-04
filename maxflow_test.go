package main

import "testing"

func TestLogisticsMaxFlow(t *testing.T) {
	graph := BuildLogisticsGraph()
	maxFlow, steps := graph.EdmondsKarp(sourceNode, sinkNode)

	if maxFlow != 115 {
		t.Fatalf("expected max flow 115, got %d", maxFlow)
	}
	if steps[len(steps)-1].Total != 115 {
		t.Fatalf("expected last total 115, got %d", steps[len(steps)-1].Total)
	}
}

func TestTerminalShopTableTotals(t *testing.T) {
	graph := BuildLogisticsGraph()
	maxFlow, steps := graph.EdmondsKarp(sourceNode, sinkNode)
	table := TerminalShopTable(steps)

	terminal1Total := sumTerminal(table, "Термінал 1")
	terminal2Total := sumTerminal(table, "Термінал 2")

	if terminal1Total != 60 {
		t.Fatalf("expected terminal 1 total 60, got %d", terminal1Total)
	}
	if terminal2Total != 55 {
		t.Fatalf("expected terminal 2 total 55, got %d", terminal2Total)
	}
	if terminal1Total+terminal2Total != maxFlow {
		t.Fatalf("terminal totals do not match max flow")
	}
}

func sumTerminal(table map[string]map[string]int, terminal string) int {
	total := 0
	for _, flow := range table[terminal] {
		total += flow
	}
	return total
}
