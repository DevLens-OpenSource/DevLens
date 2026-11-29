// Command shipcheck is a CLI for running ShipCheck against a repository
// through the DevLens gateway. It supports local usage without a hosted
// account: point it at your gateway URL and a repo URL.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"
	"bytes"
)

func main() {
	var gateway, repo, format, severity string
	var failOnCritical bool
	flag.StringVar(&gateway, "gateway", "http://localhost:8080", "DevLens gateway URL")
	flag.StringVar(&repo, "repo", "", "GitHub repository URL to analyse (https://github.com/owner/repo)")
	flag.StringVar(&format, "format", "json", "output format: json|markdown|sarif")
	flag.StringVar(&severity, "severity", "", "only show findings at or above this severity")
	flag.BoolVar(&failOnCritical, "fail-on-critical", false, "exit non-zero if any confirmed Critical finding exists")
	flag.Parse()

	if repo == "" {
		fmt.Fprintln(os.Stderr, "usage: shipcheck -repo <url> [-format json|markdown|sarif] [-fail-on-critical]")
		os.Exit(2)
	}

	client := &http.Client{Timeout: 5 * time.Minute}

	// 1. Create job.
	createBody, _ := json.Marshal(map[string]any{
		"source": map[string]string{"type": "github", "url": repo},
	})
	resp, err := client.Post(gateway+"/api/v1/jobs", "application/json", bytes.NewReader(createBody))
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to create job:", err)
		os.Exit(1)
	}
	var createResp struct {
		Data struct {
			JobID string `json:"jobId"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&createResp); err != nil {
		fmt.Fprintln(os.Stderr, "bad create response:", err)
		os.Exit(1)
	}
	resp.Body.Close()
	jobID := createResp.Data.JobID
	fmt.Fprintln(os.Stderr, "job:", jobID)

	// 2. Poll until terminal.
	var jobStatus string
	for i := 0; i < 120; i++ {
		time.Sleep(2 * time.Second)
		jresp, err := client.Get(gateway + "/api/v1/jobs/" + jobID)
		if err != nil {
			continue
		}
		var job struct {
			Data struct {
				Status string `json:"status"`
				Result struct {
					ShipCheckReportID string `json:"shipCheckReportId"`
				} `json:"result"`
			} `json:"data"`
		}
		jerr := json.NewDecoder(jresp.Body).Decode(&job)
		jresp.Body.Close()
		if jerr != nil {
			continue
		}
		jobStatus = job.Data.Status
		if job.Data.Status == "completed" || job.Data.Status == "failed" {
			if job.Data.Status == "completed" && job.Data.Result.ShipCheckReportID != "" {
				streamReport(client, gateway, job.Data.Result.ShipCheckReportID, format, severity, failOnCritical)
				return
			}
			break
		}
	}
	fmt.Fprintln(os.Stderr, "job ended with status:", jobStatus)
	os.Exit(1)
}

func streamReport(client *http.Client, gateway, reportID, format, severity string, failOnCritical bool) {
	u := fmt.Sprintf("%s/api/v1/shipcheck/%s/export?format=%s", gateway, reportID, format)
	if severity != "" {
		u += "&severity=" + severity
	}
	resp, err := client.Get(u)
	if err != nil {
		fmt.Fprintln(os.Stderr, "export failed:", err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	body, _ := readAll(resp.Body)
	fmt.Print(string(body))

	if failOnCritical {
		if hasCritical(resp.Header.Get("Content-Type"), body) {
			fmt.Fprintln(os.Stderr, "\nFAIL: confirmed Critical findings present")
			os.Exit(1)
		}
	}
}

func readAll(r interface{ Read([]byte) (int, error) }) ([]byte, error) {
	var out []byte
	buf := make([]byte, 4096)
	for {
		n, err := r.Read(buf)
		out = append(out, buf[:n]...)
		if err != nil {
			if err.Error() == "EOF" {
				return out, nil
			}
			return out, err
		}
	}
}

func hasCritical(contentType string, body []byte) bool {
	// Simple heuristic: if the body contains "critical" in a findings context.
	return bytes.Contains(bytes.ToLower(body), []byte("\"severity\":\"critical\""))
}
