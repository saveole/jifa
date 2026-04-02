package service

import (
	"gc-analyzer/internal/model"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TestPauseStatistics tests pause statistics calculation
func TestPauseStatistics(t *testing.T) {
	fileID := primitive.NewObjectID()

	tests := []struct {
		name           string
		events         []*model.GCEvent
		expectedStats  model.PauseStatistics
	}{
		{
			name: "single event",
			events: []*model.GCEvent{
				createTestEvent(fileID, 1, 1000.0, 50.0, model.EventTypeG1YoungGC),
			},
			expectedStats: model.PauseStatistics{
				TotalPauseTime: 50.0,
				PauseCount:     1,
				AveragePause:   50.0,
				MedianPause:    50.0,
				P99Pause:       50.0,
				P999Pause:      50.0,
				MaxPause:       50.0,
			},
		},
		{
			name: "multiple events",
			events: []*model.GCEvent{
				createTestEvent(fileID, 1, 1000.0, 10.0, model.EventTypeG1YoungGC),
				createTestEvent(fileID, 2, 2000.0, 20.0, model.EventTypeG1YoungGC),
				createTestEvent(fileID, 3, 3000.0, 30.0, model.EventTypeG1YoungGC),
				createTestEvent(fileID, 4, 4000.0, 40.0, model.EventTypeG1YoungGC),
				createTestEvent(fileID, 5, 5000.0, 50.0, model.EventTypeG1YoungGC),
			},
			expectedStats: model.PauseStatistics{
				TotalPauseTime: 150.0,
				PauseCount:     5,
				AveragePause:   30.0,
				MedianPause:    30.0, // sorted: 10,20,30,40,50 -> median is 30
				MaxPause:       50.0,
			},
		},
		{
			name: "events with zero pause",
			events: []*model.GCEvent{
				createTestEvent(fileID, 1, 1000.0, 0.0, model.EventTypeG1ConcurrentCycle),
				createTestEvent(fileID, 2, 2000.0, 50.0, model.EventTypeG1YoungGC),
			},
			expectedStats: model.PauseStatistics{
				TotalPauseTime: 50.0,
				PauseCount:     1, // only count events with pause > 0
				AveragePause:   50.0,
				MedianPause:    50.0,
				MaxPause:       50.0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calc := NewStatsCalculator()
			for _, event := range tt.events {
				calc.AddEvent(event)
			}
			stats := calc.GetPauseStatistics()

			assert.Equal(t, tt.expectedStats.TotalPauseTime, stats.TotalPauseTime)
			assert.Equal(t, tt.expectedStats.PauseCount, stats.PauseCount)
			assert.Equal(t, tt.expectedStats.AveragePause, stats.AveragePause)
			assert.Equal(t, tt.expectedStats.MaxPause, stats.MaxPause)
			// Median may vary slightly
			if tt.expectedStats.MedianPause > 0 {
				assert.InDelta(t, tt.expectedStats.MedianPause, stats.MedianPause, 0.1)
			}
		})
	}
}

// TestPercentileCalculation tests P50, P90, P99, P999 calculations
func TestPercentileCalculation(t *testing.T) {
	fileID := primitive.NewObjectID()

	// Create 100 events with pauses 1-100ms
	events := make([]*model.GCEvent, 100)
	for i := 0; i < 100; i++ {
		events[i] = createTestEvent(fileID, i+1, float64(i*1000), float64(i+1), model.EventTypeG1YoungGC)
	}

	calc := NewStatsCalculator()
	for _, event := range events {
		calc.AddEvent(event)
	}
	stats := calc.GetPauseStatistics()

	// P50 should be around 50
	assert.InDelta(t, 50.0, stats.MedianPause, 1.0)
	// P99 should be around 99
	assert.InDelta(t, 99.0, stats.P99Pause, 1.0)
	// P999 should be around 99.9
	assert.InDelta(t, 99.9, stats.P999Pause, 0.5)
}

// TestThroughputCalculation tests throughput calculation
func TestThroughputCalculation(t *testing.T) {
	fileID := primitive.NewObjectID()

	tests := []struct {
		name             string
		events           []*model.GCEvent
		expectedThroughput float64
	}{
		{
			name: "100% throughput - no pauses",
			events: []*model.GCEvent{
				createTestEvent(fileID, 1, 0.0, 0.0, model.EventTypeG1ConcurrentCycle),
				createTestEvent(fileID, 2, 1000.0, 0.0, model.EventTypeG1ConcurrentCycle),
			},
			expectedThroughput: 100.0,
		},
		{
			name: "95% throughput",
			events: []*model.GCEvent{
				createTestEventWithRange(fileID, 1, 0.0, 1000.0, 50.0, model.EventTypeG1YoungGC),
			},
			expectedThroughput: 95.0, // 50ms pause out of 1000ms = 95% throughput
		},
		{
			name: "multiple events throughput",
			events: []*model.GCEvent{
				createTestEventWithRange(fileID, 1, 0.0, 1000.0, 20.0, model.EventTypeG1YoungGC),
				createTestEventWithRange(fileID, 2, 1000.0, 2000.0, 30.0, model.EventTypeG1YoungGC),
			},
			expectedThroughput: 97.5, // 50ms pause out of 2000ms = 97.5% throughput
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calc := NewStatsCalculator()
			for _, event := range tt.events {
				calc.AddEvent(event)
			}
			throughput := calc.GetThroughput()

			assert.InDelta(t, tt.expectedThroughput, throughput, 0.1)
		})
	}
}

// TestMemoryStatistics tests memory statistics calculation
func TestMemoryStatistics(t *testing.T) {
	fileID := primitive.NewObjectID()

	events := []*model.GCEvent{
		createTestEventWithMemory(fileID, 1, 1000.0, 50.0, model.EventTypeG1YoungGC,
			1024*1024, 2048*1024, // heap: 1GB used, 2GB capacity
			512*1024, 512*1024, // young
			512*1024, 1536*1024, // old
			64*1024, 128*1024), // metaspace
		createTestEventWithMemory(fileID, 2, 2000.0, 50.0, model.EventTypeG1YoungGC,
			1536*1024, 2048*1024, // heap: 1.5GB used
			512*1024, 512*1024,
			1024*1024, 1536*1024,
			80*1024, 128*1024),
	}

	calc := NewStatsCalculator()
	for _, event := range events {
		calc.AddEvent(event)
	}
	stats := calc.GetMemoryStatistics()

	// Average heap used should be (1GB + 1.5GB) / 2 = 1.25GB
	assert.InDelta(t, 1280*1024, stats.Heap.UsedAvgAfterFull, float64(100*1024))
	// Max heap used should be 1.5GB
	assert.Equal(t, int64(1536*1024), stats.Heap.UsedMax)
}

// TestPhaseStatistics tests phase statistics calculation
func TestPhaseStatistics(t *testing.T) {
	fileID := primitive.NewObjectID()

	events := []*model.GCEvent{
		createTestEvent(fileID, 1, 1000.0, 50.0, model.EventTypeG1YoungGC),
		createTestEvent(fileID, 2, 1500.0, 60.0, model.EventTypeG1YoungGC), // interval = 500ms
		createTestEvent(fileID, 3, 2500.0, 100.0, model.EventTypeG1MixedGC), // interval = 1000ms
		createTestEvent(fileID, 4, 3000.0, 30.0, model.EventTypeG1Remark),
	}

	calc := NewStatsCalculator()
	for _, event := range events {
		calc.AddEvent(event)
	}
	stats := calc.GetPhaseStatistics()

	// Should have Young GC stats
	assert.Greater(t, len(stats.Parents), 0)

	// Find Young GC parent stats
	var youngGCStats *model.ParentStatisticsInfo
	for i, parent := range stats.Parents {
		if parent.Parent.Name == "G1YoungGC" {
			youngGCStats = &stats.Parents[i]
			break
		}
	}
	assert.NotNil(t, youngGCStats)
	assert.Equal(t, 2, youngGCStats.Parent.Count)
	assert.Equal(t, 55.0, youngGCStats.Parent.DurationAvg) // (50+60)/2
}

// TestObjectStatistics tests object statistics calculation
func TestObjectStatistics(t *testing.T) {
	fileID := primitive.NewObjectID()

	events := []*model.GCEvent{
		createTestEventWithPromotion(fileID, 1, 1000.0, 50.0, model.EventTypeG1YoungGC, 10240, 51200), // 10MB promotion, 50MB allocation
		createTestEventWithPromotion(fileID, 2, 2000.0, 50.0, model.EventTypeG1YoungGC, 20480, 51200), // 20MB promotion, 50MB allocation
	}

	calc := NewStatsCalculator()
	for _, event := range events {
		calc.AddEvent(event)
	}
	stats := calc.GetObjectStatistics()

	// Average promotion = (10MB + 20MB) / 2 = 15MB
	assert.Equal(t, int64(15360), stats.AvgPromotion) // in KB
	// Max promotion = 20MB
	assert.Equal(t, int64(20480), stats.MaxPromotion)
	// Allocation rate = 100MB / 2000ms = 51.2KB/ms
	assert.InDelta(t, 51.2, stats.AllocationRate, 5.0)
}

// TestIncrementalUpdate tests incremental statistics update
func TestIncrementalUpdate(t *testing.T) {
	fileID := primitive.NewObjectID()

	calc := NewStatsCalculator()

	// Add first batch
	calc.AddEvent(createTestEvent(fileID, 1, 1000.0, 50.0, model.EventTypeG1YoungGC))
	stats1 := calc.GetPauseStatistics()
	assert.Equal(t, 1, stats1.PauseCount)
	assert.Equal(t, 50.0, stats1.TotalPauseTime)

	// Add second batch
	calc.AddEvent(createTestEvent(fileID, 2, 2000.0, 100.0, model.EventTypeG1YoungGC))
	stats2 := calc.GetPauseStatistics()
	assert.Equal(t, 2, stats2.PauseCount)
	assert.Equal(t, 150.0, stats2.TotalPauseTime)
	assert.Equal(t, 100.0, stats2.MaxPause)
}

// TestEmptyEvents tests handling of empty event list
func TestEmptyEvents(t *testing.T) {
	calc := NewStatsCalculator()

	stats := calc.GetPauseStatistics()
	assert.Equal(t, 0, stats.PauseCount)
	assert.Equal(t, 0.0, stats.TotalPauseTime)

	throughput := calc.GetThroughput()
	assert.Equal(t, 100.0, throughput) // No GC = 100% throughput
}

// Helper functions

func createTestEvent(fileID primitive.ObjectID, gcid int, startTime, pause float64, eventType model.GCEventType) *model.GCEvent {
	event := model.NewGCEvent(fileID, gcid)
	event.SetStartTime(startTime)
	event.Duration = pause
	event.Pause = pause
	event.EventType = eventType
	return event
}

func createTestEventWithRange(fileID primitive.ObjectID, gcid int, startTime, endTime, pause float64, eventType model.GCEventType) *model.GCEvent {
	event := model.NewGCEvent(fileID, gcid)
	event.SetStartTime(startTime)
	event.Duration = endTime - startTime
	event.Pause = pause
	event.EventType = eventType
	return event
}

func createTestEventWithMemory(fileID primitive.ObjectID, gcid int, startTime, pause float64, eventType model.GCEventType,
	heapUsed, heapCapacity, youngUsed, youngCapacity, oldUsed, oldCapacity, metaUsed, metaCapacity int64) *model.GCEvent {
	event := createTestEvent(fileID, gcid, startTime, pause, eventType)
	event.Memory = map[string]*model.GCMemoryItem{
		"heap": {
			Area:         model.MemoryAreaHeap,
			PreUsed:      heapUsed,
			PreCapacity:  heapCapacity,
			PostUsed:     heapUsed,
			PostCapacity: heapCapacity,
		},
		"young": {
			Area:         model.MemoryAreaYoung,
			PreUsed:      youngUsed,
			PreCapacity:  youngCapacity,
			PostUsed:     youngUsed,
			PostCapacity: youngCapacity,
		},
		"old": {
			Area:         model.MemoryAreaOld,
			PreUsed:      oldUsed,
			PreCapacity:  oldCapacity,
			PostUsed:     oldUsed,
			PostCapacity: oldCapacity,
		},
		"metaspace": {
			Area:         model.MemoryAreaMetaspace,
			PreUsed:      metaUsed,
			PreCapacity:  metaCapacity,
			PostUsed:     metaUsed,
			PostCapacity: metaCapacity,
		},
	}
	return event
}

func createTestEventWithPromotion(fileID primitive.ObjectID, gcid int, startTime, pause float64, eventType model.GCEventType, promotion, allocation int64) *model.GCEvent {
	event := createTestEvent(fileID, gcid, startTime, pause, eventType)
	event.Promotion = promotion
	event.Allocation = allocation
	event.Interval = 1000.0 // 1 second interval
	return event
}

// TestWithRealGCLog tests statistics with real GC log parsing
func TestWithRealGCLog(t *testing.T) {
	// This test will be enabled after parser integration
	t.Skip("Requires parser integration")
}

// BenchmarkPauseStatistics benchmarks pause statistics calculation
func BenchmarkPauseStatistics(b *testing.B) {
	fileID := primitive.NewObjectID()
	events := make([]*model.GCEvent, 1000)
	for i := 0; i < 1000; i++ {
		events[i] = createTestEvent(fileID, i+1, float64(i*100), float64(50+math.Sin(float64(i))*20), model.EventTypeG1YoungGC)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calc := NewStatsCalculator()
		for _, event := range events {
			calc.AddEvent(event)
		}
		calc.GetPauseStatistics()
	}
}
