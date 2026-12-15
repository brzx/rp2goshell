package main

import (
	"io"
	"testing"

	"github.com/soypat/lfs"
)

// memBlockDevice 用纯内存模拟 RP2040 的 4KB 扇区 NOR Flash
type memBlockDevice struct {
	data       []byte
	pageSize   int64
	totalPages int64
}

func newMemBlockDevice(eraseBlocks int64) *memBlockDevice {
	totalBytes := eraseBlocks * blockSize
	mem := make([]byte, totalBytes)
	for i := range mem {
		mem[i] = 0xFF
	}
	return &memBlockDevice{
		data:       mem,
		pageSize:   lfsPageSize,
		totalPages: totalBytes / lfsPageSize,
	}
}

func (m *memBlockDevice) ReadBlocks(dst []byte, startPage int64) (int, error) {
	addr := startPage * m.pageSize
	if addr < 0 || addr+int64(len(dst)) > int64(len(m.data)) {
		return 0, io.ErrShortBuffer
	}
	return copy(dst, m.data[addr:addr+int64(len(dst))]), nil
}

func (m *memBlockDevice) WriteBlocks(data []byte, startPage int64) (int, error) {
	addr := startPage * m.pageSize
	if addr < 0 || addr+int64(len(data)) > int64(len(m.data)) {
		return 0, io.ErrShortWrite
	}
	for i, b := range data {
		// 模拟真实 NOR Flash 特性：只能将 1 写为 0，必须先擦除才能恢复为 1[span_4](start_span)[span_4](end_span)
		m.data[addr+int64(i)] &= b
	}
	return len(data), nil
}

func (m *memBlockDevice) EraseBlocks(startPage, numPages int64) error {
	// 注意：根据 soypat/lfs 契约，EraseBlocks 的参数同样是以 pageSize 为单位的页索引和页数
	if startPage < 0 || numPages < 0 || startPage+numPages > m.totalPages {
		return io.ErrShortWrite
	}
	start := startPage * m.pageSize
	end := (startPage + numPages) * m.pageSize
	for i := start; i < end; i++ {
		m.data[i] = 0xFF
	}
	return nil

}

func setupTestFS(t *testing.T) *memBlockDevice {
	t.Helper()
	const testBlocks = 64 // 模拟 64 * 4KB = 256KB Flash
	dev := newMemBlockDevice(testBlocks)

	// 重置全局变量，确保用例隔离
	flashFS = &lfs.FS{}
	cwd = "/"
	history = nil

	formatFSFunc = func() error {
		_ = flashFS.Unmount()
		flashFS = &lfs.FS{}
		var fmtr lfs.Formatter
		if err := fmtr.Format(dev, lfsPageSize, blockSize, testBlocks, lfs.FormatParams{}); err != nil {
			return err
		}
		return flashFS.Mount(dev, lfsPageSize, blockSize, lfs.ModeRW)
	}

	if err := formatFSFunc(); err != nil {
		t.Fatalf("初始化格式化与挂载失败: %v", err)
	}
	return dev
}

func TestShellCommandsAndPersistence(t *testing.T) {
	dev := setupTestFS(t)

	// 1. 测试 mkdir 与相对路径 cd
	execCommand("mkdir /logs")
	execCommand("cd logs")
	if cwd != "/logs" {
		t.Fatalf("期望 cwd 为 /logs，实际为 %s", cwd)
	}

	// 2. 测试多层目录与 write 写入文件
	execCommand("mkdir sub")
	execCommand("write sub/boot.txt system ok 2026")

	// 3. 验证文件元数据与内容
	var info lfs.FileInfo
	if err := flashFS.Stat("/logs/sub/boot.txt", &info); err != nil {
		t.Fatalf("Stat 失败: %v", err)
	}
	if info.IsDir() {
		t.Fatal("期望为普通文件，实际为目录")
	}

	var f lfs.File
	if err := flashFS.OpenFile(&f, "/logs/sub/boot.txt", lfs.ReadOnly); err != nil {
		t.Fatalf("OpenFile 失败: %v", err)
	}
	content, err := io.ReadAll(&f)
	f.Close()
	if err != nil {
		t.Fatalf("读取文件内容失败: %v", err)
	}
	if string(content) != "system ok 2026\n" {
		t.Fatalf("文件内容不匹配，期望 %q，实际 %q", "system ok 2026\n", string(content))
	}

	// 4. 测试返回上级目录及 ls 遍历
	execCommand("cd ..")
	if cwd != "/" {
		t.Fatalf("期望返回根目录 /，实际为 %s", cwd)
	}
	execCommand("ls /logs/sub")

	// 5. 模拟掉电重启：重新挂载同一个内存块设备，验证数据持久化
	if err := flashFS.Unmount(); err != nil {
		t.Fatalf("Unmount 失败: %v", err)
	}
	rebootedFS := &lfs.FS{}
	if err := rebootedFS.Mount(dev, 256, blockSize, lfs.ModeRW); err != nil {
		t.Fatalf("重启后重新 Mount 失败: %v", err)
	}
	flashFS = rebootedFS

	if err := flashFS.Stat("/logs/sub/boot.txt", &info); err != nil {
		t.Fatalf("重启后文件丢失: %v", err)
	}
	if info.Size() != int64(len("system ok 2026\n")) {
		t.Fatalf("重启后文件大小异常: 期望 %d，实际 %d", len("system ok 2026\n"), info.Size())
	}

	// 6. 测试删除文件及根目录保护
	execCommand("rm /logs/sub/boot.txt")
	if err := flashFS.Stat("/logs/sub/boot.txt", &info); err == nil {
		t.Fatal("期望文件已被删除，但 Stat 仍成功")
	}
	execCommand("rm /") // 应该被拦截且不 panic

	// 7. 测试 df 与 format 命令
	execCommand("df")
	execCommand("mkdir /keep")
	execCommand("cd /keep")

	execCommand("format") // 未带 -y 应被拦截，/keep 仍存在
	if err := flashFS.Stat("/keep", &info); err != nil {
		t.Fatal("未带 -y 参数不应执行格式化")
	}

	execCommand("format -y") // 带 -y 应清空所有数据并重置 cwd 为 "/"
	if cwd != "/" {
		t.Fatalf("format 后期望 cwd 为 /，实际为 %s", cwd)
	}
	if err := flashFS.Stat("/keep", &info); err == nil {
		t.Fatal("format 后 /keep 目录不应继续存在")
	}

}

func TestResolvePathAndHistory(t *testing.T) {
	cwd = "/a/b"
	cases := map[string]string{
		"":           "/a/b",
		".":          "/a/b",
		"..":         "/a",
		"../..":      "/",
		"../../..":   "/",
		"c/d":        "/a/b/c/d",
		"/root//dir": "/root/dir",
	}
	for input, expected := range cases {
		if got := resolvePath(input); got != expected {
			t.Errorf("resolvePath(%q) = %q; 期望 %q", input, got, expected)
		}
	}

	// 测试历史记录去重与上限限制
	history = nil
	for i := 0; i < 15; i++ {
		addHistory("ls") // 连续重复应只保留 1 条
	}
	if len(history) != 1 {
		t.Fatalf("连续重复命令去重失败，当前长度: %d", len(history))
	}

	for i := 0; i < 15; i++ {
		addHistory("cmd-" + string(rune('a'+i)))
	}
	if len(history) != maxHistory {
		t.Fatalf("历史记录超出上限 %d，当前长度: %d", maxHistory, len(history))
	}
}
