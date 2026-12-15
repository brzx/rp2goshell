package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/soypat/lfs"
)

func cmdHelp() {
	println("Pure-Go LittleFS Shell Commands:")
	println("  pwd, cd <dir>, ls [dir], mkdir <dir>, write <file> <text>, cat <file>, rm <path>")
	println("  df, format -y")
}

func cmdCat(args []string) {
	if len(args) < 2 {
		println("usage: cat <file>")
		return
	}
	var f lfs.File
	if err := flashFS.OpenFile(&f, resolvePath(args[1]), lfs.ReadOnly); err != nil {
		println("open error:", err.Error())
		return
	}
	defer f.Close()

	io.Copy(shellOut, &f)
	println()
}

func cmdCd(args []string) {
	target := "/"
	if len(args) > 1 {
		target = resolvePath(args[1])
	}
	var info lfs.FileInfo
	if err := flashFS.Stat(target, &info); err != nil {
		println("cd error:", err.Error())
		return
	}
	if !info.IsDir() {
		println("cd error: not a directory")
		return
	}
	cwd = target
}

func cmdDf() {
	files, dirs, logicalBytes, usedBlocks, err := calcDiskUsage("/")
	if err != nil {
		println("df error:", err.Error())
		return
	}
	// 根目录本身占用 2 个元数据块
	usedBlocks += 2
	if usedBlocks > int64(totalBlocks) {
		usedBlocks = int64(totalBlocks)
	}

	totalBytes := int64(totalBlocks) * blockSize
	usedBytes := usedBlocks * blockSize
	freeBytes := totalBytes - usedBytes
	pct := (usedBytes * 100) / totalBytes

	fmt.Printf("Filesystem     Total      Used     Avail   Use%%\r\n")
	fmt.Printf("rp2040-lfs  %6d KB %6d KB %6d KB   %3d%%\r\n",
		totalBytes/1024, usedBytes/1024, freeBytes/1024, pct)
	fmt.Printf("Entries: %d files, %d dirs (logical data: %d B)\r\n",
		files, dirs, logicalBytes)

}

func cmdFormat(args []string) {
	if len(args) < 2 || (args[1] != "-y" && args[1] != "--yes") {
		println("WARNING: This will erase all files on Flash!")
		println("usage: format -y")
		return
	}
	if formatFSFunc == nil {
		println("format error: formatter not configured")
		return
	}
	println("Formatting filesystem...")
	if err := formatFSFunc(); err != nil {
		println("format error:", err.Error())
		return
	}
	cwd = "/"
	println("Filesystem formatted and mounted successfully.")
}

func cmdLs(args []string) {
	target := cwd
	if len(args) > 1 {
		target = resolvePath(args[1])
	}
	var dp lfs.Dir
	err := flashFS.OpenDir(&dp, target)
	if err != nil {
		println("ls error:", err.Error())
		return
	}
	defer dp.Close()

	var info lfs.FileInfo
	for {
		err := dp.ReadNext(&info) // Includes "." and ".." entries.[span_16](start_span)[span_16](end_span)
		if err == io.EOF {
			break
		} else if err != nil {
			panic(err)
		}
		if info.Name() == "." || info.Name() == ".." {
			continue
		}
		if info.IsDir() {
			fmt.Printf("[DIR]  %s\r\n", info.Name())
		} else {
			fmt.Printf("[FILE] %s (%d B)\r\n", info.Name(), info.Size())
		}
	}
}

func cmdMkdir(args []string) {
	if len(args) < 2 {
		println("usage: mkdir <dir>")
		return
	}
	if err := flashFS.Mkdir(resolvePath(args[1])); err != nil {
		println("mkdir error:", err.Error())
	}
}

func cmdPwd() {
	println(cwd)
}

func cmdRm(args []string) {
	if len(args) < 2 {
		println("usage: rm <path>")
		return
	}
	target := resolvePath(args[1])
	if target == "/" {
		println("rm error: cannot remove root")
		return
	}
	if err := flashFS.Remove(target); err != nil {
		println("rm error:", err.Error())
	}
}

func cmdWrite(args []string) {
	if len(args) < 3 {
		println("usage: write <file> <content>")
		return
	}
	target := resolvePath(args[1])
	content := strings.Join(args[2:], " ") + "\n"

	var f lfs.File
	if err := flashFS.OpenFile(&f, target, lfs.ReadWrite|lfs.Create|lfs.Truncate); err != nil {
		println("open error:", err.Error())
		return
	}
	// 注意：soypat/lfs 在 Close() 时才会将缓存元数据提交到 Flash[span_17](start_span)[span_17](end_span)
	if _, err := f.Write([]byte(content)); err != nil {
		f.Close()
		println("write error:", err.Error())
		return
	}
	if err := f.Close(); err != nil {
		println("close/sync error:", err.Error())
	}
}
