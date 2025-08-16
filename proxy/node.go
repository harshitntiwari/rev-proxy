package proxy

import (
	"net/url"
	"sync/atomic"
)

type Node struct {
	address *url.URL
	activeConnections int64
}

func NewNode(addr *url.URL) *Node {
	return &Node{address: addr}
}

func (node *Node) IncConnections() {
	atomic.AddInt64(&node.activeConnections, 1)
}

func (node *Node) DecConnections() {
	atomic.AddInt64(&node.activeConnections, -1)
}

func (node *Node) GetConnections() int64{
	return atomic.LoadInt64(&node.activeConnections)
}