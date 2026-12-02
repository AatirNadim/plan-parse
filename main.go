package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/AatirNadim/plan-parse/pkg/banner"
	"github.com/AatirNadim/plan-parse/pkg/core"
	"github.com/AatirNadim/plan-parse/pkg/runner"
	"github.com/AatirNadim/plan-parse/pkg/server"
)

var version = "dev"

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}

func main() {
	var (
		planPath    string
		dirPath     string
		port        int
		addr        string
		noBrowser   bool
		noBanner    bool
		showVersion bool
		collapsed   bool
		planTimeout time.Duration
	)

	flag.StringVar(&planPath, "plan", "", "Path to Terraform plan JSON file")
	flag.StringVar(&dirPath, "dir", "", "Path to directory containing Terraform configuration files")
	flag.IntVar(&port, "port", 9000, "Port to listen on")
	flag.StringVar(&addr, "addr", "127.0.0.1", "Address to bind to")
	flag.BoolVar(&noBrowser, "no-browser", false, "Do not automatically open browser")
	flag.BoolVar(&noBanner, "no-banner", false, "Do not display the startup banner")
	flag.BoolVar(&showVersion, "version", false, "Print version information and exit")
	flag.BoolVar(&showVersion, "v", false, "Print version information and exit (shorthand)")
	flag.BoolVar(&collapsed, "collapsed", true, "Start with graph collapsed to mutating resources")
	flag.DurationVar(&planTimeout, "plan-timeout", 30*time.Minute, "Maximum time for Terraform plan and show (0 disables timeout)")
	flag.Parse()

	if showVersion {
		fmt.Printf("plan-parse %s\n", version)
		return
	}

	if planPath != "" && dirPath != "" {
		log.Fatalf("Error: -plan and -dir flags are mutually exclusive. Please provide either a plan file or a directory, not both.")
	}

	if planPath == "" && dirPath == "" && flag.NArg() > 0 {
		arg := flag.Arg(0)
		fi, err := os.Stat(arg)
		if err == nil && fi.IsDir() {
			dirPath = arg
		} else {
			planPath = arg
		}
	}

	var cliGraph *core.Graph

	if planPath != "" {
		absPlanPath, err := filepath.Abs(planPath)
		if err != nil {
			log.Fatalf("Error resolving plan path: %v", err)
		}

		log.Printf("Validating plan file: %s", absPlanPath)
		plan, err := core.ValidatePlanFile(absPlanPath)
		if err != nil {
			log.Fatalf("Plan validation failed: %v", err)
		}

		planDir := filepath.Dir(absPlanPath)
		parser := core.NewParser(plan, planDir)
		graph, err := parser.GenerateGraph()
		if err != nil {
			log.Fatalf("Failed to generate DAG from plan: %v", err)
		}

		cliGraph = graph
		log.Printf("Successfully loaded plan: %d resources (%d to create, %d to update, %d to delete, %d to replace)",
			graph.Summary.Total, graph.Summary.Create, graph.Summary.Update, graph.Summary.Delete, graph.Summary.Replace)
	} else if dirPath != "" {
		absDir, err := filepath.Abs(dirPath)
		if err != nil {
			log.Fatalf("Error resolving directory path: %v", err)
		}

		log.Printf("Validating Terraform directory: %s", absDir)
		ctx := context.Background()
		cancel := func() {}
		if planTimeout > 0 {
			ctx, cancel = context.WithTimeout(ctx, planTimeout)
		}
		planData, err := runner.GeneratePlanJSONContext(ctx, absDir)
		cancel()
		if err != nil {
			var runnerErr *runner.RunnerError
			if errors.As(err, &runnerErr) {
				fmt.Print(runnerErr.FormatCLI())
				log.Fatalf("Plan generation failed")
			}
			log.Fatalf("Plan generation failed: %v", err)
		}

		plan, err := core.ValidatePlanBytes(planData)
		if err != nil {
			log.Fatalf("Plan validation failed: %v", err)
		}

		parser := core.NewParser(plan, absDir)
		graph, err := parser.GenerateGraph()
		if err != nil {
			log.Fatalf("Failed to generate DAG from plan: %v", err)
		}

		cliGraph = graph
		log.Printf("Successfully loaded plan: %d resources (%d to create, %d to update, %d to delete, %d to replace)",
			graph.Summary.Total, graph.Summary.Create, graph.Summary.Update, graph.Summary.Delete, graph.Summary.Replace)
	}

	srv := server.NewServer(addr, port, cliGraph)
	srv.SetCollapsed(collapsed)

	serverURL := fmt.Sprintf("http://%s:%d", addr, port)

	if !noBanner {
		var summary *core.Summary
		if cliGraph != nil {
			summary = &cliGraph.Summary
		}
		_ = banner.Print(os.Stdout, banner.Config{
			Version:   version,
			ServerURL: serverURL,
			PlanPath:  planPath,
			DirPath:   dirPath,
			Summary:   summary,
		})
	}

	if !noBrowser {
		go func() {
			// Small delay for listener to bind
			time.Sleep(200 * time.Millisecond)
			log.Printf("Opening browser at %s", serverURL)
			_ = openBrowser(serverURL)
		}()
	}

	log.Printf("Plan-parse %s starting at %s ...", version, serverURL)
	if err := srv.Start(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
