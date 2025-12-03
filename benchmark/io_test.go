package benchmark

import (
	"context"
	"testing"
	"time"

	"github.com/geomark27/aws-metrics-optimizer/cache"
)

func BenchmarkWithoutCache(b *testing.B) {
    for i := 0; i < b.N; i++ {
        time.Sleep(200 * time.Millisecond)
    }
}

func BenchmarkWithCache(b *testing.B)  {
	c, err := cache.NewCostCache("localhost:6379", 5*time.Minute)
	if err != nil {
		b.Fatalf("failed to create cache: %v", err)
	}
	ctx := context.Background()
	
	c.Set(ctx, "i-123", 0.25)
	
	b.ResetTimer()
    for i := 0; i < b.N; i++ {
        c.Get(ctx, "i-123")
    }
}