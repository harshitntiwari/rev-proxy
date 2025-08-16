package proxy

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"time"
)

type Proxy struct {
	server *http.Server
	balancer LoadBalancer
}

// NewProxy allocates and returns a new [Proxy].
func NewProxy(addr string, servers []string) *Proxy {

	var originServers []*url.URL
	for _, server := range servers {
		originServerURL, err := url.Parse(server)
		if err != nil {
			log.Fatalf("invalid origin server URL: %s", server)
		}
		originServers = append(originServers, originServerURL)
	}

	var nodes = make([]* Node, len(originServers))
	for idx, server := range originServers {
		nodes[idx] = NewNode(server)
	}

	var lb = NewRoundRobinLoadBalancer(nodes)

	var p = &Proxy{
		balancer: lb,
	}

	var router = http.NewServeMux()
	router.HandleFunc("/", p.handle)
	p.server = &http.Server{
		Addr: addr,
		Handler: router,
	}
	return p
}

// Spins up a new proxy server.
func (p *Proxy) Start() error {
	return p.server.ListenAndServe()
}

func (p *Proxy) handle(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("[reverse proxy server] received request at: %s\n", time.Now())

	var originServer = p.balancer.GetServer()
	defer p.balancer.ReleaseServer(originServer)
	var originServerURL = originServer.address

	r.Host = originServerURL.Host
	r.URL.Host = originServerURL.Host
	r.URL.Scheme = originServerURL.Scheme
	r.RequestURI = ""

	s, _, _ := net.SplitHostPort(r.RemoteAddr)
	r.Header.Set("X-Forwarded-For", s)

	// Forward the request to the origin server
	fmt.Printf("forwarding the request to origin server: %s", originServerURL)
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, err)
		return
	}

	// copying the response headers
	for key, vals := range res.Header {
		for _, val := range vals {
			w.Header().Set(key, val)
		}
	}

	// copying the response
	w.WriteHeader(res.StatusCode)
	io.Copy(w, res.Body)
} 