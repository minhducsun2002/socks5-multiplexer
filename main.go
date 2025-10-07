package main

import (
	"context"
	"fmt"
	"github.com/things-go/go-socks5"
	"gopkg.in/yaml.v3"
	"log"
	"net"
	"os"
	"socks5-multiplexer/lib/router"
	"socks5-multiplexer/structures"
)

func main() {
	config, e := loadConfig("./config.yaml")
	if e != nil {
		panic(e)
	}

	for _, c := range config.Routing {
		log.Printf("Configuring: proxy %s via %s", c.Prefix, c.Target)
	}

	r, e := router.NewRouter(config)
	if e != nil {
		panic(e)
	}

	server := socks5.NewServer(
		socks5.WithLogger(socks5.NewLogger(log.New(os.Stdout, "socks5: ", log.LstdFlags))),
		socks5.WithDial(func(ctx context.Context, network, addr string) (net.Conn, error) {
			return r.DialContext(ctx, network, addr)
		}),
	)

	log.Println("Listening on :45080")
	if err := server.ListenAndServe("tcp", ":45080"); err != nil {
		panic(err)
	}
}

// loadConfig reads a YAML file and unmarshals it into a structures.Config struct.
func loadConfig(path string) (*structures.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg structures.Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}
	for i, c := range cfg.Routing {
		c.Index = i
	}

	return &cfg, nil
}
