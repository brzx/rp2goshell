//go:build !pico_w && !pico2

package main

const (
	boardName   = "Host-Test"
	flashOffset = 0
	blockCount  = 64 // 单元测试默认 256KB[span_5](start_span)[span_5](end_span)
)
