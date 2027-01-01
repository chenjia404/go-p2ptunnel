package update

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestVerifySignature(t *testing.T) {
	ok, err := VerifySignature("1.zip")
	if err != nil {
		t.Fatalf("校验签名失败: %v", err)
	}
	if !ok {
		t.Fatal("1.zip 的 GPG 签名应当通过")
	}
}

func TestVerifySignatureRejectsMissingFile(t *testing.T) {
	ok, err := VerifySignature(filepath.Join(t.TempDir(), "missing.bin"))
	if err == nil {
		t.Fatal("缺少签名文件时应返回错误")
	}
	if ok {
		t.Fatal("缺少文件时不应判定签名通过")
	}
}

func TestCompareVersion(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.2.40", "0.2.39", 1},
		{"0.2.39", "0.2.40", -1},
		{"0.2.39", "0.2.39", 0},
		{"0.2.10", "0.2.9", 1},
		{"1.0", "1.0.0", 0},
		{"1.0.1", "1.0", 1},
		{"v-invalid", "0.0.0", 0}, // 非数字段按 0 处理
	}
	for _, tc := range cases {
		got := compareVersion(tc.a, tc.b)
		if got != tc.want {
			t.Errorf("compareVersion(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestFileExists(t *testing.T) {
	dir := t.TempDir()
	exist := filepath.Join(dir, "exist.txt")
	if err := os.WriteFile(exist, []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !FileExists(exist) {
		t.Fatal("已存在的文件应当返回 true")
	}
	if FileExists(filepath.Join(dir, "missing.txt")) {
		t.Fatal("不存在的文件应当返回 false")
	}
}

func TestUnzip(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "pkg.zip")
	writeTestZip(t, zipPath, map[string]string{
		"go-p2ptunnel":    "binary",
		"docs/readme.txt": "hello",
	})

	dst := filepath.Join(dir, "out")
	if err := Unzip(zipPath, dst); err != nil {
		t.Fatalf("解压 zip 失败: %v", err)
	}
	assertFileContent(t, filepath.Join(dst, "go-p2ptunnel"), "binary")
	assertFileContent(t, filepath.Join(dst, "docs", "readme.txt"), "hello")
}

func TestUnTarGz(t *testing.T) {
	dir := t.TempDir()
	tarPath := filepath.Join(dir, "pkg.tar.gz")
	writeTestTarGz(t, tarPath, map[string]string{
		"go-p2ptunnel": "linux-binary",
	})

	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })

	if err := UnTarGz(tarPath, ""); err != nil {
		t.Fatalf("解压 tar.gz 失败: %v", err)
	}
	assertFileContent(t, filepath.Join(dir, "go-p2ptunnel"), "linux-binary")
}

func writeTestZip(t *testing.T, path string, files map[string]string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			_ = f.Close()
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			_ = f.Close()
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func writeTestTarGz(t *testing.T, path string, files map[string]string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	gw := gzip.NewWriter(f)
	tw := tar.NewWriter(gw)
	for name, content := range files {
		hdr := &tar.Header{
			Name: name,
			Mode: 0o755,
			Size: int64(len(content)),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			_ = f.Close()
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			_ = f.Close()
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := gw.Close(); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func assertFileContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取 %s 失败: %v", path, err)
	}
	if string(got) != want {
		t.Fatalf("%s 内容 = %q, want %q", path, got, want)
	}
}
