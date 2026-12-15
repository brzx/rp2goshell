//go:build pico2

package main

// Pico 2 有 4MB Flash，跳过前 1MB（足够容纳 TinyGo 固件），使用后 3MB
const (
	boardName   = "RP2350"
	flashOffset = 1024 * 1024                   // 跳过前 1MB 固件区[span_2](start_span)[span_2](end_span)
	blockCount  = (3 * 1024 * 1024) / blockSize // 使用剩余 3MB (768 块)[span_3](start_span)[span_3](end_span)[span_4](start_span)[span_4](end_span)
)
