package main

import (
	"fmt"
	"math"
)

const (
	sourceNode = "Джерело"
	sinkNode   = "Сток"
)

type Edge struct {
	From     string
	To       string
	Capacity int
}

type FlowStep struct {
	Path  []string
	Flow  int
	Total int
}

type MaxFlowGraph struct {
	graph    map[string][]string
	capacity map[string]map[string]int
}

var logisticsEdges = []Edge{
	{"Термінал 1", "Склад 1", 25},
	{"Термінал 1", "Склад 2", 20},
	{"Термінал 1", "Склад 3", 15},
	{"Термінал 2", "Склад 3", 15},
	{"Термінал 2", "Склад 4", 30},
	{"Термінал 2", "Склад 2", 10},
	{"Склад 1", "Магазин 1", 15},
	{"Склад 1", "Магазин 2", 10},
	{"Склад 1", "Магазин 3", 20},
	{"Склад 2", "Магазин 4", 15},
	{"Склад 2", "Магазин 5", 10},
	{"Склад 2", "Магазин 6", 25},
	{"Склад 3", "Магазин 7", 20},
	{"Склад 3", "Магазин 8", 15},
	{"Склад 3", "Магазин 9", 10},
	{"Склад 4", "Магазин 10", 20},
	{"Склад 4", "Магазин 11", 10},
	{"Склад 4", "Магазин 12", 15},
	{"Склад 4", "Магазин 13", 5},
	{"Склад 4", "Магазин 14", 10},
}

func NewMaxFlowGraph() *MaxFlowGraph {
	return &MaxFlowGraph{
		graph:    make(map[string][]string),
		capacity: make(map[string]map[string]int),
	}
}

func (g *MaxFlowGraph) AddEdge(from, to string, capacity int) error {
	if capacity < 0 {
		return fmt.Errorf("capacity must be non-negative")
	}

	if _, ok := g.capacity[from]; !ok {
		g.capacity[from] = make(map[string]int)
	}
	if _, ok := g.capacity[to]; !ok {
		g.capacity[to] = make(map[string]int)
	}

	if !contains(g.graph[from], to) {
		g.graph[from] = append(g.graph[from], to)
	}
	if !contains(g.graph[to], from) {
		g.graph[to] = append(g.graph[to], from)
	}

	g.capacity[from][to] += capacity
	return nil
}

func (g *MaxFlowGraph) EdmondsKarp(source, sink string) (int, []FlowStep) {
	maxFlow := 0
	steps := make([]FlowStep, 0)

	for {
		parent, pathFlow := g.bfs(source, sink)
		if pathFlow == 0 {
			break
		}

		path := []string{sink}
		current := sink
		for current != source {
			previous := parent[current]
			g.capacity[previous][current] -= pathFlow
			g.capacity[current][previous] += pathFlow
			current = previous
			path = append(path, current)
		}
		reverseStrings(path)

		maxFlow += pathFlow
		steps = append(steps, FlowStep{
			Path:  append([]string(nil), path...),
			Flow:  pathFlow,
			Total: maxFlow,
		})
	}

	return maxFlow, steps
}

func (g *MaxFlowGraph) bfs(source, sink string) (map[string]string, int) {
	parent := map[string]string{source: ""}
	flow := map[string]int{source: math.MaxInt}
	queue := []string{source}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, neighbor := range g.graph[current] {
			if _, seen := parent[neighbor]; seen || g.capacity[current][neighbor] <= 0 {
				continue
			}

			parent[neighbor] = current
			flow[neighbor] = min(flow[current], g.capacity[current][neighbor])
			if neighbor == sink {
				return parent, flow[neighbor]
			}
			queue = append(queue, neighbor)
		}
	}

	return parent, 0
}

func BuildLogisticsGraph() *MaxFlowGraph {
	graph := NewMaxFlowGraph()
	terminalCapacity := make(map[string]int)
	shopCapacity := make(map[string]int)

	for _, edge := range logisticsEdges {
		must(graph.AddEdge(edge.From, edge.To, edge.Capacity))
		if hasPrefix(edge.From, "Термінал") {
			terminalCapacity[edge.From] += edge.Capacity
		}
		if hasPrefix(edge.To, "Магазин") {
			shopCapacity[edge.To] += edge.Capacity
		}
	}

	for _, terminal := range SortedTerminals() {
		if capacity := terminalCapacity[terminal]; capacity > 0 {
			must(graph.AddEdge(sourceNode, terminal, capacity))
		}
	}
	for _, shop := range SortedShops() {
		if capacity := shopCapacity[shop]; capacity > 0 {
			must(graph.AddEdge(shop, sinkNode, capacity))
		}
	}

	return graph
}

func TerminalShopTable(steps []FlowStep) map[string]map[string]int {
	table := make(map[string]map[string]int)

	for _, step := range steps {
		if len(step.Path) < 5 {
			continue
		}
		terminal := step.Path[1]
		shop := step.Path[len(step.Path)-2]
		if !hasPrefix(terminal, "Термінал") || !hasPrefix(shop, "Магазин") {
			continue
		}
		if _, ok := table[terminal]; !ok {
			table[terminal] = make(map[string]int)
		}
		table[terminal][shop] += step.Flow
	}

	return table
}

func SortedShops() []string {
	shops := make([]string, 14)
	for i := 1; i <= 14; i++ {
		shops[i-1] = fmt.Sprintf("Магазин %d", i)
	}
	return shops
}

func SortedTerminals() []string {
	return []string{"Термінал 1", "Термінал 2"}
}

func contains(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func reverseStrings(items []string) {
	for left, right := 0, len(items)-1; left < right; left, right = left+1, right-1 {
		items[left], items[right] = items[right], items[left]
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
