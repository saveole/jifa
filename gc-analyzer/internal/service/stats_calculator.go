package service

import (
	"gc-analyzer/internal/model"
	"sort"
)

// StatsCalculator calculates GC statistics from events
type StatsCalculator struct {
	// Pause tracking
	pauses []float64

	// Time tracking
	minTime float64
	maxTime float64

	// Memory tracking
	heapUsedSamples  []int64
	youngUsedSamples []int64
	oldUsedSamples   []int64
	metaUsedSamples  []int64
	heapCapacity     int64
	youngCapacity    int64
	oldCapacity      int64
	metaCapacity     int64

	// Phase tracking
	phaseStats map[string]*phaseAccumulator

	// Object statistics
	promotions   []int64
	allocations  []int64
	intervals    []float64
	totalAllocKB int64
	totalTimeMs  float64

	// Event count
	eventCount int
}

type phaseAccumulator struct {
	count         int
	totalDuration float64
	maxDuration   float64
	intervals     []float64
	durations     []float64
}

// NewStatsCalculator creates a new StatsCalculator
func NewStatsCalculator() *StatsCalculator {
	return &StatsCalculator{
		pauses:      make([]float64, 0),
		phaseStats:  make(map[string]*phaseAccumulator),
		minTime:     -1,
		promotions:  make([]int64, 0),
		allocations: make([]int64, 0),
		intervals:   make([]float64, 0),
	}
}

// AddEvent adds a GC event to the calculator
func (c *StatsCalculator) AddEvent(event *model.GCEvent) {
	c.eventCount++

	// Track time range
	if c.minTime < 0 || event.StartTime < c.minTime {
		c.minTime = event.StartTime
	}
	endTime := event.StartTime + event.Duration
	if endTime > c.maxTime {
		c.maxTime = endTime
	}

	// Track pauses (only for pause events)
	if event.Pause > 0 {
		c.pauses = append(c.pauses, event.Pause)
	}

	// Track memory samples
	if event.Memory != nil {
		if heap, ok := event.Memory["heap"]; ok {
			c.heapUsedSamples = append(c.heapUsedSamples, heap.PreUsed)
			c.heapCapacity = heap.PreCapacity
		}
		if young, ok := event.Memory["young"]; ok {
			c.youngUsedSamples = append(c.youngUsedSamples, young.PreUsed)
			c.youngCapacity = young.PreCapacity
		}
		if old, ok := event.Memory["old"]; ok {
			c.oldUsedSamples = append(c.oldUsedSamples, old.PreUsed)
			c.oldCapacity = old.PreCapacity
		}
		if meta, ok := event.Memory["metaspace"]; ok {
			c.metaUsedSamples = append(c.metaUsedSamples, meta.PreUsed)
			c.metaCapacity = meta.PreCapacity
		}
	}

	// Track phase statistics
	eventType := string(event.EventType)
	if _, ok := c.phaseStats[eventType]; !ok {
		c.phaseStats[eventType] = &phaseAccumulator{}
	}
	acc := c.phaseStats[eventType]
	acc.count++
	acc.totalDuration += event.Pause
	if event.Pause > acc.maxDuration {
		acc.maxDuration = event.Pause
	}
	acc.durations = append(acc.durations, event.Pause)
	if event.Interval > 0 {
		acc.intervals = append(acc.intervals, event.Interval)
	}

	// Track object statistics
	if event.Promotion > 0 {
		c.promotions = append(c.promotions, event.Promotion)
	}
	if event.Allocation > 0 {
		c.allocations = append(c.allocations, event.Allocation)
	}
	if event.Interval > 0 {
		c.intervals = append(c.intervals, event.Interval)
		c.totalTimeMs += event.Interval
	}
	c.totalAllocKB += event.Allocation
}

// GetPauseStatistics returns calculated pause statistics
func (c *StatsCalculator) GetPauseStatistics() model.PauseStatistics {
	if len(c.pauses) == 0 {
		return model.PauseStatistics{}
	}

	// Sort pauses for percentile calculation
	sortedPauses := make([]float64, len(c.pauses))
	copy(sortedPauses, c.pauses)
	sort.Float64s(sortedPauses)

	var total float64
	for _, p := range sortedPauses {
		total += p
	}

	count := len(sortedPauses)
	avg := total / float64(count)

	return model.PauseStatistics{
		TotalPauseTime: total,
		PauseCount:     count,
		AveragePause:   avg,
		MedianPause:    percentile(sortedPauses, 50),
		P99Pause:       percentile(sortedPauses, 99),
		P999Pause:      percentile(sortedPauses, 99.9),
		MaxPause:       sortedPauses[len(sortedPauses)-1],
	}
}

// GetThroughput returns the application throughput (percentage of time not in GC pause)
func (c *StatsCalculator) GetThroughput() float64 {
	if c.maxTime <= c.minTime {
		return 100.0 // No time range = 100% throughput
	}

	totalTime := c.maxTime - c.minTime
	var totalPause float64
	for _, p := range c.pauses {
		totalPause += p
	}

	if totalTime <= 0 {
		return 100.0
	}

	throughput := 100.0 * (1.0 - totalPause/totalTime)
	if throughput < 0 {
		return 0
	}
	if throughput > 100 {
		return 100
	}
	return throughput
}

// GetMemoryStatistics returns calculated memory statistics
func (c *StatsCalculator) GetMemoryStatistics() model.MemoryStatistics {
	return model.MemoryStatistics{
		Heap:      c.getMemoryItem(c.heapUsedSamples, c.heapCapacity),
		Young:     c.getMemoryItem(c.youngUsedSamples, c.youngCapacity),
		Old:       c.getMemoryItem(c.oldUsedSamples, c.oldCapacity),
		Metaspace: c.getMemoryItem(c.metaUsedSamples, c.metaCapacity),
	}
}

func (c *StatsCalculator) getMemoryItem(samples []int64, capacity int64) model.MemoryStatisticsItem {
	if len(samples) == 0 {
		return model.MemoryStatisticsItem{}
	}

	var sum int64
	var max int64
	for _, s := range samples {
		sum += s
		if s > max {
			max = s
		}
	}

	return model.MemoryStatisticsItem{
		CapacityAvg:      capacity,
		UsedMax:          max,
		UsedAvgAfterFull: sum / int64(len(samples)),
	}
}

// GetPhaseStatistics returns calculated phase statistics
func (c *StatsCalculator) GetPhaseStatistics() model.PhaseStatistics {
	var parents []model.ParentStatisticsInfo

	for eventType, acc := range c.phaseStats {
		var intervalSum float64
		for _, i := range acc.intervals {
			intervalSum += i
		}

		intervalAvg := 0.0
		if len(acc.intervals) > 0 {
			intervalAvg = intervalSum / float64(len(acc.intervals))
		}

		durationAvg := 0.0
		if acc.count > 0 {
			durationAvg = acc.totalDuration / float64(acc.count)
		}

		parent := model.ParentStatisticsInfo{
			Parent: model.PhaseStatisticItem{
				Name:          eventType,
				Count:         acc.count,
				DurationAvg:   durationAvg,
				DurationMax:   acc.maxDuration,
				TotalDuration: acc.totalDuration,
				IntervalAvg:   intervalAvg,
			},
			Phases: []model.PhaseStatisticItem{},
			Causes: []model.PhaseStatisticItem{},
		}
		parents = append(parents, parent)
	}

	return model.PhaseStatistics{Parents: parents}
}

// ObjectStatistics represents object allocation and promotion statistics
type ObjectStatistics struct {
	TotalPromotion  int64
	AvgPromotion    int64
	MaxPromotion    int64
	TotalAllocation int64
	AllocationRate  float64 // KB per ms
}

// GetObjectStatistics returns calculated object statistics
func (c *StatsCalculator) GetObjectStatistics() ObjectStatistics {
	stats := ObjectStatistics{}

	if len(c.promotions) == 0 {
		return stats
	}

	var totalPromo int64
	var maxPromo int64
	for _, p := range c.promotions {
		totalPromo += p
		if p > maxPromo {
			maxPromo = p
		}
	}

	stats.TotalPromotion = totalPromo
	stats.AvgPromotion = totalPromo / int64(len(c.promotions))
	stats.MaxPromotion = maxPromo
	stats.TotalAllocation = c.totalAllocKB

	// Allocation rate = total allocation / total time
	if c.totalTimeMs > 0 {
		stats.AllocationRate = float64(c.totalAllocKB) / c.totalTimeMs
	}

	return stats
}

// GetTimeRange returns the time range of all events
func (c *StatsCalculator) GetTimeRange() model.TimeRange {
	return model.TimeRange{
		Start: c.minTime,
		End:   c.maxTime,
	}
}

// GetEventCount returns the total number of events
func (c *StatsCalculator) GetEventCount() int {
	return c.eventCount
}

// percentile calculates the percentile value from a sorted slice
func percentile(sortedData []float64, p float64) float64 {
	if len(sortedData) == 0 {
		return 0
	}
	if len(sortedData) == 1 {
		return sortedData[0]
	}

	// Use linear interpolation
	index := (p / 100.0) * float64(len(sortedData)-1)
	lower := int(index)
	upper := lower + 1
	if upper >= len(sortedData) {
		return sortedData[len(sortedData)-1]
	}

	fraction := index - float64(lower)
	return sortedData[lower] + fraction*(sortedData[upper]-sortedData[lower])
}
