package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type TestEvent struct {
	Time    time.Time `json:"Time"`
	Action  string    `json:"Action"`
	Package string    `json:"Package"`
	Test    string    `json:"Test"`
	Elapsed float64   `json:"Elapsed"`
	Output  string    `json:"Output"`
}

type PackageCoverage struct {
	Name       string
	Statements int
	Covered    int
	Percentage float64
}

func main() {
	fmt.Println("================================================================================")
	fmt.Println("                   TICKETFLOW API - TEST SUITE RUNNER                           ")
	fmt.Println("================================================================================")
	fmt.Println("Executing unit and integration test suites with statement coverage analysis...")
	fmt.Println()

	startTime := time.Now()

	// 1. Run tests with JSON output and coverage profile
	coverPkg := "github.com/switch247/ticket-sales-and-event-booking-system/api/internal/...,github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/..."
	cmd := exec.Command("go", "test", "-p=1", "-parallel=1", "-json", "-coverprofile=coverage.out", "-coverpkg="+coverPkg, "./tests/...")
	cmd.Env = os.Environ()

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating stdout pipe: %v\n", err)
		os.Exit(1)
	}
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting test runner: %v\n", err)
		os.Exit(1)
	}

	passCount := 0
	failCount := 0
	skipCount := 0
	var failedTests []string

	reader := bufio.NewReader(stdoutPipe)
	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			var event TestEvent
			if errJson := json.Unmarshal(line, &event); errJson == nil {
				if event.Test != "" {
					switch event.Action {
					case "pass":
						passCount++
					case "fail":
						failCount++
						failedTests = append(failedTests, fmt.Sprintf("%s / %s", event.Package, event.Test))
					case "skip":
						skipCount++
					}
				}
			}
		}
		if err != nil {
			if err != io.EOF {
				fmt.Fprintf(os.Stderr, "Error reading test output: %v\n", err)
			}
			break
		}
	}

	cmdErr := cmd.Wait()
	duration := time.Since(startTime)
	totalTests := passCount + failCount + skipCount

	// 2. Parse coverage report
	_ = cleanCoverageProfile("coverage.out")
	pkgCoverageMap, totalCoverage := parseCoverage("coverage.out")

	// 3. Print Results Summary
	fmt.Println("--------------------------------------------------------------------------------")
	fmt.Println("                           TEST EXECUTION SUMMARY                               ")
	fmt.Println("--------------------------------------------------------------------------------")
	fmt.Printf("  Total Tests Run:  %d\n", totalTests)
	fmt.Printf("  Passed:           %d\n", passCount)
	fmt.Printf("  Failed:           %d\n", failCount)
	fmt.Printf("  Skipped:          %d\n", skipCount)
	fmt.Printf("  Total Duration:   %.2fs\n", duration.Seconds())

	if len(failedTests) > 0 {
		fmt.Println("\n  Failures Detected:")
		for _, f := range failedTests {
			fmt.Printf("    - %s\n", f)
		}
	}

	// 4. Print Layer & Package Coverage Breakdown Table
	fmt.Println()
	fmt.Println("--------------------------------------------------------------------------------")
	fmt.Println("                       STATEMENT COVERAGE BREAKDOWN                             ")
	fmt.Println("--------------------------------------------------------------------------------")
	fmt.Printf("  %-45s %12s\n", "PACKAGE / LAYER", "COVERAGE")
	fmt.Println("  ----------------------------------------------------------------------------")

	var pkgNames []string
	for name := range pkgCoverageMap {
		pkgNames = append(pkgNames, name)
	}
	sort.Strings(pkgNames)

	for _, name := range pkgNames {
		cov := pkgCoverageMap[name]
		shortName := simplifyPackageName(name)
		statusMark := "[PASS]"
		if cov < 90.0 {
			statusMark = "[WARN]"
		}
		if cov < 80.0 {
			statusMark = "[FAIL]"
		}
		fmt.Printf("  %-45s %10.1f%%  %s\n", shortName, cov, statusMark)
	}

	fmt.Println("  ----------------------------------------------------------------------------")
	fmt.Printf("  %-45s %10.1f%%\n", "OVERALL APPLICATION COVERAGE", totalCoverage)
	fmt.Println("--------------------------------------------------------------------------------")

	targetMet := totalCoverage >= 95.0 && cmdErr == nil && failCount == 0
	if targetMet {
		fmt.Println("  STATUS: SUCCESS - All tests passed and code coverage exceeds 95% requirement!")
	} else {
		if totalCoverage < 95.0 {
			fmt.Printf("  STATUS: INSUFFICIENT COVERAGE - Got %.1f%% (minimum requirement is 95.0%%)\n", totalCoverage)
		}
		if failCount > 0 || cmdErr != nil {
			fmt.Println("  STATUS: TEST FAILURES ENCOUNTERED")
		}
	}
	fmt.Println("================================================================================")

	if !targetMet {
		os.Exit(1)
	}
}

func simplifyPackageName(pkg string) string {
	const prefix = "github.com/switch247/ticket-sales-and-event-booking-system/api/"
	cleaned := strings.TrimPrefix(pkg, prefix)
	return cleaned
}

func parseCoverage(profilePath string) (map[string]float64, float64) {
	cmd := exec.Command("go", "tool", "cover", "-func", profilePath)
	out, err := cmd.Output()
	if err != nil {
		return nil, 0.0
	}

	pkgLines := make(map[string][]float64)
	totalPct := 0.0

	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	re := regexp.MustCompile(`^(.+?):\d+:\s+\S+\s+([0-9.]+)%`)
	totalRe := regexp.MustCompile(`total:\s+\(statements\)\s+([0-9.]+)%`)

	for scanner.Scan() {
		line := scanner.Text()
		if m := totalRe.FindStringSubmatch(line); len(m) > 1 {
			totalPct, _ = strconv.ParseFloat(m[1], 64)
			continue
		}

		if m := re.FindStringSubmatch(line); len(m) > 2 {
			filePath := m[1]
			pct, _ := strconv.ParseFloat(m[2], 64)
			dir := filepath.Dir(filePath)
			pkgLines[dir] = append(pkgLines[dir], pct)
		}
	}

	result := make(map[string]float64)
	for dir, vals := range pkgLines {
		if len(vals) == 0 {
			continue
		}
		sum := 0.0
		for _, v := range vals {
			sum += v
		}
		result[dir] = sum / float64(len(vals))
	}

	return result, totalPct
}

func cleanCoverageProfile(profilePath string) error {
	data, err := os.ReadFile(profilePath)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	var filtered []string
	for _, line := range lines {
		// Filter out auto-generated files from gqlgen and mocks/docs
		if strings.Contains(line, "/generated/") || strings.Contains(line, "_gen.go") || strings.Contains(line, "/docs/swagger/") {
			continue
		}
		filtered = append(filtered, line)
	}
	return os.WriteFile(profilePath, []byte(strings.Join(filtered, "\n")), 0644)
}
