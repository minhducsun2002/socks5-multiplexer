package router

import (
	"context"
	"fmt"
	"golang.org/x/net/proxy"
	"log"
	"net"
	"slices"
	"socks5-multiplexer/structures"
)

var _ proxy.ContextDialer = &router{}

type route struct {
	ip    net.IP
	ipNet *net.IPNet
	idx   int

	target string
}

type router struct {
	config       *structures.Config
	routingTable []route
}

func NewRouter(config *structures.Config) (proxy.ContextDialer, error) {
	ret := &router{
		config: config,
	}

	if err := ret.setupRoutingTable(); err != nil {
		return nil, err
	}

	return ret, nil
}

func (r *router) setupRoutingTable() error {
	var routes []route
	for _, c := range r.config.Routing {
		ip, netmask, err := net.ParseCIDR(c.Prefix)
		if err != nil {
			return err
		}

		r := route{
			ip:     ip,
			ipNet:  netmask,
			idx:    c.Index,
			target: c.Target,
		}

		routes = append(routes, r)
	}

	r.routingTable = routes

	slices.SortFunc(r.routingTable, func(a, b route) int {
		if a.ipNet.String() == b.ipNet.String() {
			return a.idx - b.idx
		}

		aSize, _ := a.ipNet.Mask.Size()
		bSize, _ := b.ipNet.Mask.Size()
		return bSize - aSize
	})

	return nil
}

func (r *router) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}

	ip := net.ParseIP(host)
	if ip == nil {
		resolve, err := net.LookupIP(host)
		if err != nil {
			return nil, err
		}

		for _, i := range resolve {
			if i.To4() != nil {
				ip = i
				break
			}
		}

		if ip == nil {
			return nil, fmt.Errorf("no ipv4 found for host %s", host)
		}
	}

	route := r.matchRoute(ip)
	if route == nil {
		log.Printf("Routing address=%s ip=%s proxy=direct", address, ip)
		return proxy.Direct.DialContext(ctx, network, address)
	}

	log.Printf("Routing address=%s ip=%s proxy=%s", address, ip, route.target)
	dialer, err := proxy.SOCKS5("tcp", route.target, nil, proxy.Direct)
	if err != nil {
		return nil, err
	}

	return dialer.(proxy.ContextDialer).DialContext(ctx, network, address)
}

func (r *router) matchRoute(ip net.IP) *route {
	for _, route := range r.routingTable {
		if route.ipNet.Contains(ip) {
			return &route
		}
	}

	return nil
}
