package proxy

import (
	"sync"
	"sync/atomic"
)

type LoadBalancer interface {
	// Returns the next node to forward the request to,
	// depending on the load balancing algorithm being used
	GetServer() *Node

	// Some load balancing track the connections per node.
	// ReleaseServer() updates the no. of connections after a node is done processing a request
	ReleaseServer(node *Node)
}

type RoundRobinLoadBalancer struct {
	nodes []*Node
	currIdx int32
}

// NewRoundRobinLoadBalancer allocates and returns a new [RoundRobinLoadBalancer].
func NewRoundRobinLoadBalancer(nodes []*Node) *RoundRobinLoadBalancer{
	return &RoundRobinLoadBalancer{nodes: nodes}
}

func (lb *RoundRobinLoadBalancer) GetServer() *Node {
	var idx = atomic.AddInt32(&lb.currIdx, 1);
	return lb.nodes[int(idx) % len(lb.nodes)]
}

func (lb *RoundRobinLoadBalancer) ReleaseServer(node *Node) {}

type LeastConnections struct {
	nodes []*Node
	mu sync.Mutex
}

// NewLeastConnectionsLoadBalancer allocates and returns a new [LeastConnections].
func NewLeastConnectionsLoadBalancer(nodes []*Node) *LeastConnections {
	return &LeastConnections{nodes: nodes}
}

func (lb *LeastConnections) GetServer() *Node {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	var minConnCount int64 = 0
	var nextNode *Node
	for _, node := range lb.nodes{
		var connCount = node.GetConnections()
		if connCount < minConnCount {
			minConnCount = connCount
			nextNode = node
		}
	}
	if nextNode != nil {
		nextNode.IncConnections()
	}
	return nextNode
}

func (lb *LeastConnections) ReleaseServer(node *Node) {
	node.DecConnections()
}