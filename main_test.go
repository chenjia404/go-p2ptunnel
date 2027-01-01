package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chenjia404/go-p2ptunnel/p2p"
	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
)

func TestRemoveHopHeaders(t *testing.T) {
	h := make(http.Header)
	h.Set("Connection", "keep-alive")
	h.Set("Proxy-Connection", "keep-alive")
	h.Set("Keep-Alive", "timeout=5")
	h.Set("Transfer-Encoding", "chunked")
	h.Set("Upgrade", "websocket")
	h.Set("X-Custom", "keep")

	removeHopHeaders(h)

	for _, key := range []string{"Connection", "Proxy-Connection", "Keep-Alive", "Transfer-Encoding", "Upgrade"} {
		if h.Get(key) != "" {
			t.Errorf("逐跳头 %s 应被删除", key)
		}
	}
	if h.Get("X-Custom") != "keep" {
		t.Error("普通请求头不应被删除")
	}
}

func TestCopyHeader(t *testing.T) {
	src := make(http.Header)
	src.Add("X-Multi", "a")
	src.Add("X-Multi", "b")
	dst := make(http.Header)
	copyHeader(dst, src)
	got := dst.Values("X-Multi")
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("copyHeader 结果 = %v", got)
	}
}

func TestHandleHTTPProxyForwardsGET(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/hello" {
			t.Errorf("后端路径 = %s", r.URL.Path)
		}
		if r.Header.Get("X-Test") != "1" {
			t.Errorf("自定义头未转发")
		}
		w.Header().Set("X-Backend", "ok")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("world"))
	}))
	defer backend.Close()

	proxy := httptest.NewServer(http.HandlerFunc(handleHTTPProxy))
	defer proxy.Close()

	req, err := http.NewRequest(http.MethodGet, backend.URL+"/hello", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Test", "1")
	req.Header.Set("Connection", "close")

	proxyURL, err := url.Parse(proxy.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{
		Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)},
		Timeout:   5 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("代理请求失败: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("状态码 = %d, want 201", resp.StatusCode)
	}
	if string(body) != "world" {
		t.Errorf("响应体 = %q", body)
	}
	if resp.Header.Get("X-Backend") != "ok" {
		t.Error("后端响应头未回传")
	}
}

func TestHandleHTTPConnectTunnelsTCP(t *testing.T) {
	echoLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer echoLn.Close()
	go serveEcho(echoLn)

	proxy := httptest.NewServer(http.HandlerFunc(handleHTTPProxy))
	defer proxy.Close()

	proxyAddr := strings.TrimPrefix(proxy.URL, "http://")
	conn, err := net.DialTimeout("tcp", proxyAddr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))

	target := echoLn.Addr().String()
	_, err = fmt.Fprintf(conn, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", target, target)
	if err != nil {
		t.Fatal(err)
	}

	br := bufio.NewReader(conn)
	status, err := br.ReadString('\n')
	if err != nil {
		t.Fatalf("读取 CONNECT 响应失败: %v", err)
	}
	if !strings.Contains(status, "200") {
		t.Fatalf("CONNECT 状态行 = %q", status)
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if line == "\r\n" {
			break
		}
	}

	payload := "ping-through-connect"
	if _, err := conn.Write([]byte(payload)); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, len(payload))
	if _, err := io.ReadFull(br, buf); err != nil {
		t.Fatalf("读取隧道回显失败: %v", err)
	}
	if string(buf) != payload {
		t.Fatalf("回显 = %q, want %q", buf, payload)
	}
}

func TestLoadUserPrivKeyPersistsIdentity(t *testing.T) {
	dir := t.TempDir()
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	oldUser := user
	user = "testhost"
	t.Cleanup(func() {
		user = oldUser
		_ = os.Chdir(oldwd)
	})

	first, err := loadUserPrivKey()
	if err != nil {
		t.Fatalf("首次生成密钥失败: %v", err)
	}
	if _, err := os.Stat("testhost.key"); err != nil {
		t.Fatalf("密钥文件未写入: %v", err)
	}

	second, err := loadUserPrivKey()
	if err != nil {
		t.Fatalf("再次加载密钥失败: %v", err)
	}
	if !first.Equals(second) {
		t.Fatal("同一密钥文件应还原出相同私钥")
	}
}

func TestLibp2pTunnelRoundTrip(t *testing.T) {
	echoLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer echoLn.Close()
	go serveEcho(echoLn)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	serverKey := mustGenerateKey(t)
	clientKey := mustGenerateKey(t)

	serverHost, err := p2p.CreateLibp2pHost(ctx, serverKey, 0, 16, true, Protocol)
	if err != nil {
		t.Fatalf("创建服务端 host 失败: %v", err)
	}
	defer serverHost.Close()

	clientHost, err := p2p.CreateLibp2pHost(ctx, clientKey, 0, 16, true, Protocol)
	if err != nil {
		t.Fatalf("创建客户端 host 失败: %v", err)
	}
	defer clientHost.Close()

	serverHost.SetStreamHandler(Protocol, func(s network.Stream) {
		dconn, err := net.Dial("tcp", echoLn.Addr().String())
		if err != nil {
			_ = s.Close()
			return
		}
		go pipe(dconn, s)
	})

	if err := clientHost.Connect(ctx, *hostInfo(serverHost)); err != nil {
		t.Fatalf("客户端连接服务端失败: %v", err)
	}

	stream, err := clientHost.NewStream(ctx, serverHost.ID(), Protocol)
	if err != nil {
		t.Fatalf("打开隧道流失败: %v", err)
	}
	defer stream.Close()

	payload := []byte("hello-p2p-tunnel")
	if _, err := stream.Write(payload); err != nil {
		t.Fatalf("写入流失败: %v", err)
	}
	buf := make([]byte, len(payload))
	if _, err := io.ReadFull(stream, buf); err != nil {
		t.Fatalf("读取回显失败: %v", err)
	}
	if string(buf) != string(payload) {
		t.Fatalf("隧道回显 = %q, want %q", buf, payload)
	}
}

func serveEcho(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			_, _ = io.Copy(c, c)
		}(conn)
	}
}

func mustGenerateKey(t *testing.T) crypto.PrivKey {
	t.Helper()
	priv, _, err := crypto.GenerateKeyPair(crypto.Ed25519, -1)
	if err != nil {
		t.Fatal(err)
	}
	return priv
}

func hostInfo(h host.Host) *peer.AddrInfo {
	return &peer.AddrInfo{ID: h.ID(), Addrs: h.Addrs()}
}
