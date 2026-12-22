// Offline Nginx test. Runs only in a disposable container with --network none.
package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"time"
)

const host = "staging.pwintthitdistribution.shop"

func must(ok bool, label string) {
	if !ok {
		panic(label)
	}
}
func read(file string) []byte {
	b, err := os.ReadFile("/tmp/" + file)
	must(err == nil, "fixture file")
	return b
}
func main() {
	password := string(read("secret"))
	must(len(password) > 32, "temporary secret")
	var hits atomic.Int32
	var leaked atomic.Bool
	ln, err := net.Listen("tcp", "127.0.0.1:19090")
	must(err == nil, "mock listen")
	go http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Header.Get("Authorization") != "" || r.Header.Get("Proxy-Authorization") != "" || r.Header.Get("X-Remote-User") != "" || r.Header.Get("X-Forwarded-Proto") != "https" || r.Host != host {
			leaked.Store(true)
		}
		w.Header().Set("Cache-Control", "public, max-age=600")
		w.Header().Set("X-Mock-Origin", "yes")
		if strings.HasPrefix(r.URL.Path, "/api/") && r.Header.Get("Cookie") != "session=synthetic" {
			w.WriteHeader(401)
			return
		}
		w.WriteHeader(200)
	}))
	command := exec.Command("nginx", "-p", "/tmp/", "-c", "/tmp/gate.conf", "-g", "daemon off;")
	command.Stderr = os.Stderr
	must(command.Start() == nil, "start nginx")
	defer func() { command.Process.Kill(); command.Wait() }()
	pool := x509.NewCertPool()
	must(pool.AppendCertsFromPEM(read("lab.crt")), "TLS certificate")
	client := http.Client{Timeout: 4 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: host, MinVersion: tls.VersionTLS12}}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for i := 0; i < 100; i++ {
		c, e := net.DialTimeout("tcp", "127.0.0.1:18443", time.Second)
		if e == nil {
			c.Close()
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	test := func(method, path, credential string, cookie bool, hostname string, expected int, forward bool) {
		req, e := http.NewRequest(method, "https://127.0.0.1:18443"+path, nil)
		must(e == nil, "request")
		req.Host = hostname
		if credential != "" {
			req.SetBasicAuth("tester", credential)
		}
		if cookie {
			req.Header.Set("Cookie", "session=synthetic")
		}
		req.Header.Set("Proxy-Authorization", "unused")
		req.Header.Set("X-Remote-User", "untrusted")
		before := hits.Load()
		res, e := client.Do(req)
		must(e == nil, "TLS or request failed")
		res.Body.Close()
		if res.StatusCode != expected {
			panic(fmt.Sprintf("%s %s expected %d received %d", method, path, expected, res.StatusCode))
		}
		must(res.Header.Get("Cache-Control") == "private, no-store", "cache policy")
		want := int32(0)
		if forward {
			want = 1
		}
		must(hits.Load()-before == want && (res.Header.Get("X-Mock-Origin") == "yes") == forward, "upstream count")
		if !forward && expected == 401 {
			must(strings.HasPrefix(res.Header.Get("WWW-Authenticate"), "Basic "), "challenge")
		}
		must(!leaked.Load(), "upstream header policy")
	}
	paths := []string{"/", "/login", "/index.html", "/assets/main.js", "/assets/site.css", "/favicon.ico", "/sales/demo", "/reports?view=profit", "/api", "/api/", "/api/v1/health", "/api/v1/health/live", "/api/v1/auth/me", "/api/v1/auth/request-otp", "/api/v1/auth/verify-otp", "/api/v1/pos/checkout", "/api/v1/users", "/missing"}
	for _, path := range paths {
		test("GET", path, "", false, host, 401, false)
		test("GET", path, "wrong", true, host, 401, false)
	}
	for _, method := range []string{"HEAD", "OPTIONS", "POST", "PUT", "PATCH", "DELETE"} {
		test(method, "/api/v1/pos/checkout", "", true, host, 401, false)
	}
	test("GET", "/", password, false, "other.invalid", 421, false)
	fmt.Printf("PASS %d denied checks, mock requests %d\n", len(paths)*2+7, hits.Load())
	test("GET", "/assets/main.js", password, false, host, 200, true)
	test("GET", "/api/v1/auth/me", password, false, host, 401, true)
	test("POST", "/api/v1/pos/checkout", password, true, host, 200, true)
	fmt.Println("PASS verified TLS, header stripping, no-store, cookie forwarding and independent mock session check")
	must(os.Rename("/tmp/users", "/tmp/revoked") == nil, "remove test file from service")
	test("GET", "/", password, true, host, 403, false)
	fmt.Println("PASS missing password file denies access")
}
