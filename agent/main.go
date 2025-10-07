package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"time"
)

type SysReport struct {
	Timestamp   string            `json:"timestamp"`
	Hostname    string            `json:"hostname"`
	User        string            `json:"user"`
	OS          string            `json:"os"`
	Arch        string            `json:"arch"`
	GoVersion   string            `json:"go_version"`
	Uptime      string            `json:"uptime,omitempty"`
	Processes   []SimpleProc      `json:"processes,omitempty"`
	SystemStats map[string]string `json:"system_stats,omitempty"`
}

type SimpleProc struct {
	PID  int    `json:"pid"`
	Name string `json:"name"`
}

func main() {
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8443"
	}

	fmt.Println("🎯 Starting Lab Agent Server...")

	// Load certificates
	cert, err := tls.LoadX509KeyPair("./certs/server.pem", "./certs/server-key.pem")
	if err != nil {
		log.Printf("Warning: Could not load server certificates: %v", err)
		log.Println("Agent will use auto-generated certificates")

		// For demo purposes, we'll accept any client cert
		cert = tls.Certificate{}
	}

	config := &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequestClientCert, // Accept but don't require client cert for demo
		MinVersion:   tls.VersionTLS12,
	}

	listener, err := tls.Listen("tcp", ":"+port, config)
	if err != nil {
		log.Fatalf("Failed to start TLS listener: %v", err)
	}
	defer listener.Close()

	fmt.Printf("🚀 Starting lab agent server on port %s...\n", port)
	fmt.Printf("🎯 Lab Agent listening on 0.0.0.0:%s...\n", port)
	fmt.Println("📡 Waiting for implant connections...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Accept error: %v", err)
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	// Set read timeout
	conn.SetReadDeadline(time.Now().Add(30 * time.Second))

	buf := make([]byte, 8192)
	n, err := conn.Read(buf)
	if err != nil {
		if err != io.EOF {
			log.Printf("Read error: %v", err)
		}
		fmt.Printf("📡 Raw data received (%d bytes): \n", 0)
		return
	}

	data := buf[:n]
	fmt.Printf("📡 Raw data received (%d bytes): \n", len(data))

	// Try to parse as JSON
	var report SysReport
	if err := json.Unmarshal(data, &report); err != nil {
		log.Printf("JSON parse error: %v", err)
		return
	}

	// Pretty print the report
	fmt.Printf("📊 Report from %s@%s (%s):\n", report.User, report.Hostname, report.Timestamp)
	fmt.Printf("   OS: %s/%s, Go: %s\n", report.OS, report.Arch, report.GoVersion)
	if report.Uptime != "" {
		fmt.Printf("   Uptime: %s\n", report.Uptime)
	}
	fmt.Printf("   Processes: %d found\n", len(report.Processes))
	fmt.Println("   ---")

	// Optionally save to file
	filename := fmt.Sprintf("./server-logs/report_%s_%s.json", report.Hostname, report.Timestamp)
	if err := os.MkdirAll("./server-logs", 0755); err == nil {
		if file, err := os.Create(filename); err == nil {
			encoder := json.NewEncoder(file)
			encoder.SetIndent("", "  ")
			encoder.Encode(&report)
			file.Close()
			fmt.Printf("📝 Saved report to %s\n", filename)
		}
	}
}
