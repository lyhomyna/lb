package main

import (
	"log"
	"net"
	"net/url"
	"time"
)

func isBackendAlive(u *url.URL) bool {
	timeout := 2 * time.Second
	conn, err := net.DialTimeout("tcp", u.Host, timeout)
	if err != nil {
		log.Println("Site unreachable, error: ", err)
		return false
	}
	defer conn.Close()
	return true
}

func startHealthCheck(s *ServerPool) {
	t := time.NewTicker(time.Minute * 2)
	for range t.C {
		log.Println("Starting health check...")
		s.HealthCheck()
		log.Println("Health check completed")
	}
}
