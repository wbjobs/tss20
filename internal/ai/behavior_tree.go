package ai

import "math/rand"

type NodeStatus int

const (
	NodeStatusSuccess NodeStatus = iota
	NodeStatusFailure
	NodeStatusRunning
)

type BTNode interface {
	Execute(ctx *AIContext) NodeStatus
	Name() string
}

type BaseNode struct {
	nodeName string
}

func (b *BaseNode) Name() string {
	return b.nodeName
}

type Selector struct {
	BaseNode
	Children []BTNode
}

func NewSelector(name string, children ...BTNode) *Selector {
	return &Selector{
		BaseNode: BaseNode{nodeName: name},
		Children: children,
	}
}

func (s *Selector) Execute(ctx *AIContext) NodeStatus {
	for _, child := range s.Children {
		status := child.Execute(ctx)
		if status == NodeStatusSuccess {
			return NodeStatusSuccess
		}
		if status == NodeStatusRunning {
			return NodeStatusRunning
		}
	}
	return NodeStatusFailure
}

type Sequence struct {
	BaseNode
	Children []BTNode
}

func NewSequence(name string, children ...BTNode) *Sequence {
	return &Sequence{
		BaseNode: BaseNode{nodeName: name},
		Children: children,
	}
}

func (s *Sequence) Execute(ctx *AIContext) NodeStatus {
	for _, child := range s.Children {
		status := child.Execute(ctx)
		if status == NodeStatusFailure {
			return NodeStatusFailure
		}
		if status == NodeStatusRunning {
			return NodeStatusRunning
		}
	}
	return NodeStatusSuccess
}

type Condition struct {
	BaseNode
	Check func(ctx *AIContext) bool
}

func NewCondition(name string, check func(ctx *AIContext) bool) *Condition {
	return &Condition{
		BaseNode: BaseNode{nodeName: name},
		Check:    check,
	}
}

func (c *Condition) Execute(ctx *AIContext) NodeStatus {
	if c.Check(ctx) {
		return NodeStatusSuccess
	}
	return NodeStatusFailure
}

type Action struct {
	BaseNode
	Run func(ctx *AIContext) NodeStatus
}

func NewAction(name string, run func(ctx *AIContext) NodeStatus) *Action {
	return &Action{
		BaseNode: BaseNode{nodeName: name},
		Run:      run,
	}
}

func (a *Action) Execute(ctx *AIContext) NodeStatus {
	return a.Run(ctx)
}

type Inverter struct {
	BaseNode
	Child BTNode
}

func NewInverter(name string, child BTNode) *Inverter {
	return &Inverter{
		BaseNode: BaseNode{nodeName: name},
		Child:    child,
	}
}

func (i *Inverter) Execute(ctx *AIContext) NodeStatus {
	status := i.Child.Execute(ctx)
	switch status {
	case NodeStatusSuccess:
		return NodeStatusFailure
	case NodeStatusFailure:
		return NodeStatusSuccess
	default:
		return status
	}
}

type Repeat struct {
	BaseNode
	Child     BTNode
	MaxRepeat int
}

func NewRepeat(name string, child BTNode, maxRepeat int) *Repeat {
	return &Repeat{
		BaseNode:  BaseNode{nodeName: name},
		Child:     child,
		MaxRepeat: maxRepeat,
	}
}

func (r *Repeat) Execute(ctx *AIContext) NodeStatus {
	for i := 0; i < r.MaxRepeat; i++ {
		status := r.Child.Execute(ctx)
		if status == NodeStatusFailure {
			return NodeStatusFailure
		}
		if status == NodeStatusRunning {
			return NodeStatusRunning
		}
		if ctx.ActionTaken {
			return NodeStatusSuccess
		}
	}
	return NodeStatusSuccess
}

type RandomSelector struct {
	BaseNode
	Children []BTNode
	Weights  []int
}

func NewRandomSelector(name string, children ...BTNode) *RandomSelector {
	weights := make([]int, len(children))
	for i := range weights {
		weights[i] = 1
	}
	return &RandomSelector{
		BaseNode: BaseNode{nodeName: name},
		Children: children,
		Weights:  weights,
	}
}

func (r *RandomSelector) Execute(ctx *AIContext) NodeStatus {
	if len(r.Children) == 0 {
		return NodeStatusFailure
	}

	totalWeight := 0
	for _, w := range r.Weights {
		totalWeight += w
	}

	if totalWeight <= 0 {
		return NodeStatusFailure
	}

	target := rand.Intn(totalWeight)
	current := 0
	selectedIdx := 0
	for i, w := range r.Weights {
		current += w
		if target < current {
			selectedIdx = i
			break
		}
	}

	return r.Children[selectedIdx].Execute(ctx)
}
