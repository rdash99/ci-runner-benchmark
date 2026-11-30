// Command report turns the phase timestamps a benchmark job recorded into a
// job summary (Markdown) and one machine-readable BENCH_RESULT line.
//
// The stamps file has one "<phase> <unix-ms>" line per phase boundary, in
// order; each phase's duration is the gap to the previous line.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

type phase struct {
	Name    string  `json:"name"`
	Seconds float64 `json:"seconds"`
}

func main() {
	stamps := flag.String("stamps", "", "stamps file")
	bench := flag.String("bench", "", "cpubench JSON results (optional)")
	leg := flag.String("leg", "", "leg name, e.g. go or rust")
	set := flag.String("set", "", "runner set, e.g. github-hosted")
	target := flag.String("target", "", "target, e.g. linux-x64")
	mode := flag.String("cache-mode", "", "cold or warm")
	hit := flag.String("cache-hit", "", "whether the cache restore hit")
	flag.Parse()

	f, err := os.Open(*stamps)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var names []string
	var times []int64
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) != 2 {
			continue
		}
		ms, err := strconv.ParseInt(fs[1], 10, 64)
		if err != nil {
			continue
		}
		names = append(names, fs[0])
		times = append(times, ms)
	}
	f.Close()
	if len(times) < 2 {
		fmt.Fprintln(os.Stderr, "report: need at least two stamps")
		os.Exit(1)
	}
	var phases []phase
	for i := 1; i < len(times); i++ {
		phases = append(phases, phase{names[i], float64(times[i]-times[i-1]) / 1000})
	}
	total := float64(times[len(times)-1]-times[0]) / 1000

	hw := hardware()
	res := map[string]any{
		"leg": *leg, "set": *set, "target": *target, "cache_mode": *mode, "cache_hit": *hit,
		"total_seconds": total, "phases": phases, "hardware": hw,
		"run_id": os.Getenv("GITHUB_RUN_ID"), "sha": os.Getenv("GITHUB_SHA"),
		"image": strings.TrimSpace(os.Getenv("ImageOS") + " " + os.Getenv("ImageVersion")),
	}
	var md strings.Builder
	fmt.Fprintf(&md, "### %s / %s / %s (%s cache)\n\n", *leg, *set, *target, *mode)
	md.WriteString("| phase | seconds |\n|---|---:|\n")
	for _, p := range phases {
		fmt.Fprintf(&md, "| %s | %.1f |\n", p.Name, p.Seconds)
	}
	fmt.Fprintf(&md, "| **total (first step to last)** | **%.1f** |\n\n", total)
	fmt.Fprintf(&md, "Cache hit: `%s`. Hardware: %s, %d logical CPUs, %s, %s/%s.\n\n",
		*hit, hw["cpu"], hw["cpus"], hw["memory"], runtime.GOOS, runtime.GOARCH)
	if *bench != "" {
		if b, err := os.ReadFile(*bench); err == nil {
			var br struct {
				Total   float64 `json:"total_seconds"`
				Results []struct {
					Name    string  `json:"name"`
					Seconds float64 `json:"seconds"`
					MBps    float64 `json:"mb_per_s"`
				} `json:"results"`
			}
			if json.Unmarshal(b, &br) == nil {
				res["cpubench_total_seconds"] = br.Total
				res["cpubench"] = br.Results
				md.WriteString("<details><summary>CPU benchmark</summary>\n\n| op | s | MiB/s |\n|---|---:|---:|\n")
				for _, r := range br.Results {
					fmt.Fprintf(&md, "| %s | %.3f | %.0f |\n", r.Name, r.Seconds, r.MBps)
				}
				md.WriteString("\n</details>\n")
			}
		}
	}
	if p := os.Getenv("GITHUB_STEP_SUMMARY"); p != "" {
		if sf, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			sf.WriteString(md.String())
			sf.Close()
		}
	}
	fmt.Print(md.String())
	line, _ := json.Marshal(res)
	fmt.Printf("BENCH_RESULT %s\n", line)
}

func hardware() map[string]any {
	hw := map[string]any{"cpus": runtime.NumCPU(), "cpu": "unknown", "memory": "unknown"}
	switch runtime.GOOS {
	case "linux":
		if b, err := os.ReadFile("/proc/cpuinfo"); err == nil {
			for _, l := range strings.Split(string(b), "\n") {
				k, v, ok := strings.Cut(l, ":")
				k = strings.TrimSpace(k)
				if ok && (k == "model name" || k == "Model" || k == "CPU part") {
					hw["cpu"] = strings.TrimSpace(v)
					if k == "model name" {
						break
					}
				}
			}
		}
		if b, err := os.ReadFile("/proc/meminfo"); err == nil {
			for _, l := range strings.Split(string(b), "\n") {
				if strings.HasPrefix(l, "MemTotal:") {
					if kb, err := strconv.ParseFloat(strings.Fields(l)[1], 64); err == nil {
						hw["memory"] = fmt.Sprintf("%.1f GiB RAM", kb/(1<<20))
					}
				}
			}
		}
	case "darwin":
		if out, err := exec.Command("sysctl", "-n", "machdep.cpu.brand_string").Output(); err == nil {
			hw["cpu"] = strings.TrimSpace(string(out))
		}
		if out, err := exec.Command("sysctl", "-n", "hw.memsize").Output(); err == nil {
			if b, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64); err == nil {
				hw["memory"] = fmt.Sprintf("%.1f GiB RAM", b/(1<<30))
			}
		}
	case "windows":
		if out, err := exec.Command("reg", "query", `HKLM\HARDWARE\DESCRIPTION\System\CentralProcessor\0`, "/v", "ProcessorNameString").Output(); err == nil {
			for _, l := range strings.Split(string(out), "\n") {
				if i := strings.Index(l, "REG_SZ"); i >= 0 {
					hw["cpu"] = strings.TrimSpace(l[i+len("REG_SZ"):])
				}
			}
		}
		if out, err := exec.Command("powershell", "-NoProfile", "-Command", "(Get-CimInstance Win32_ComputerSystem).TotalPhysicalMemory").Output(); err == nil {
			if b, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64); err == nil {
				hw["memory"] = fmt.Sprintf("%.1f GiB RAM", b/(1<<30))
			}
		}
	}
	return hw
}
