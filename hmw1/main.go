package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const defaultTimeoutMS = 1000

var (
	serviceOnce  sync.Once
	portServices map[int]string
)

type scanResult struct {
	index   int
	port    int
	state   string
	service string
}

// hello
func main() {
	host, portSpec, timeout, err := parseInput(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		printUsage()
		os.Exit(1)
	}

	ports, err := parsePorts(portSpec)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid ports: %v\n", err)
		os.Exit(1)
	}

	results := make([]scanResult, len(ports))
	resultCh := make(chan scanResult)

	var wg sync.WaitGroup
	for index, port := range ports {
		wg.Add(1)
		go func(idx, port int) {
			defer wg.Done()

			address := net.JoinHostPort(host, strconv.Itoa(port))
			conn, err := net.DialTimeout("tcp", address, timeout)

			state := "open"
			if err != nil {
				state = "closed"
			}

			if conn != nil {
				conn.Close()
			}

			resultCh <- scanResult{
				index:   idx,
				port:    port,
				state:   state,
				service: serviceName(port),
			}
		}(index, port)
	}

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	for result := range resultCh {
		results[result.index] = result
	}

	fmt.Println("PORT STATE SERVICE")
	for _, result := range results {
		fmt.Printf("%d/tcp %s %s\n", result.port, result.state, result.service)
	}
}

func parseInput(args []string) (string, string, time.Duration, error) {
	host := ""
	portSpec := ""
	timeoutMS := defaultTimeoutMS

	for i := 0; i < len(args); i++ {
		arg := args[i]

		switch {
		case arg == "-t":
			i++
			if i >= len(args) {
				return "", "", 0, fmt.Errorf("missing value for -t")
			}
			val := args[i]
			ms, err := strconv.Atoi(val)
			if err != nil {
				return "", "", 0, fmt.Errorf("invalid timeout %q: %w", val, err)
			}
			if ms < 0 {
				return "", "", 0, fmt.Errorf("timeout must be non-negative")
			}
			timeoutMS = ms
		case strings.HasPrefix(arg, "-t="):
			val := strings.TrimPrefix(arg, "-t=")
			if val == "" {
				return "", "", 0, fmt.Errorf("missing value for -t")
			}
			ms, err := strconv.Atoi(val)
			if err != nil {
				return "", "", 0, fmt.Errorf("invalid timeout %q: %w", val, err)
			}
			if ms < 0 {
				return "", "", 0, fmt.Errorf("timeout must be non-negative")
			}
			timeoutMS = ms
		case strings.HasPrefix(arg, "-"):
			return "", "", 0, fmt.Errorf("unknown flag %s", arg)
		default:
			if host == "" {
				host = arg
			} else if portSpec == "" {
				portSpec = arg
			} else {
				return "", "", 0, fmt.Errorf("unexpected argument %s", arg)
			}
		}
	}

	if host == "" || portSpec == "" {
		return "", "", 0, fmt.Errorf("host and port list are required")
	}

	return host, portSpec, time.Duration(timeoutMS) * time.Millisecond, nil
}

func parsePorts(spec string) ([]int, error) {
	parts := strings.Split(spec, ",")
	ports := make([]int, 0, len(parts))

	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			return nil, fmt.Errorf("empty port entry")
		}

		port, err := strconv.Atoi(trimmed)
		if err != nil {
			return nil, fmt.Errorf("invalid port %q: %w", trimmed, err)
		}

		if port <= 0 || port > 65535 {
			return nil, fmt.Errorf("port %d out of range", port)
		}

		ports = append(ports, port)
	}

	if len(ports) == 0 {
		return nil, fmt.Errorf("no ports provided")
	}

	return ports, nil
}

func serviceName(port int) string {
	serviceOnce.Do(loadServiceNames)
	if name, ok := portServices[port]; ok {
		return name
	}
	return "unknown"
}

func loadServiceNames() {
	portServices = make(map[int]string)

	file, err := os.Open("/etc/services")
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		if idx := strings.Index(line, "#"); idx >= 0 {
			line = line[:idx]
		}

		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		name := fields[0]
		portProto := fields[1]

		parts := strings.Split(portProto, "/")
		if len(parts) != 2 {
			continue
		}

		port, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}

		if parts[1] != "tcp" {
			continue
		}

		if _, exists := portServices[port]; !exists {
			portServices[port] = name
		}
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "Usage: %s <host> <port1,port2,...> [-t timeout_ms]\n", os.Args[0])
}
