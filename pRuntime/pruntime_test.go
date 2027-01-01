package pRuntime

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileExists(t *testing.T) {
	dir := t.TempDir()
	exist := filepath.Join(dir, "pid")
	if err := os.WriteFile(exist, []byte("1"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !FileExists(exist) {
		t.Fatal("已存在文件应返回 true")
	}
	if FileExists(filepath.Join(dir, "missing")) {
		t.Fatal("不存在文件应返回 false")
	}
}

func TestNewProcSkipsForkWhenChildEnvSet(t *testing.T) {
	t.Setenv("__NewProc", "true")
	proc, err := NewProc()
	if err != nil {
		t.Fatalf("NewProc 失败: %v", err)
	}
	if proc != nil {
		t.Fatal("子进程模式下 NewProc 应返回 nil")
	}
}

func TestProcNilSafeMethods(t *testing.T) {
	empty := &Proc{}
	if empty.Pid() != 0 {
		t.Fatal("无进程句柄时 Pid 应为 0")
	}
	if err := empty.Kill(); err == nil {
		t.Fatal("无进程句柄时 Kill 应返回错误")
	}
}
