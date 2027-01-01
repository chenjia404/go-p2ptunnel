package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestLoadConfigByPathFromYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "node.yaml")
	content := []byte(`
net:
  listen: 127.0.0.1:18080
  id: 12D3KooWTest
  p2p_port: 4101
  max_peers: 32
  no_disc: true
  socks5: 127.0.0.1:1080
  http: 127.0.0.1:8080
key:
  user: server
`)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		viper.Reset()
		Cfg = nil
	})

	if err := LoadConfigByPath(path); err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}
	if Cfg == nil {
		t.Fatal("Cfg 未初始化")
	}
	if Cfg.User != "server" {
		t.Errorf("User = %q, want server", Cfg.User)
	}
	if Cfg.Listen != "127.0.0.1:18080" {
		t.Errorf("Listen = %q", Cfg.Listen)
	}
	if Cfg.Id != "12D3KooWTest" {
		t.Errorf("Id = %q", Cfg.Id)
	}
	if Cfg.P2pPort != 4101 {
		t.Errorf("P2pPort = %d", Cfg.P2pPort)
	}
	if Cfg.MaxPeers != 32 {
		t.Errorf("MaxPeers = %d", Cfg.MaxPeers)
	}
	if !Cfg.Nodisc {
		t.Error("Nodisc 应为 true")
	}
	if Cfg.Socks5 != "127.0.0.1:1080" {
		t.Errorf("Socks5 = %q", Cfg.Socks5)
	}
	if Cfg.HTTPProxy != "127.0.0.1:8080" {
		t.Errorf("HTTPProxy = %q", Cfg.HTTPProxy)
	}
}

func TestLoadConfigByPathFallsBackListenToSocks5(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "socks.yaml")
	content := []byte(`
net:
  socks5: 127.0.0.1:1080
key:
  user: user
`)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		viper.Reset()
		Cfg = nil
	})

	if err := LoadConfigByPath(path); err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}
	if Cfg.Listen != "127.0.0.1:1080" {
		t.Errorf("Listen 应回落到 socks5 地址, got %q", Cfg.Listen)
	}
}

func TestLoadConfigByPathFallsBackListenToHTTP(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "http.yaml")
	content := []byte(`
net:
  http: 127.0.0.1:8080
key:
  user: user
`)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		viper.Reset()
		Cfg = nil
	})

	if err := LoadConfigByPath(path); err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}
	if Cfg.Listen != "127.0.0.1:8080" {
		t.Errorf("Listen 应回落到 http 地址, got %q", Cfg.Listen)
	}
}

func TestLoadConfigByPathMissingFile(t *testing.T) {
	t.Cleanup(func() {
		viper.Reset()
		Cfg = nil
	})
	err := LoadConfigByPath(filepath.Join(t.TempDir(), "missing.yaml"))
	if err == nil {
		t.Fatal("配置文件不存在时应返回错误")
	}
}

func TestLoadConfigByPathUsesFlagsWhenNoFile(t *testing.T) {
	dir := t.TempDir()
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(oldwd)
		viper.Reset()
		Cfg = nil
	})

	if err := LoadConfigByPath(""); err != nil {
		t.Fatalf("无配置文件时应使用命令行默认值: %v", err)
	}
	if Cfg == nil {
		t.Fatal("Cfg 未初始化")
	}
	if Cfg.User != "user" {
		t.Errorf("默认 User = %q, want user", Cfg.User)
	}
	if Cfg.P2pPort != 4001 {
		t.Errorf("默认 P2pPort = %d, want 4001", Cfg.P2pPort)
	}
	if Cfg.MaxPeers != 500 {
		t.Errorf("默认 MaxPeers = %d, want 500", Cfg.MaxPeers)
	}
}
