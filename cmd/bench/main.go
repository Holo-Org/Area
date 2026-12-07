// Command bench measures the time, CPU time and peak memory of one password
// hash for several algorithms and parameter sets, and how many hashes run at
// once inside a memory budget.
//
// Peak memory comes from the operating system (getrusage, ru_maxrss) of a child
// process that does nothing else, minus the same measurement for a child that
// hashes nothing. A parent run starts the children and prints Markdown.
package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/crypto/scrypt"
)

type config struct {
	name string
	note string
	run  func(password, salt []byte)
}

func argon(name, note string, m, t uint32, p uint8) config {
	return config{name, note, func(pw, salt []byte) { argon2.IDKey(pw, salt, t, m, p, 32) }}
}

func bc(cost int) config {
	return config{fmt.Sprintf("bcrypt-cost%d", cost), "x/crypto/bcrypt", func(pw, _ []byte) {
		if _, err := bcrypt.GenerateFromPassword(pw, cost); err != nil {
			panic(err)
		}
	}}
}

var configs = []config{
	{"noop", "baseline: one SHA-256", func(pw, salt []byte) { sha256.Sum256(append(pw, salt...)) }},
	argon("argon2id-m47104-t1-p1", "OWASP set 1", 47104, 1, 1),
	argon("argon2id-m19456-t2-p1", "OWASP set 2", 19456, 2, 1),
	argon("argon2id-m12288-t3-p1", "OWASP set 3", 12288, 3, 1),
	argon("argon2id-m9216-t4-p1", "OWASP set 4", 9216, 4, 1),
	argon("argon2id-m7168-t5-p1", "OWASP set 5", 7168, 5, 1),
	argon("argon2id-m65536-t3-p4", "RFC 9106 SECOND", 65536, 3, 4),
	argon("argon2id-m2097152-t1-p4", "RFC 9106 FIRST", 2097152, 1, 4),
	bc(10),
	bc(12),
	{"scrypt-N131072-r8-p1", "OWASP scrypt set 1", func(pw, salt []byte) {
		if _, err := scrypt.Key(pw, salt, 1<<17, 8, 1, 32); err != nil {
			panic(err)
		}
	}},
	{"pbkdf2-sha256-600000", "OWASP PBKDF2 (FIPS)", func(pw, salt []byte) {
		if _, err := pbkdf2.Key(sha256.New, string(pw), salt, 600000, 32); err != nil {
			panic(err)
		}
	}},
}

func find(name string) config {
	for _, c := range configs {
		if c.name == name {
			return c
		}
	}
	fmt.Fprintln(os.Stderr, "unknown config", name)
	os.Exit(2)
	return config{}
}

type childResult struct {
	RoundMS []float64 `json:"round_ms"`
}

// child hashes k passwords at once, rounds times, and prints the wall time of
// each round.
func child(name string, k, rounds int) {
	c := find(name)
	pw := []byte("correct horse battery staple")
	salt := make([]byte, 16)
	rand.Read(salt)
	var res childResult
	for r := 0; r < rounds; r++ {
		var wg sync.WaitGroup
		start := time.Now()
		for i := 0; i < k; i++ {
			wg.Add(1)
			go func() { defer wg.Done(); c.run(pw, salt) }()
		}
		wg.Wait()
		res.RoundMS = append(res.RoundMS, float64(time.Since(start).Microseconds())/1000)
	}
	json.NewEncoder(os.Stdout).Encode(res)
}

type measurement struct {
	RoundMS  []float64
	CPUMS    float64 // user + system CPU time of the whole child process
	RSSBytes int64   // peak resident set size of the child process
}

func maxrssBytes(ru *syscall.Rusage) int64 {
	if runtime.GOOS == "darwin" {
		return int64(ru.Maxrss) // bytes
	}
	return int64(ru.Maxrss) * 1024 // kibibytes on Linux
}

// measure starts a child and reads its results and resource usage.
func measure(name string, k, rounds, procs int) measurement {
	self, _ := os.Executable()
	cmd := exec.Command(self, "-child", "-cfg", name, "-k", strconv.Itoa(k), "-rounds", strconv.Itoa(rounds))
	cmd.Env = append(os.Environ(), "GOMAXPROCS="+strconv.Itoa(procs))
	var out strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		panic(fmt.Sprintf("%s k=%d: %v", name, k, err))
	}
	var cr childResult
	if err := json.Unmarshal([]byte(out.String()), &cr); err != nil {
		panic(err)
	}
	ru := cmd.ProcessState.SysUsage().(*syscall.Rusage)
	cpu := float64(ru.Utime.Sec*1e6+int64(ru.Utime.Usec)+ru.Stime.Sec*1e6+int64(ru.Stime.Usec)) / 1000
	return measurement{cr.RoundMS, cpu, maxrssBytes(ru)}
}

func median(xs []float64) float64 {
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	return s[len(s)/2]
}

const mib = 1 << 20

func cmdOutput(name string, args ...string) string {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return "unavailable"
	}
	return strings.TrimSpace(string(out))
}

func environment() {
	fmt.Println("## Environment")
	fmt.Println()
	fmt.Println("- `uname -a`:", cmdOutput("uname", "-a"))
	if runtime.GOOS == "darwin" {
		fmt.Println("- CPU:", cmdOutput("sysctl", "-n", "machdep.cpu.brand_string"),
			"| logical CPUs:", cmdOutput("sysctl", "-n", "hw.logicalcpu"),
			"| RAM bytes:", cmdOutput("sysctl", "-n", "hw.memsize"))
	} else {
		fmt.Println("- CPU:", cmdOutput("sh", "-c", "grep -m1 'model name' /proc/cpuinfo"),
			"| logical CPUs:", runtime.NumCPU(),
			"| RAM:", cmdOutput("sh", "-c", "grep -m1 MemTotal /proc/meminfo"))
	}
	fmt.Println("-", runtime.Version(), runtime.GOOS+"/"+runtime.GOARCH)
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, d := range bi.Deps {
			if d.Path == "golang.org/x/crypto" {
				fmt.Println("- golang.org/x/crypto", d.Version)
			}
		}
	}
	fmt.Println("- run at", time.Now().UTC().Format(time.RFC3339))
	fmt.Println()
}

func parent(reps int) {
	allProcs := runtime.NumCPU()
	environment()

	base := measure("noop", 1, 1, allProcs)

	fmt.Println("## One hash: time and CPU")
	fmt.Println()
	fmt.Printf("Median wall time of %d sequential hashes in one process (GOMAXPROCS=%d). CPU is user+system time of the process divided by the hashes, minus the same process with a one-SHA-256 baseline.\n\n", reps, allProcs)
	fmt.Println("| Config | Note | Wall median (ms) | Wall min-max (ms) | CPU per hash (ms) | Peak RSS after the sequential hashes (MiB) |")
	fmt.Println("|---|---|---:|---:|---:|---:|")
	for _, c := range configs[1:] {
		r := reps
		if strings.Contains(c.name, "m2097152") {
			r = 3
		}
		m := measure(c.name, 1, r, allProcs)
		sorted := append([]float64(nil), m.RoundMS...)
		sort.Float64s(sorted)
		cpu := (m.CPUMS - base.CPUMS) / float64(r)
		fmt.Printf("| %s | %s | %.1f | %.1f-%.1f | %.1f | %.1f |\n", c.name, c.note, median(m.RoundMS), sorted[0], sorted[len(sorted)-1], cpu, float64(m.RSSBytes-base.RSSBytes)/mib)
	}
	fmt.Println()

	fmt.Println("## Memory and how many hashes fit in a budget")
	fmt.Println()
	fmt.Printf("Baseline process (one SHA-256): peak RSS %.1f MiB. A child starts k hashes at once, one round, and exits; its peak RSS is read from the OS. \"Per hash\" is (RSS with 8 hashes - RSS with 1 hash) / 7, so it includes Go's heap overhead and not-yet-collected garbage. \"Fit\" is the largest k whose measured peak RSS stays within the budget, found by starting from (budget - baseline) / per hash and stepping down until the check passes.\n\n", float64(base.RSSBytes)/mib)
	fmt.Println("| Config | Algorithm memory (MiB) | Peak RSS, 1 hash (MiB) | Per hash (MiB) | Fit in 1 GiB | Fit in 2 GiB |")
	fmt.Println("|---|---:|---:|---:|---:|---:|")
	algMem := map[string]float64{
		"argon2id-m47104-t1-p1": 46, "argon2id-m19456-t2-p1": 19, "argon2id-m12288-t3-p1": 12,
		"argon2id-m9216-t4-p1": 9, "argon2id-m7168-t5-p1": 7, "argon2id-m65536-t3-p4": 64,
		"argon2id-m2097152-t1-p4": 2048, "bcrypt-cost10": 0.004, "bcrypt-cost12": 0.004,
		"scrypt-N131072-r8-p1": 128, "pbkdf2-sha256-600000": 0,
	}
	for _, c := range configs[1:] {
		one := measure(c.name, 1, 1, allProcs)
		var per float64
		big := strings.Contains(c.name, "m2097152")
		if big {
			per = float64(one.RSSBytes-base.RSSBytes) / mib
		} else {
			eight := measure(c.name, 8, 1, allProcs)
			per = float64(eight.RSSBytes-one.RSSBytes) / 7 / mib
		}
		cells := []string{}
		for _, budget := range []int64{1 << 30, 2 << 30} {
			if per*mib < 1<<20 { // under 1 MiB per hash: memory is not the limit
				cells = append(cells, "not memory-bound")
				continue
			}
			k := int((float64(budget) - float64(base.RSSBytes)) / (per * mib))
			if k < 1 {
				cells = append(cells, "0")
				continue
			}
			for ; k > 0; k-- {
				if measure(c.name, k, 1, allProcs).RSSBytes <= budget {
					break
				}
			}
			cells = append(cells, strconv.Itoa(k))
		}
		fmt.Printf("| %s | %.3g | %.1f | %.1f | %s | %s |\n", c.name, algMem[c.name],
			float64(one.RSSBytes-base.RSSBytes)/mib, per, cells[0], cells[1])
	}
	fmt.Println()

	fmt.Println("## Burst of simultaneous sign-ins on few cores")
	fmt.Println()
	fmt.Println("k hashes start at the same moment; the figure is the time until the last one finishes (median of 5 rounds). GOMAXPROCS limits the threads Go runs, so it approximates a host with that many cores. It does not reproduce a slower core.")
	fmt.Println()
	fmt.Println("| Config | GOMAXPROCS | k=1 (ms) | k=4 (ms) | k=8 (ms) | k=16 (ms) |")
	fmt.Println("|---|---:|---:|---:|---:|---:|")
	for _, name := range []string{"argon2id-m19456-t2-p1", "argon2id-m47104-t1-p1", "argon2id-m65536-t3-p4", "bcrypt-cost10", "bcrypt-cost12"} {
		for _, procs := range []int{1, 2, allProcs} {
			row := []string{}
			for _, k := range []int{1, 4, 8, 16} {
				m := measure(name, k, 5, procs)
				row = append(row, fmt.Sprintf("%.0f", median(m.RoundMS)))
			}
			fmt.Printf("| %s | %d | %s |\n", name, procs, strings.Join(row, " | "))
		}
	}
	fmt.Println()
}

func main() {
	isChild := flag.Bool("child", false, "internal: run as a measured child")
	cfg := flag.String("cfg", "", "internal: config name")
	k := flag.Int("k", 1, "internal: concurrent hashes")
	rounds := flag.Int("rounds", 1, "internal: rounds")
	reps := flag.Int("reps", 15, "sequential hashes per timing measurement")
	flag.Parse()
	if *isChild {
		child(*cfg, *k, *rounds)
		return
	}
	parent(*reps)
}
