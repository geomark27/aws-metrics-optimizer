package batch

import (
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

type Metric struct {
	ResourceID string
	Cost       float64
	Timestamp  time.Time
}

type MetricBatcher struct {
	mu        sync.Mutex
	buffer    []Metric
	batchSize int
	ticker    *time.Ticker
	db        *dynamodb.Client
	tableName string
}

func NewMetricBatcher(db *dynamodb.Client, table string, batchSize int, flushInterval time.Duration) *MetricBatcher {
	b := &MetricBatcher{
		buffer:    make([]Metric, 0, batchSize),
		batchSize: batchSize,
		ticker:    time.NewTicker(flushInterval),
		db:        db,
		tableName: table,
	}
	go b.autoFlush()
	return b
}

func (b *MetricBatcher) Add(metric Metric) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.buffer = append(b.buffer, metric)
	if len(b.buffer) >= b.batchSize {
		b.flush()
	}
}

func (b *MetricBatcher) flush() {
	if len(b.buffer) == 0 {
		return
	}
	// BatchWriteItem: 1 I/O para hasta 25 items
	// TODO: Implementar BatchWriteItem
	b.buffer = b.buffer[:0]
}

func (b *MetricBatcher) autoFlush() {
	for range b.ticker.C {
		b.mu.Lock()
		b.flush()
		b.mu.Unlock()
	}
}
