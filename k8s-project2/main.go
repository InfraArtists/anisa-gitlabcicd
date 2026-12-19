package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"time"
)

// Version, commit ID and commit date are read from the binary itself:
// "go build" stores the git info in it (see readBuildInfo).
var (
	version    = "dev"
	commit     = "unknown"
	commitDate = "unknown"
)

// readBuildInfo fills version, commit and commitDate from the git info that
// "go build" put into the binary. Version is the git tag (e.g. v1.2.3) when
// the commit has one, otherwise something like v0.0.0-20261219112236-4e8de2ce1d23.
func readBuildInfo() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}
	if v := info.Main.Version; v != "" && v != "(devel)" {
		version = v
	}
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			commit = s.Value[:min(8, len(s.Value))]
		case "vcs.time":
			commitDate = s.Value
		}
	}
}

// startTime is used to show the uptime of the pod.
var startTime = time.Now()

// ANSI color codes. kubectl logs shows them as colors in the terminal.
const (
	reset   = "\033[0m"
	bold    = "\033[1m"
	red     = "\033[31m"
	green   = "\033[32m"
	yellow  = "\033[33m"
	blue    = "\033[34m"
	magenta = "\033[35m"
	cyan    = "\033[36m"
	gray    = "\033[90m"
)

// useColor is false when NO_COLOR is set (https://no-color.org).
var useColor = os.Getenv("NO_COLOR") == ""

// paint wraps text in a color, unless colors are turned off.
func paint(color, text string) string {
	if !useColor {
		return text
	}
	return color + text + reset
}

// env returns the value of an environment variable, or a fallback.
func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

type infoLine struct {
	label string
	value string
	color string
}

// buildInfo collects everything we want to show about this build and pod.
// POD_NAME, POD_NAMESPACE, POD_IP and NODE_NAME come from the Kubernetes
// Downward API (see deploy/deployment.yaml).
func buildInfo() []infoLine {
	hostname, _ := os.Hostname()
	return []infoLine{
		{"Version", version, green},
		{"Commit ID", commit, yellow},
		{"Commit Date", commitDate, yellow},
		{"Go Version", runtime.Version(), cyan},
		{"OS/Arch", runtime.GOOS + "/" + runtime.GOARCH, cyan},
		{"Pod", env("POD_NAME", hostname), blue},
		{"Namespace", env("POD_NAMESPACE", "unknown"), blue},
		{"Pod IP", env("POD_IP", "unknown"), blue},
		{"Node", env("NODE_NAME", "unknown"), blue},
		{"Started At", startTime.UTC().Format(time.RFC3339), gray},
	}
}

// printBanner prints the build info as a colored box to the log.
func printBanner() {
	lines := buildInfo()
	border := strings.Repeat("═", 60)

	var b strings.Builder
	b.WriteString("\n" + paint(bold+cyan, "╔"+border+"╗") + "\n")
	b.WriteString(paint(bold+cyan, "║") + paint(bold+green, fmt.Sprintf("%-60s", "  go-webapp - build info")) + paint(bold+cyan, "║") + "\n")
	b.WriteString(paint(bold+cyan, "╠"+border+"╣") + "\n")
	for _, l := range lines {
		label := paint(bold+gray, fmt.Sprintf("  %-13s", l.label+":"))
		value := paint(bold+l.color, fmt.Sprintf("%-45s", l.value))
		b.WriteString(paint(bold+cyan, "║") + label + value + paint(bold+cyan, "║") + "\n")
	}
	b.WriteString(paint(bold+cyan, "╚"+border+"╝") + "\n")

	fmt.Fprint(os.Stdout, b.String())
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	hostname, _ := os.Hostname()
	fmt.Fprintf(w, "Hello from Go! version=%s commit=%s pod=%s\n", version, commit, hostname)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ok")
}

// infoHandler returns the same build info as the banner, as plain text.
func infoHandler(w http.ResponseWriter, r *http.Request) {
	for _, l := range buildInfo() {
		fmt.Fprintf(w, "%-13s %s\n", l.label+":", l.value)
	}
	fmt.Fprintf(w, "%-13s %s\n", "Uptime:", time.Since(startTime).Round(time.Second))
}

// logRequests prints one colored line per request (health checks are skipped,
// otherwise the readiness probe fills the log).
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		if r.URL.Path == "/health" {
			return
		}
		log.Printf("%s %s %s %s",
			paint(bold+green, r.Method),
			paint(cyan, r.URL.Path),
			paint(gray, r.RemoteAddr),
			paint(yellow, time.Since(start).String()),
		)
	})
}

func main() {
	readBuildInfo()
	printBanner()

	mux := http.NewServeMux()
	mux.HandleFunc("/", helloHandler)
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/info", infoHandler)

	log.Printf("%s version %s on %s",
		paint(bold+green, "starting"),
		paint(bold+yellow, version),
		paint(bold+cyan, ":8080"),
	)
	if err := http.ListenAndServe(":8080", logRequests(mux)); err != nil {
		log.Fatal(paint(bold+red, err.Error()))
	}
}
