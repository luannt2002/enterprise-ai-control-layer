package workflow

import (
	"fmt"
	"strings"
)

type NodeKind string

const (
	NodeAICall    NodeKind = "ai_call"
	NodeWebhook   NodeKind = "webhook"
	NodeDBQuery   NodeKind = "db_query"
	NodeBranch    NodeKind = "branch"
	NodeSwitch    NodeKind = "switch"
	NodeTransform NodeKind = "transform"
	NodeDebounce  NodeKind = "debounce"
	NodeStateSet  NodeKind = "state_set"
)

type JoinMode string

const (
	JoinAny JoinMode = "any"
	JoinAll JoinMode = "all"
)

type GraphPurpose string

const (
	PurposeChat   GraphPurpose = "chat"
	PurposeCron   GraphPurpose = "cron"
	PurposeSystem GraphPurpose = "system"
)

const (
	MaxNodes   = 200
	MaxEdges   = 400
	MainHandle = "main"
)

var sideEffectKinds = map[NodeKind]bool{
	NodeWebhook: true,
	NodeDBQuery: true,
}

var routingKinds = map[NodeKind]bool{
	NodeBranch: true,
	NodeSwitch: true,
}

type Node struct {
	ID       string         `json:"id"`
	Kind     NodeKind       `json:"kind"`
	Disabled bool           `json:"disabled,omitempty"`
	Join     JoinMode       `json:"join,omitempty"`
	Config   map[string]any `json:"config,omitempty"`
}

type Edge struct {
	From       string `json:"from"`
	To         string `json:"to"`
	FromHandle string `json:"from_handle,omitempty"`
}

type Graph struct {
	Purpose GraphPurpose `json:"purpose"`
	Nodes   []Node       `json:"nodes"`
	Edges   []Edge       `json:"edges"`
}

type ValidationIssue struct {
	Severity string `json:"severity"`
	NodeID   string `json:"node_id,omitempty"`
	Message  string `json:"message"`
}

func ValidateGraph(g Graph) []ValidationIssue {
	var issues []ValidationIssue
	if len(g.Nodes) > MaxNodes {
		issues = append(issues, ValidationIssue{Severity: "error", Message: fmt.Sprintf("node count %d exceeds max %d", len(g.Nodes), MaxNodes)})
	}
	if len(g.Edges) > MaxEdges {
		issues = append(issues, ValidationIssue{Severity: "error", Message: fmt.Sprintf("edge count %d exceeds max %d", len(g.Edges), MaxEdges)})
	}

	nodeByID := make(map[string]Node, len(g.Nodes))
	adj := make(map[string][]string, len(g.Nodes))
	inCount := make(map[string]int, len(g.Nodes))
	debounceCount := 0

	for _, n := range g.Nodes {
		if strings.TrimSpace(n.ID) == "" {
			issues = append(issues, ValidationIssue{Severity: "error", Message: "node id must not be empty"})
			continue
		}
		if _, dup := nodeByID[n.ID]; dup {
			issues = append(issues, ValidationIssue{Severity: "error", NodeID: n.ID, Message: "duplicate node id"})
			continue
		}
		nodeByID[n.ID] = n
		if n.Kind == NodeDebounce {
			debounceCount++
		}
	}

	for _, e := range g.Edges {
		if _, ok := nodeByID[e.From]; !ok {
			issues = append(issues, ValidationIssue{Severity: "error", Message: fmt.Sprintf("edge references unknown source %q", e.From)})
			continue
		}
		if _, ok := nodeByID[e.To]; !ok {
			issues = append(issues, ValidationIssue{Severity: "error", Message: fmt.Sprintf("edge references unknown target %q", e.To)})
			continue
		}
		adj[e.From] = append(adj[e.From], e.To)
		inCount[e.To]++
	}

	if cycle := findCycle(g.Nodes, adj); len(cycle) > 0 {
		issues = append(issues, ValidationIssue{Severity: "error", Message: "graph cycle detected: " + strings.Join(cycle, " -> ")})
	}

	if debounceCount > 1 {
		issues = append(issues, ValidationIssue{Severity: "error", Message: "at most one debounce node is allowed"})
	}
	for _, n := range g.Nodes {
		if n.Kind == NodeDebounce {
			if g.Purpose != PurposeChat && g.Purpose != "" {
				issues = append(issues, ValidationIssue{Severity: "error", NodeID: n.ID, Message: "debounce node is only allowed in chat workflows"})
			}
			if inCount[n.ID] > 0 {
				issues = append(issues, ValidationIssue{Severity: "error", NodeID: n.ID, Message: "debounce node must be a root node"})
			}
		}
		if len(g.Nodes) > 1 && inCount[n.ID] == 0 && len(adj[n.ID]) == 0 && sideEffectKinds[n.Kind] {
			issues = append(issues, ValidationIssue{Severity: "error", NodeID: n.ID, Message: "orphan side-effect node would execute unconditionally"})
		}
	}

	if g.Purpose == PurposeChat || g.Purpose == "" {
		var aiNodes []string
		for _, n := range g.Nodes {
			if n.Kind == NodeAICall && !n.Disabled {
				aiNodes = append(aiNodes, n.ID)
			}
		}
		for i := 0; i < len(aiNodes); i++ {
			for j := i + 1; j < len(aiNodes); j++ {
				if canReach(aiNodes[i], aiNodes[j], adj) || canReach(aiNodes[j], aiNodes[i], adj) {
					issues = append(issues, ValidationIssue{
						Severity: "error",
						NodeID:   aiNodes[j],
						Message:  fmt.Sprintf("chained ai_call nodes on same path: %s and %s", aiNodes[i], aiNodes[j]),
					})
				}
			}
		}
	}
	return issues
}

func HasErrors(issues []ValidationIssue) bool {
	for _, iss := range issues {
		if iss.Severity == "error" {
			return true
		}
	}
	return false
}

func findCycle(nodes []Node, adj map[string][]string) []string {
	const (
		white = 0
		gray  = 1
		black = 2
	)
	color := make(map[string]int, len(nodes))
	parent := make(map[string]string, len(nodes))

	var dfs func(u string) []string
	dfs = func(u string) []string {
		color[u] = gray
		for _, v := range adj[u] {
			if color[v] == gray {
				path := []string{v, u}
				for cur := u; cur != v && cur != ""; {
					cur = parent[cur]
					if cur != "" {
						path = append(path, cur)
					}
				}
				for l, r := 0, len(path)-1; l < r; l, r = l+1, r-1 {
					path[l], path[r] = path[r], path[l]
				}
				return path
			}
			if color[v] == white {
				parent[v] = u
				if cyc := dfs(v); len(cyc) > 0 {
					return cyc
				}
			}
		}
		color[u] = black
		return nil
	}

	for _, n := range nodes {
		if color[n.ID] == white {
			if cyc := dfs(n.ID); len(cyc) > 0 {
				return cyc
			}
		}
	}
	return nil
}

func canReach(start, target string, adj map[string][]string) bool {
	visited := map[string]bool{start: true}
	queue := []string{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, next := range adj[cur] {
			if next == target {
				return true
			}
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	return false
}
