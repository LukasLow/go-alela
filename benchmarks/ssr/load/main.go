// Fixed-concurrency, closed-loop HTTP benchmark for the local SSR fixtures.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"
)

func main() {
	if len(os.Args) != 4 {
		panic("usage: load URL clients seconds")
	}
	target := os.Args[1]
	if os.Args[2] == "probe" {
		c := http.Client{Timeout: 3 * time.Second}
		resp, err := c.Get(target)
		if err != nil {
			panic(err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != 200 {
			panic("probe failed")
		}
		if err = json.NewEncoder(os.Stdout).Encode(map[string]any{"headers": resp.Header, "body": string(data)}); err != nil {
			panic(err)
		}
		return
	}
	clients, _ := strconv.Atoi(os.Args[2])
	seconds, _ := strconv.Atoi(os.Args[3])
	if clients < 1 || clients > 128 || seconds < 1 || seconds > 30 {
		panic("invalid load settings")
	}
	transport := &http.Transport{DisableCompression: true, MaxIdleConnsPerHost: clients, MaxIdleConns: clients}
	client := http.Client{Transport: transport, Timeout: 3 * time.Second}
	first, err := client.Get(target)
	if err != nil {
		panic(err)
	}
	blob, err := io.ReadAll(first.Body)
	first.Body.Close()
	if err != nil || first.StatusCode != 200 || len(blob) == 0 || (first.Request.URL.Path != "/static/theme.css" && (bytes.Count(blob, []byte("<article>")) != 100 || !bytes.Contains(blob, []byte("Product 99")))) {
		panic("fixture validation failed")
	}
	var ready, done sync.WaitGroup
	begin := make(chan struct{})
	ready.Add(clients)
	done.Add(clients)
	times := make([][]int64, clients)
	fail := make([]int, clients)
	var stop time.Time
	for i := range clients {
		go func() {
			defer done.Done()
			v := make([]int64, 0, 500000/clients)
			ready.Done()
			<-begin
			for time.Now().Before(stop) {
				start := time.Now()
				res, e := client.Get(target)
				if e != nil {
					fail[i]++
					continue
				}
				n, e := io.Copy(io.Discard, res.Body)
				res.Body.Close()
				if e != nil || n != int64(len(blob)) || res.StatusCode != 200 {
					fail[i]++
					continue
				}
				v = append(v, time.Since(start).Microseconds())
			}
			times[i] = v
		}()
	}
	ready.Wait()
	start := time.Now()
	stop = start.Add(time.Duration(seconds) * time.Second)
	close(begin)
	done.Wait()
	elapsed := time.Since(start).Seconds()
	var samples []int64
	errors := 0
	for i, v := range times {
		samples = append(samples, v...)
		errors += fail[i]
	}
	sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
	n := len(samples)
	if n == 0 {
		panic("no successful responses")
	}
	fmt.Printf("%d,%d,%.3f,%d,%d,%.1f,%d,%d,%d\n", clients, len(blob), elapsed, n, errors, float64(n)/elapsed, samples[n/2], samples[n*95/100], samples[n*99/100])
	if errors > 0 {
		os.Exit(1)
	}
}
