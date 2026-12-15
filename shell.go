package main

import (
	"io"
	"os"
	"strings"

	"github.com/soypat/lfs"
)

var (
	flashFS      = &lfs.FS{}
	cwd          = "/"
	history      []string
	shellOut     io.Writer    = os.Stdout // 默认输出到标准输出，板级启动时重定向至 machine.Serial
	formatFSFunc func() error             // 由平台启动代码（board_pico2.go 或 shell_test.go）注入
)

const (
	maxHistory  = 10
	blockSize   = 4096
	lfsPageSize = 256 // 读写与寻址的基本页大小（字节）
	totalBlocks = (1 * 1024 * 1024) / blockSize
)

func execCommand(line string) {
	args := strings.Fields(line)
	if len(args) == 0 {
		return
	}

	switch args[0] {
	case "help":
		cmdHelp()
	case "cat":
		cmdCat(args)
	case "cd":
		cmdCd(args)
	case "df":
		cmdDf()
	case "format":
		cmdFormat(args)
	case "ls":
		cmdLs(args)
	case "mkdir":
		cmdMkdir(args)
	case "pwd":
		cmdPwd()
	case "rm":
		cmdRm(args)
	case "write":
		cmdWrite(args)
	default:
		println("unknown command:", args[0])
	}
}
