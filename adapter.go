//go:build pico || pico_w || pico2

package main

import (
	"fmt"
	"machine"
)

// InternalFlashBD 将 Pico 片内 Flash 的尾部区域封装为 lfs.BlockDevice
type InternalFlashBD struct {
	flash       machine.BlockDevice
	offsetBytes int64 // 起始偏移地址（避开程序固件区）
	eraseSize   int64 // 硬件最小擦除单元（RP2040/RP2350 为 4096 字节）
}

func NewInternalFlashBD(dev machine.BlockDevice, offsetBytes int64) *InternalFlashBD {
	return &InternalFlashBD{
		flash:       dev,
		offsetBytes: offsetBytes,
		eraseSize:   machine.Flash.EraseBlockSize(),
	}
}

func (bd *InternalFlashBD) ReadBlocks(dst []byte, startPage int64) (int, error) {
	addr := bd.offsetBytes + startPage*lfsPageSize
	n, err := bd.flash.ReadAt(dst, addr)
	if err != nil {
		fmt.Printf("[BD ERR] Read addr=0x%x len=%d err=%v\r\n", addr, len(dst), err)
	}
	return n, err
}

func (bd *InternalFlashBD) WriteBlocks(data []byte, startPage int64) (int, error) {
	addr := bd.offsetBytes + startPage*lfsPageSize
	n, err := bd.flash.WriteAt(data, addr)
	if err != nil {
		fmt.Printf("[BD ERR] Write addr=0x%x len=%d err=%v\r\n", addr, len(data), err)
	}
	return n, err
}

func (bd *InternalFlashBD) EraseBlocks(startPage, numPages int64) error {
	// 将 pageSize (256B) 换算为物理 eraseSize (4096B) 块索引与块数
	pagesPerEraseBlock := bd.eraseSize / lfsPageSize
	startEraseBlock := (bd.offsetBytes / bd.eraseSize) + (startPage / pagesPerEraseBlock)
	numEraseBlocks := numPages / pagesPerEraseBlock
	err := bd.flash.EraseBlocks(startEraseBlock, numEraseBlocks)
	if err != nil {
		fmt.Printf("[BD ERR] Erase startBlk=%d num=%d err=%v\r\n", startEraseBlock, numEraseBlocks, err)
	}
	return err
}
