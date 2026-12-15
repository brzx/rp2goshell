package main

import (
	"io"
	"path"
	"strings"

	"github.com/soypat/lfs"
)

func addHistory(cmd string) {
	cmd = strings.TrimSpace(cmd)
	if cmd == "" || (len(history) > 0 && history[len(history)-1] == cmd) {
		return
	}
	if len(history) >= maxHistory {
		copy(history, history[1:])
		history[len(history)-1] = cmd
	} else {
		history = append(history, cmd)
	}
}

// calcDiskUsage 递归遍历目录树，统计文件逻辑总大小与估算物理占用块数
func calcDiskUsage(dirPath string) (fileCount int, dirCount int, logicalBytes int64, usedBlocks int64, err error) {
	var dp lfs.Dir
	if err = flashFS.OpenDir(&dp, dirPath); err != nil {
		return 0, 0, 0, 0, err
	}

	var info lfs.FileInfo
	for {
		readErr := dp.ReadNext(&info)
		if readErr == io.EOF {
			break
		} else if readErr != nil {
			dp.Close()
			return 0, 0, 0, 0, readErr
		}
		name := info.Name()
		if name == "." || name == ".." {
			continue
		}
		fullPath := path.Join(dirPath, name)
		if info.IsDir() {
			dirCount++
			// LittleFS 每个目录至少占用一对元数据块（2 个擦除块）
			usedBlocks += 2
			fc, dc, lb, ub, subErr := calcDiskUsage(fullPath)
			if subErr != nil {
				dp.Close()
				return 0, 0, 0, 0, subErr
			}
			fileCount += fc
			dirCount += dc
			logicalBytes += lb
			usedBlocks += ub
		} else {
			fileCount++
			sz := info.Size()
			logicalBytes += sz
			// 大于内联阈值（约 1/4 块）的文件按 4KB 块向上取整估算物理块占用
			if sz > blockSize/4 {
				usedBlocks += (sz + blockSize - 1) / blockSize
			}
		}
	}
	dp.Close()
	return fileCount, dirCount, logicalBytes, usedBlocks, nil
}

func resolvePath(p string) string {
	if p == "" {
		return cwd
	}
	var full string
	if strings.HasPrefix(p, "/") {
		full = p
	} else {
		full = path.Join(cwd, p)
	}
	cleaned := path.Clean(full)
	if !strings.HasPrefix(cleaned, "/") {
		return "/" + cleaned
	}
	return cleaned
}
