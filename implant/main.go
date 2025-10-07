//go:build lab
// +build lab

package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// CONFIG (ปรับให้เข้ากับ lab ของคุณ)
var (
	LocalOutputDir   = "./lab_reports"      // เขียนไฟล์ local เท่านั้น
	EnableNetDefault = false                // ต้อง explicit เปิด --lab-send
	LabServerAddr    = "lab-agent:8443"     // ต้องเป็น lab-only endpoint
	ClientCertFile   = "./certs/client.pem" // client cert for mTLS (lab-only)
	ClientKeyFile    = "./certs/client-key.pem"
	CACertFile       = "./certs/ca.pem"
	MaxRuntime       = 10 * time.Minute // kill-switch default
	HeartbeatPeriod  = 60 * time.Second
)

// Data models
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
	if len(os.Args) < 2 {
		fmt.Printf("🚀 Starting Lab Implant...\n")
	} else {
		fmt.Printf("🚀 Starting Lab Implant...\n")
	}

	fmt.Printf("📋 Implant Configuration:\n")
	fmt.Printf("   Local Output Dir: %s\n", LocalOutputDir)
	fmt.Printf("   Lab Server: %s\n", LabServerAddr)
	fmt.Printf("   Max Runtime: %v\n", MaxRuntime)
	fmt.Printf("   Heartbeat: %v\n", HeartbeatPeriod)
	fmt.Println()

	// ensure output dir exists
	if err := os.MkdirAll(LocalOutputDir, 0755); err != nil {
		fmt.Printf("error creating output dir: %v\n", err)
		os.Exit(1)
	}

	// Args parsing
	enableNet := EnableNetDefault
	for _, arg := range os.Args[1:] {
		if arg == "--lab-send" {
			enableNet = true
		}
	}

	fmt.Printf("🎯 Starting implant with arguments: %v\n", os.Args[1:])

	ctx, cancel := context.WithTimeout(context.Background(), MaxRuntime)
	defer cancel()

	var wg sync.WaitGroup

	// periodic data collection & sending
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(HeartbeatPeriod)
		defer ticker.Stop()

		// immediate first run
		doWork(enableNet)

		for {
			select {
			case <-ctx.Done():
				fmt.Println("Max runtime reached, exiting.")
				return
			case <-ticker.C:
				doWork(enableNet)
			}
		}
	}()

	wg.Wait()
}

func doWork(enableNet bool) {
	// 1. collect system info
	rep := collectSystemInfo()

	// 2. save locally
	filename := fmt.Sprintf("%s/%s.json", LocalOutputDir, rep.Timestamp)
	if data, err := json.MarshalIndent(rep, "", "  "); err == nil {
		if err := ioutil.WriteFile(filename, data, 0644); err == nil {
			fmt.Printf("wrote local report: %s\n", filename)
		} else {
			fmt.Printf("failed to write local report: %v\n", err)
		}
	}

	// 3. send to lab server (if enabled)
	if enableNet {
		data, _ := json.Marshal(rep)
		if err := sendToLab(data, LabServerAddr, CACertFile, ClientCertFile, ClientKeyFile); err != nil {
			fmt.Printf("sendToLab failed: %v\n", err)
		} else {
			fmt.Println("sent report to lab server")
		}
	}
}

func collectSystemInfo() SysReport {
	now := time.Now().UTC()
	hostname, _ := os.Hostname()

	usr, _ := user.Current()
	username := "unknown"
	if usr != nil {
		username = usr.Username
	}

	rep := SysReport{
		Timestamp: now.Format("20060102T150405Z"),
		Hostname:  hostname,
		User:      username,
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		GoVersion: runtime.Version(),
	}

	// uptime (best effort)
	if uptime, err := readUptime(); err == nil {
		rep.Uptime = uptime
	}
	// processes (platform-dependent, best-effort; we only include name+pid)
	rep.Processes = listProcsSafe()
	// simple system stats
	rep.SystemStats = map[string]string{
		"now_local": time.Now().Format(time.RFC3339),
	}
	return rep
}

func readUptime() (string, error) {
	switch runtime.GOOS {
	case "linux":
		b, err := ioutil.ReadFile("/proc/uptime")
		if err != nil {
			return "", err
		}
		fields := strings.Fields(string(b))
		if len(fields) >= 1 {
			return fields[0] + "s", nil
		}
		return "", errors.New("malformed /proc/uptime")
	case "darwin":
		// On macOS, use sysctl kern.boottime
		cmd := exec.Command("sysctl", "-n", "kern.boottime")
		out, err := cmd.Output()
		if err != nil {
			return "", err
		}
		// Parse boot time and calculate uptime
		// This is a simplified version - actual parsing would be more complex
		return strings.TrimSpace(string(out)), nil
	default:
		return "", errors.New("uptime not implemented for " + runtime.GOOS)
	}
}

func listProcsSafe() []SimpleProc {
	switch runtime.GOOS {
	case "linux":
		return listProcsLinux()
	case "darwin":
		return listProcsDarwin()
	case "windows":
		return listProcsWindows()
	default:
		return []SimpleProc{}
	}
}

func listProcsLinux() []SimpleProc {
	var procs []SimpleProc
	entries, err := ioutil.ReadDir("/proc")
	if err != nil {
		return procs
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		// check if directory name is a number (PID)
		if pid := parseInt(entry.Name()); pid > 0 {
			// read comm file for process name
			commPath := filepath.Join("/proc", entry.Name(), "comm")
			if nameBytes, err := ioutil.ReadFile(commPath); err == nil {
				name := strings.TrimSpace(string(nameBytes))
				procs = append(procs, SimpleProc{PID: pid, Name: name})
			}
		}
	}
	return procs
}

func listProcsDarwin() []SimpleProc {
	var procs []SimpleProc
	cmd := exec.Command("ps", "-eo", "pid,comm")
	out, err := cmd.Output()
	if err != nil {
		return procs
	}

	lines := strings.Split(string(out), "\n")
	for i, line := range lines {
		if i == 0 || line == "" { // skip header and empty lines
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			if pid := parseInt(fields[0]); pid > 0 {
				name := strings.Join(fields[1:], " ")
				procs = append(procs, SimpleProc{PID: pid, Name: name})
			}
		}
	}
	return procs
}

func listProcsWindows() []SimpleProc {
	var procs []SimpleProc
	cmd := exec.Command("tasklist", "/fo", "csv", "/nh")
	out, err := cmd.Output()
	if err != nil {
		return procs
	}

	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		// Simple CSV parsing - in production, use proper CSV parser
		fields := strings.Split(line, ",")
		if len(fields) >= 2 {
			name := strings.Trim(fields[0], "\"")
			pidStr := strings.Trim(fields[1], "\"")
			if pid := parseInt(pidStr); pid > 0 {
				procs = append(procs, SimpleProc{PID: pid, Name: name})
			}
		}
	}
	return procs
}

func parseInt(s string) int {
	var result int
	for _, c := range s {
		if c >= '0' && c <= '9' {
			result = result*10 + int(c-'0')
		} else {
			return 0
		}
	}
	return result
}

func isLabAddr(serverAddr string) bool {
	// ensure serverAddr is lab-only (very important): simple check (user must still ensure network isolation)
	if strings.HasPrefix(serverAddr, "127.") || strings.HasPrefix(serverAddr, "10.") || strings.HasPrefix(serverAddr, "192.168.") || strings.HasPrefix(serverAddr, "lab-agent") {
		return true
	}
	return false
}

// transmitter: sends bytes to lab controller using mTLS (lab-only)
func sendToLab(data []byte, serverAddr, caFile, certFile, keyFile string) error {
	// ensure serverAddr is lab-only (very important): simple check (user must still ensure network isolation)
	if !isLabAddr(serverAddr) {
		return fmt.Errorf("refusing to send to non-lab addr: %s", serverAddr)
	}

	// load CA
	caCert, err := ioutil.ReadFile(caFile)
	if err != nil {
		return err
	}
	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(caCert)

	// load client cert
	clientCert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return err
	}

	config := &tls.Config{
		Certificates: []tls.Certificate{clientCert},
		RootCAs:      caCertPool,
		ServerName:   "lab-agent", // must match server cert CN or SAN
		MinVersion:   tls.VersionTLS12,
	}

	conn, err := tls.Dial("tcp", serverAddr, config)
	if err != nil {
		return err
	}
	defer conn.Close()

	_, err = conn.Write(data)
	return err
}
