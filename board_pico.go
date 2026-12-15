//go:build pico || pico_w || pico2

package main

import (
	"fmt"
	"machine"
	"time"

	"github.com/soypat/lfs"
)

func formatAndMountPico2(flashBD *InternalFlashBD) error {
	_ = flashFS.Unmount()
	flashFS = &lfs.FS{}

	var fmtr lfs.Formatter
	if err := fmtr.Format(flashBD, lfsPageSize, blockSize, totalBlocks, lfs.FormatParams{}); err != nil {
		return err
	}
	return flashFS.Mount(flashBD, lfsPageSize, blockSize, lfs.ModeRW)
}

func initFS() error {
	flashBD := NewInternalFlashBD(machine.Flash, flashOffset)

	// 注册给 shell.go 的 format 命令使用
	formatFSFunc = func() error {
		return formatAndMountPico2(flashBD)
	}

	if err := flashFS.Mount(flashBD, lfsPageSize, blockSize, lfs.ModeRW); err != nil {
		println("Mount failed, formatting flash...")
		if err := formatAndMountPico2(flashBD); err != nil {
			panic("片内 Flash 格式化失败: " + err.Error())
		}
	}
	return nil
}

func replaceLine(prompt string, newText string) []byte {
	fmt.Printf("\r\x1b[K%s%s", prompt, newText)
	return []byte(newText)
}

func readLine(prompt string) string {
	var buf []byte
	histIdx := len(history)
	var draft string
	escState := 0

	for {
		c, err := machine.Serial.ReadByte()
		if err != nil {
			time.Sleep(5 * time.Millisecond)
			continue
		}

		if escState == 1 {
			if c == '[' {
				escState = 2
			} else {
				escState = 0
			}
			continue
		}
		if escState == 2 {
			escState = 0
			switch c {
			case 'A': // 上方向键
				if len(history) > 0 && histIdx > 0 {
					if histIdx == len(history) {
						draft = string(buf)
					}
					histIdx--
					buf = replaceLine(prompt, history[histIdx])
				}
			case 'B': // 下方向键
				if histIdx < len(history) {
					histIdx++
					if histIdx == len(history) {
						buf = replaceLine(prompt, draft)
					} else {
						buf = replaceLine(prompt, history[histIdx])
					}
				}
			case 'C', 'D':
				// 左右方向键暂不移动光标，直接吞掉避免屏幕上出现 ^[[C 或 [D 乱码
			}
			continue
		}

		switch c {
		case 0x1b: // ESC
			escState = 1
		case '\r', '\n': // LF, CR
			machine.Serial.Write([]byte("\r\n"))
			line := string(buf)
			addHistory(line)
			return line
		case 0x08, 0x7f: // backspace, delete
			if len(buf) > 0 {
				buf = buf[:len(buf)-1]
				machine.Serial.Write([]byte("\b \b"))
			}
		default:
			if c >= 32 && c < 127 {
				buf = append(buf, c)
				machine.Serial.WriteByte(c)
			}
		}
	}
}

func main() {
	// 将输出重定向到 Pico 2 硬件串口
	shellOut = machine.Serial

	time.Sleep(8 * time.Second)
	println("Booting RP2040 Pure-Go Shell...")

	if err := initFS(); err != nil {
		println("FS init failed:", err.Error())
		for {
			time.Sleep(time.Second)
		}
	}
	println("soypat/lfs mounted. Type 'help' for commands.")

	for {
		prompt := fmt.Sprintf("rp2040:%s> ", cwd)
		machine.Serial.Write([]byte(prompt))
		line := readLine(prompt)
		execCommand(line)
	}
}
