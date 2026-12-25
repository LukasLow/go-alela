// Command control compares the stock HTTP handler and a fixed loopback replay.
package main

import (
	"bytes"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"
)

const addr = "127.0.0.1:8093"

func read(name string) []byte {
	b, err := os.ReadFile("/bench/" + name)
	if err != nil {
		log.Fatal(err)
	}
	return b
}

func replay(c net.Conn, request, response []byte, split bool) {
	defer c.Close()
	b := make([]byte, len(request))
	for {
		if c.SetDeadline(time.Now().Add(5*time.Second)) != nil {
			return
		}
		if _, err := io.ReadFull(c, b); err != nil || !bytes.Equal(b, request) {
			return
		}
		body := response
		if split {
			if _, err := c.Write(body[:4096]); err != nil {
				return
			}
			body = body[4096:]
		}
		if _, err := c.Write(body); err != nil {
			return
		}
	}
}

func check() {
	c, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()
	if err := c.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		log.Fatal(err)
	}
	req := read("request.bin")
	want := read("response.bin")
	got := make([]byte, len(want))
	for range 2 {
		if _, err = c.Write(req); err != nil {
			log.Fatal(err)
		}
		if _, err = io.ReadFull(c, got); err != nil || !bytes.Equal(got, want) {
			log.Fatal("unexpected response ", err)
		}
	}
	req[0] = 'X'
	if _, err = c.Write(req); err != nil {
		log.Fatal(err)
	}
	if _, err = c.Read(got); err != io.EOF {
		log.Fatal("expected EOF on mismatch, got ", err)
	}
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "check" {
		check()
		return
	}
	if len(os.Args) == 2 && (os.Args[1] == "replay" || os.Args[1] == "split") {
		req, res := read("request.bin"), read("response.bin")
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			log.Fatal(err)
		}
		for {
			c, err := ln.Accept()
			if err != nil {
				log.Fatal(err)
			}
			go replay(c, req, res, os.Args[1] == "split")
		}
	}
	css := read("theme.css")
	size := strconv.Itoa(len(css))
	srv := &http.Server{Addr: addr, ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.RequestURI != "/static/theme.css" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Header().Set("Content-Length", size)
		w.Write(css)
	})}
	log.Fatal(srv.ListenAndServe())
}
