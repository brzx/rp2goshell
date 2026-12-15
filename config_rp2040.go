//go:build pico_w

package main

// Pico W 有 2MB Flash，跳过前 1MB（足够容纳 TinyGo 固件），使用后 1MB
const (
	boardName   = "RP2040"
	flashOffset = 1024 * 1024                   // 跳过前 1MB 固件区[span_0](start_span)[span_0](end_span)
	blockCount  = (1 * 1024 * 1024) / blockSize // 使用剩余 1MB (256 块)[span_1](start_span)[span_1](end_span)
)
