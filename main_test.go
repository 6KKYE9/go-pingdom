package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCheckOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	res, err := check(srv.URL, 2*time.Second)
	if err != nil {
		t.Fatalf("check 返回错误: %v", err)
	}
	if !strings.HasPrefix(res, "200 ") {
		t.Fatalf("结果应以 200 开头，得到 %q", res)
	}
}

func TestCheckReportsStatusCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer srv.Close()

	res, err := check(srv.URL, 2*time.Second)
	if err != nil {
		t.Fatalf("404 也算请求成功，不该报错: %v", err)
	}
	if !strings.HasPrefix(res, "404 ") {
		t.Fatalf("结果应以 404 开头，得到 %q", res)
	}
}

func TestCheckTimeout(t *testing.T) {
	block := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-block // 卡住不返回，等超时
	}))
	defer func() {
		close(block)
		srv.Close()
	}()

	if _, err := check(srv.URL, 50*time.Millisecond); err == nil {
		t.Fatal("服务端卡住超过超时时间，应该返回错误")
	}
}

func TestCheckBadURL(t *testing.T) {
	if _, err := check("http://127.0.0.1:1", 300*time.Millisecond); err == nil {
		t.Fatal("连不上的地址应该返回错误")
	}
}
