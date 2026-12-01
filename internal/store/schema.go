package store

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	SchemaVersion = 1
	DefaultDir    = ".ideas"
	DefaultFile   = "tree.json"
)

type NodeType string

const (
	NodeTypeRoot     NodeType = "root"
	NodeTypeIdea     NodeType = "idea"
	NodeTypeDecision NodeType = "decision"
	NodeTypeCritique NodeType = "critique"
	NodeTypeQuestion NodeType = "question"
)

func (t NodeType) Valid() bool {
	switch t {
	case NodeTypeRoot, NodeTypeIdea, NodeTypeDecision, NodeTypeCritique, NodeTypeQuestion:
		return true
	default:
		return false
	}
}

type NodeStatus string

const (
	StatusOpen     NodeStatus = "open"
	StatusAccepted NodeStatus = "accepted"
	StatusPruned   NodeStatus = "pruned"
)

func (s NodeStatus) Valid() bool {
	switch s {
	case StatusOpen, StatusAccepted, StatusPruned:
		return true
	default:
		return false
	}
}

type Mode string

const (
	ModeDivergent     Mode = "divergent"
	ModeDevilAdvocate Mode = "devil_advocate"
	ModeConvergent    Mode = "convergent"
)

func (m Mode) Valid() bool {
	switch m {
	case ModeDivergent, ModeDevilAdvocate, ModeConvergent:
		return true
	default:
		return false
	}
}

func NextMode(m Mode) Mode {
	switch m {
	case ModeDivergent:
		return ModeDevilAdvocate
	case ModeDevilAdvocate:
		return ModeConvergent
	default:
		return ModeDivergent
	}
}

type Node struct {
	ID        string     `json:"id"`
	ParentID  *string    `json:"parent_id"`
	Order     int        `json:"order"`
	Type      NodeType   `json:"type"`
	Title     string     `json:"title"`
	Summary   string     `json:"summary"`
	Status    NodeStatus `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type Tree struct {
	Version      int              `json:"version"`
	Rev          int64            `json:"rev"`
	NextID       int              `json:"next_id"`
	Topic        string           `json:"topic"`
	ActiveNodeID string           `json:"active_node_id"`
	Mode         Mode             `json:"mode"`
	UpdatedAt    time.Time        `json:"updated_at"`
	Nodes        map[string]*Node `json:"nodes"`
}

type NewNodeInput struct {
	Type    NodeType   `json:"type"`
	Title   string     `json:"title"`
	Summary string     `json:"summary"`
	Status  NodeStatus `json:"status,omitempty"`
}

type NodePatch struct {
	Status  *NodeStatus
	Type    *NodeType
	Title   *string
	Summary *string
}

type FlatNode struct {
	Node              *Node
	Depth             int
	IsLast            bool
	AncestorsContinue []bool
	EffectivelyPruned bool
}

func NewTree(topic, rootSummary string) *Tree {
	now := time.Now().UTC()
	topic = strings.TrimSpace(topic)
	if topic == "" {
		topic = "Nova sessao de ideacao"
	}
	rootSummary = strings.TrimSpace(rootSummary)
	if rootSummary == "" {
		rootSummary = "No raiz da sessao."
	}

	root := &Node{
		ID:        "n1",
		ParentID:  nil,
		Order:     0,
		Type:      NodeTypeRoot,
		Title:     topic,
		Summary:   rootSummary,
		Status:    StatusAccepted,
		CreatedAt: now,
		UpdatedAt: now,
	}

	return &Tree{
		Version:      SchemaVersion,
		Rev:          1,
		NextID:       2,
		Topic:        topic,
		ActiveNodeID: root.ID,
		Mode:         ModeDivergent,
		UpdatedAt:    now,
		Nodes: map[string]*Node{
			root.ID: root,
		},
	}
}

func (t *Tree) Validate() error {
	if t == nil {
		return errors.New("tree is nil")
	}
	if t.Version != SchemaVersion {
		return fmt.Errorf("unsupported schema version %d (expected %d)", t.Version, SchemaVersion)
	}
	if !t.Mode.Valid() {
		return fmt.Errorf("invalid mode %q", t.Mode)
	}
	if len(t.Nodes) == 0 {
		return errors.New("tree must contain at least one node")
	}

	roots := 0
	for id, n := range t.Nodes {
		if n == nil {
			return fmt.Errorf("node %q is nil", id)
		}
		if n.ID == "" {
			n.ID = id
		}
		if n.ID != id {
			return fmt.Errorf("node map key %q does not match node.id %q", id, n.ID)
		}
		if !n.Type.Valid() {
			return fmt.Errorf("node %q has invalid type %q", id, n.Type)
		}
		if !n.Status.Valid() {
			return fmt.Errorf("node %q has invalid status %q", id, n.Status)
		}
		if strings.TrimSpace(n.Title) == "" {
			return fmt.Errorf("node %q has empty title", id)
		}
		if n.ParentID == nil || *n.ParentID == "" {
			roots++
			n.ParentID = nil
		} else {
			if *n.ParentID == id {
				return fmt.Errorf("node %q cannot be its own parent", id)
			}
			if _, ok := t.Nodes[*n.ParentID]; !ok {
				return fmt.Errorf("node %q references missing parent %q", id, *n.ParentID)
			}
		}
	}

	if roots == 0 {
		return errors.New("tree has no root node")
	}

	// Cycle detection via parent walk.
	for id := range t.Nodes {
		visited := make(map[string]bool)
		curr := id
		for curr != "" {
			if visited[curr] {
				return fmt.Errorf("cycle detected involving node %q", curr)
			}
			visited[curr] = true
			n := t.Nodes[curr]
			if n == nil || n.ParentID == nil {
				break
			}
			curr = *n.ParentID
		}
	}

	if t.ActiveNodeID == "" {
		t.ActiveNodeID = t.RootID()
	} else if _, ok := t.Nodes[t.ActiveNodeID]; !ok {
		return fmt.Errorf("active_node_id %q does not exist", t.ActiveNodeID)
	}

	if t.NextID < 1 {
		t.NextID = len(t.Nodes) + 1
	}

	return nil
}

func (t *Tree) RootID() string {
	if n, ok := t.Nodes["n1"]; ok && n != nil && n.ParentID == nil {
		return "n1"
	}
	var roots []*Node
	for _, n := range t.Nodes {
		if n != nil && n.ParentID == nil {
			roots = append(roots, n)
		}
	}
	sortNodes(roots)
	if len(roots) == 0 {
		return ""
	}
	return roots[0].ID
}

func (t *Tree) Children(parentID string) []*Node {
	var children []*Node
	for _, n := range t.Nodes {
		if n == nil || n.ParentID == nil {
			continue
		}
		if *n.ParentID == parentID {
			children = append(children, n)
		}
	}
	sortNodes(children)
	return children
}

func (t *Tree) PathToRoot(nodeID string) []*Node {
	var reversed []*Node
	visited := make(map[string]bool)
	curr := nodeID
	for curr != "" && !visited[curr] {
		n, ok := t.Nodes[curr]
		if !ok || n == nil {
			break
		}
		visited[curr] = true
		reversed = append(reversed, n)
		if n.ParentID == nil {
			break
		}
		curr = *n.ParentID
	}
	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}
	return reversed
}

func (t *Tree) IsEffectivelyPruned(nodeID string) bool {
	for _, n := range t.PathToRoot(nodeID) {
		if n.Status == StatusPruned {
			return true
		}
	}
	return false
}

func (t *Tree) AcceptedNodes() []*Node {
	var accepted []*Node
	for _, flat := range t.FlattenDFS() {
		if !flat.EffectivelyPruned && flat.Node.Status == StatusAccepted {
			accepted = append(accepted, flat.Node)
		}
	}
	return accepted
}

func (t *Tree) FlattenDFS() []FlatNode {
	rootID := t.RootID()
	if rootID == "" {
		return nil
	}
	var out []FlatNode
	visited := make(map[string]bool)

	var walk func(node *Node, depth int, isLast bool, ancestors []bool, parentPruned bool)
	walk = func(node *Node, depth int, isLast bool, ancestors []bool, parentPruned bool) {
		if node == nil || visited[node.ID] {
			return
		}
		visited[node.ID] = true
		effPruned := parentPruned || node.Status == StatusPruned

		ancCopy := make([]bool, len(ancestors))
		copy(ancCopy, ancestors)

		out = append(out, FlatNode{
			Node:              node,
			Depth:             depth,
			IsLast:            isLast,
			AncestorsContinue: ancCopy,
			EffectivelyPruned: effPruned,
		})

		children := t.Children(node.ID)
		for i, child := range children {
			childLast := i == len(children)-1
			nextAnc := ancestors
			if depth > 0 {
				nextAnc = append(ancCopy, !isLast)
			}
			walk(child, depth+1, childLast, nextAnc, effPruned)
		}
	}

	walk(t.Nodes[rootID], 0, true, nil, false)
	return out
}

func (t *Tree) allocateID() string {
	if t.NextID < 1 {
		t.NextID = 1
	}
	for {
		id := fmt.Sprintf("n%d", t.NextID)
		t.NextID++
		if _, exists := t.Nodes[id]; !exists {
			return id
		}
	}
}

func (t *Tree) nextChildOrder(parentID string) int {
	maxOrder := -1
	for _, n := range t.Nodes {
		if n != nil && n.ParentID != nil && *n.ParentID == parentID {
			if n.Order > maxOrder {
				maxOrder = n.Order
			}
		}
	}
	return maxOrder + 1
}

func (t *Tree) AddNodes(parentID string, inputs []NewNodeInput, setActiveLast bool) ([]*Node, error) {
	if len(inputs) == 0 {
		return nil, errors.New("nodes list cannot be empty")
	}
	if _, ok := t.Nodes[parentID]; !ok {
		return nil, fmt.Errorf("parent_id %q not found", parentID)
	}

	// Validate all inputs up-front so AddNodes is atomic even in memory.
	normalized := make([]NewNodeInput, len(inputs))
	for i, in := range inputs {
		title := strings.TrimSpace(in.Title)
		if title == "" {
			return nil, fmt.Errorf("node[%d]: title is required", i)
		}
		nodeType := in.Type
		if nodeType == "" {
			nodeType = NodeTypeIdea
		}
		if !nodeType.Valid() || nodeType == NodeTypeRoot {
			return nil, fmt.Errorf("node[%d]: invalid child type %q", i, nodeType)
		}
		status := in.Status
		if status == "" {
			status = StatusOpen
		}
		if !status.Valid() {
			return nil, fmt.Errorf("node[%d]: invalid status %q", i, status)
		}
		normalized[i] = NewNodeInput{
			Type:    nodeType,
			Title:   title,
			Summary: strings.TrimSpace(in.Summary),
			Status:  status,
		}
	}

	now := time.Now().UTC()
	nextOrder := t.nextChildOrder(parentID)
	created := make([]*Node, 0, len(normalized))

	for _, in := range normalized {
		pid := parentID
		id := t.allocateID()
		node := &Node{
			ID:        id,
			ParentID:  &pid,
			Order:     nextOrder,
			Type:      in.Type,
			Title:     in.Title,
			Summary:   in.Summary,
			Status:    in.Status,
			CreatedAt: now,
			UpdatedAt: now,
		}
		nextOrder++
		t.Nodes[id] = node
		created = append(created, node)
	}

	if setActiveLast && len(created) > 0 {
		t.ActiveNodeID = created[len(created)-1].ID
	}

	return created, nil
}

func (t *Tree) UpdateNode(id string, patch NodePatch) (*Node, error) {
	node, ok := t.Nodes[id]
	if !ok || node == nil {
		return nil, fmt.Errorf("node %q not found", id)
	}

	if patch.Status != nil {
		if !patch.Status.Valid() {
			return nil, fmt.Errorf("invalid status %q", *patch.Status)
		}
		if node.ParentID == nil && *patch.Status == StatusPruned {
			return nil, errors.New("root node cannot be pruned")
		}
		node.Status = *patch.Status
	}

	if patch.Type != nil {
		if !patch.Type.Valid() {
			return nil, fmt.Errorf("invalid type %q", *patch.Type)
		}
		if node.ParentID == nil && *patch.Type != NodeTypeRoot {
			return nil, errors.New("root node must keep type root")
		}
		if node.ParentID != nil && *patch.Type == NodeTypeRoot {
			return nil, errors.New("non-root node cannot become type root")
		}
		node.Type = *patch.Type
	}

	if patch.Title != nil {
		trimmed := strings.TrimSpace(*patch.Title)
		if trimmed == "" {
			return nil, errors.New("title cannot be empty")
		}
		node.Title = trimmed
		if node.ParentID == nil {
			t.Topic = trimmed
		}
	}

	if patch.Summary != nil {
		node.Summary = strings.TrimSpace(*patch.Summary)
	}

	node.UpdatedAt = time.Now().UTC()
	return node, nil
}

func (t *Tree) SetActiveNode(id string) error {
	if _, ok := t.Nodes[id]; !ok {
		return fmt.Errorf("node %q not found", id)
	}
	t.ActiveNodeID = id
	return nil
}

func (t *Tree) SetMode(mode Mode) error {
	if !mode.Valid() {
		return fmt.Errorf("invalid mode %q", mode)
	}
	t.Mode = mode
	return nil
}

func sortNodes(nodes []*Node) {
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].Order != nodes[j].Order {
			return nodes[i].Order < nodes[j].Order
		}
		if !nodes[i].CreatedAt.Equal(nodes[j].CreatedAt) {
			return nodes[i].CreatedAt.Before(nodes[j].CreatedAt)
		}
		return nodes[i].ID < nodes[j].ID
	})
}
