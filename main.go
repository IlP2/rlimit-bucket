package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type payload struct {
	Source string `json:"source"`
	ID     string `json:"id"`
}

type report struct {
	Accepted int            `json:"accepted"`
	Rejected int            `json:"rejected"`
	ByKey    map[string]int `json:"rejected_by_key"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("rlimit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rate := fs.Float64("rate", 5, "tokens added per second")
	burst := fs.Int("burst", 10, "maximum tokens per key")
	webhook := fs.String("url", "", "optional URL for the final JSON report")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *rate <= 0 || *burst <= 0 {
		fmt.Fprintln(stderr, "rate and burst must be positive")
		return 2
	}
	limiter, err := NewLimiter(*rate, *burst)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	scanner := bufio.NewScanner(stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		key := keyFromLine(line)
		if limiter.Allow(key) {
			fmt.Fprintf(stdout, "allow %s\n", key)
		} else {
			fmt.Fprintf(stdout, "reject %s\n", key)
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(stderr, "read input: %v\n", err)
		return 1
	}

	snapshot := limiter.Snapshot()
	result := report{
		Accepted: snapshot.Allowed,
		Rejected: snapshot.Rejected,
		ByKey:    snapshot.RejectedByKey,
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(result); err != nil {
		fmt.Fprintf(stderr, "write report: %v\n", err)
		return 1
	}
	if *webhook != "" {
		if err := postReport(*webhook, result); err != nil {
			fmt.Fprintf(stderr, "webhook: %v\n", err)
			return 1
		}
	}
	return 0
}

func keyFromLine(line string) string {
	var p payload
	if err := json.Unmarshal([]byte(line), &p); err == nil && p.Source != "" {
		return p.Source
	}
	return line
}

func postReport(url string, r report) error {
	body, err := json.Marshal(r)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(url, "application/json", strings.NewReader(string(body)))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("unexpected status %s", resp.Status)
	}
	return nil
}
