// Fixed-concurrency HTTP/1.1 driver. Each virtual browser owns a connection pool.
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"
)

func cpu() int64 {
	b, err := os.ReadFile("/sys/fs/cgroup/cpu.stat")
	if err != nil {
		panic(err)
	}
	var usec int64
	if _, err := fmt.Sscanf(string(b), "usage_usec %d", &usec); err != nil {
		panic(err)
	}
	return usec
}

func main() {
	if len(os.Args) != 5 {
		panic("expected port count, case, clients, seconds")
	}
	ports, _ := strconv.Atoi(os.Args[1])
	count, _ := strconv.Atoi(os.Args[3])
	seconds, _ := strconv.Atoi(os.Args[4])
	if (ports != 1 && ports != 4) || count < 1 || count > 1024 || seconds < 1 || seconds > 60 {
		panic("invalid settings")
	}
	paths := []string{"/", "/static/theme.css", "/dyn", "/dyn"}
	plan := map[string][]int{"cached": {0}, "static": {1}, "ssr": {2}, "mixed": {0, 1, 2, 3}, "paced": {0, 1, 2, 3}}[os.Args[2]]
	if len(plan) == 0 {
		panic("unknown case")
	}
	paced := os.Args[2] == "paced"
	urls := make([][]string, ports)
	sizes := make([][]int64, ports)
	for port := range ports {
		for _, path := range paths {
			u := fmt.Sprintf("http://127.0.0.1:%d%s", 8093+port, path)
			c := http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{DisableCompression: true, DisableKeepAlives: true}}
			r, err := c.Get(u)
			if err != nil {
				panic(err)
			}
			n, err := io.Copy(io.Discard, r.Body)
			r.Body.Close()
			if err != nil || n == 0 || r.StatusCode != 200 {
				panic("bad probe")
			}
			urls[port] = append(urls[port], u)
			sizes[port] = append(sizes[port], n)
		}
	}
	var ready, done sync.WaitGroup
	ready.Add(count)
	done.Add(count)
	startCh := make(chan struct{})
	times := make([][]int64, count)
	failed := make([]int, count)
	var start, stop time.Time
	for i := range count {
		go func() {
			defer done.Done()
			port := i % ports
			tr := &http.Transport{DisableCompression: true}
			client := http.Client{Transport: tr, Timeout: 3 * time.Second}
			vals := make([]int64, 0, 8192)
			ready.Done()
			<-startCh
			if paced {
				time.Sleep(time.Until(start.Add(time.Second * time.Duration(i) / time.Duration(count))))
			}
			step := i / ports % len(plan)
			if paced {
				step = 0
			}
			for time.Now().Before(stop) {
				idx := plan[step]
				before := time.Now()
				resp, err := client.Get(urls[port][idx])
				if err == nil {
					n, e := io.Copy(io.Discard, resp.Body)
					resp.Body.Close()
					if e != nil || resp.StatusCode != 200 || n != sizes[port][idx] {
						failed[i]++
					} else {
						vals = append(vals, time.Since(before).Microseconds())
					}
				} else {
					failed[i]++
				}
				step = (step + 1) % len(plan)
				if paced && idx != 0 {
					pause := time.Duration(700+(i*37+idx*149)%601) * time.Millisecond
					if time.Now().Add(pause).After(stop) {
						break
					}
					time.Sleep(pause)
				}
			}
			times[i] = vals
			tr.CloseIdleConnections()
		}()
	}
	ready.Wait()
	initial := cpu()
	start = time.Now()
	stop = start.Add(time.Duration(seconds) * time.Second)
	close(startCh)
	done.Wait()
	elapsed := max(time.Since(start).Seconds(), float64(seconds))
	cores := float64(cpu()-initial) / 1e6 / elapsed
	var samples []int64
	failures := 0
	for i, t := range times {
		samples = append(samples, t...)
		failures += failed[i]
	}
	sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
	n := len(samples)
	if n == 0 {
		panic("all failed")
	}
	fmt.Printf("%.3f,%d,%d,%.1f,%d,%d,%d,%.2f\n", elapsed, n, failures, float64(n)/elapsed, samples[n/2], samples[n*95/100], samples[n*99/100], cores)
}
