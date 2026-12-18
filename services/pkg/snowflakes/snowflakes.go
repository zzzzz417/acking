package snowflakes

import (
	"errors"
	"sync"
	"time"
)

// Snowflake ID 结构 (64 bits):
//   0  | 41 bits timestamp | 10 bits workerID | 12 bits sequence
//
// 最大序列号: 4095/ms, 最大 workerID: 1023
// 起始纪元: 2024-01-01 00:00:00 UTC

const (
	workerIDBits   = 10
	sequenceBits   = 12
	maxWorkerID    = -1 ^ (-1 << workerIDBits)   // 1023
	maxSequence    = -1 ^ (-1 << sequenceBits)   // 4095
	workerIDShift  = sequenceBits                // 12
	timestampShift = sequenceBits + workerIDBits // 22

	// 自定义纪元: 2024-01-01 00:00:00 UTC (毫秒)
	epoch = 1704067200000

	// 时钟回拨容忍阈值
	maxClockBackward = 5 * time.Millisecond

	// 序列号耗尽时最大等待时间
	//maxWaitDuration = 5 * time.Millisecond
	maxWaitDuration = 5
)

var (
	ErrClockBackward   = errors.New("snowflake: clock moved backward beyond tolerance")
	ErrSequenceExhaust = errors.New("snowflake: sequence exhausted, wait timeout")
	ErrInvalidWorkerID = errors.New("snowflake: workerID out of range [0, 1023]")
)

// Generator 是线程安全的 Snowflake ID 生成器
type Generator struct {
	mu        sync.Mutex
	workerID  int64
	sequence  int64
	lastStamp int64
}

// New 创建一个新的 Generator, workerID 范围 [0, 1023]
func New(workerID int64) (*Generator, error) {
	if workerID < 0 || workerID > maxWorkerID {
		return nil, ErrInvalidWorkerID
	}
	return &Generator{workerID: workerID}, nil
}

// NextID returns an ID without advancing generator state on failure.
func (g *Generator) NextID() (int64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := time.Now().UnixMilli()

	// 回拨
	if now < g.lastStamp {
		diff := g.lastStamp - now
		if diff > int64(maxClockBackward/time.Millisecond) {
			return 0, ErrClockBackward
		}

		time.Sleep(time.Duration(diff) * time.Millisecond)
		now = time.Now().UnixMilli()
		if now < g.lastStamp {
			return 0, ErrClockBackward
		}
	}

	var nextSequence int64

	if now == g.lastStamp {
		nextSequence = g.sequence + 1

		if nextSequence > maxSequence {
			now = waitNextMillis(g.lastStamp)
			if now < 0 {
				return 0, ErrSequenceExhaust
			}
			nextSequence = 0
		}
	}

	// Commit state only after all failure paths have passed.
	g.lastStamp = now
	g.sequence = nextSequence

	return ((now - epoch) << timestampShift) |
		(g.workerID << workerIDShift) |
		nextSequence, nil
}

// waitNextMillis 自旋等待下一毫秒, 超时返回 -1
func waitNextMillis(last int64) int64 {
	deadline := time.Now().Add(maxWaitDuration)
	for {
		now := time.Now().UnixMilli()
		if now > last {
			return now
		}
		if time.Now().After(deadline) {
			return -1
		}
		time.Sleep(100 * time.Microsecond)
	}
}
