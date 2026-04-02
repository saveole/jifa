package watcher

import (
	"bufio"
	"errors"
	"io"
	"os"
	"time"
)

// FileReader provides buffered reading of a file with offset support
type FileReader struct {
	file     *os.File
	reader   *bufio.Reader
	filePath string
	offset   int64
	size     int64
}

// NewFileReader creates a new FileReader
func NewFileReader(filePath string) (*FileReader, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}

	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}

	return &FileReader{
		file:     file,
		reader:   bufio.NewReaderSize(file, 64*1024),
		filePath: filePath,
		offset:   0,
		size:     info.Size(),
	}, nil
}

// ReadLine reads a single line from the file
func (r *FileReader) ReadLine() (string, error) {
	line, err := r.reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	// Remove trailing newline
	if len(line) > 0 && line[len(line)-1] == '\n' {
		line = line[:len(line)-1]
	}
	// Remove carriage return if present
	if len(line) > 0 && line[len(line)-1] == '\r' {
		line = line[:len(line)-1]
	}

	// Update offset
	r.offset += int64(len(line) + 1) // +1 for newline

	return line, nil
}

// Seek sets the read position
func (r *FileReader) Seek(offset int64) error {
	_, err := r.file.Seek(offset, io.SeekStart)
	if err != nil {
		return err
	}
	r.offset = offset
	// Reset the reader buffer
	r.reader.Reset(r.file)
	return nil
}

// Offset returns the current read offset
func (r *FileReader) Offset() int64 {
	return r.offset
}

// Size returns the total file size
func (r *FileReader) Size() int64 {
	return r.size
}

// Close closes the file reader
func (r *FileReader) Close() error {
	return r.file.Close()
}

// FileLoader handles loading files with different strategies based on size
type FileLoader struct {
	smallFileThreshold  int64 // < this: direct parse
	mediumFileThreshold int64 // < this: chunked read
	chunkSize           int64
}

// NewFileLoader creates a new FileLoader
func NewFileLoader(smallFileThreshold int64) *FileLoader {
	return &FileLoader{
		smallFileThreshold:  smallFileThreshold,
		mediumFileThreshold: 100 * 1024 * 1024, // 100MB
		chunkSize:          1 * 1024 * 1024,    // 1MB chunks
	}
}

// WithMediumThreshold sets the medium file threshold
func (l *FileLoader) WithMediumThreshold(threshold int64) *FileLoader {
	l.mediumFileThreshold = threshold
	return l
}

// WithChunkSize sets the chunk size for reading
func (l *FileLoader) WithChunkSize(size int64) *FileLoader {
	l.chunkSize = size
	return l
}

// Load loads a file and reports progress
func (l *FileLoader) Load(filePath string, progressCallback func(Progress)) (*LoadResult, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return nil, err
	}

	startTime := time.Now()
	fileSize := info.Size()

	reader, err := NewFileReader(filePath)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	result := &LoadResult{
		TotalBytes: fileSize,
	}

	// Choose strategy based on file size
	if fileSize <= l.smallFileThreshold {
		// Small file: direct synchronous parse
		return l.loadDirect(reader, result, startTime, progressCallback)
	} else if fileSize <= l.mediumFileThreshold {
		// Medium file: chunked read with progress
		return l.loadChunked(reader, result, startTime, progressCallback)
	} else {
		// Large file: background goroutine with progress
		return l.loadBackground(reader, result, startTime, progressCallback)
	}
}

// loadDirect loads a small file directly
func (l *FileLoader) loadDirect(reader *FileReader, result *LoadResult, startTime time.Time, progressCallback func(Progress)) (*LoadResult, error) {
	for {
		_, err := reader.ReadLine()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}
		result.TotalLines++
	}

	result.Duration = time.Since(startTime)

	// Report final progress
	if progressCallback != nil {
		progressCallback(Progress{
			TotalBytes:   result.TotalBytes,
			ParsedBytes: result.TotalBytes,
			Percentage:  100,
			EventsParsed: result.TotalLines,
			ElapsedTime:  result.Duration,
		})
	}

	return result, nil
}

// loadChunked loads a medium file in chunks with progress reporting
func (l *FileLoader) loadChunked(reader *FileReader, result *LoadResult, startTime time.Time, progressCallback func(Progress)) (*LoadResult, error) {
	lastReportTime := startTime
	reportInterval := 100 * time.Millisecond

	for {
		line, err := reader.ReadLine()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}
		result.TotalLines++

		// Report progress periodically
		now := time.Now()
		if now.Sub(lastReportTime) >= reportInterval && progressCallback != nil {
			lastReportTime = now
			elapsed := now.Sub(startTime)
			parsedBytes := reader.Offset()
			percentage := int(float64(parsedBytes) / float64(result.TotalBytes) * 100)

			var estimated time.Duration
			if parsedBytes > 0 && percentage > 0 && percentage < 100 {
				estimated = time.Duration(float64(elapsed) / float64(percentage) * float64(100-percentage))
			}

			progressCallback(Progress{
				TotalBytes:    result.TotalBytes,
				ParsedBytes:  parsedBytes,
				Percentage:   percentage,
				EventsParsed: result.TotalLines,
				ElapsedTime:   elapsed,
				EstimatedTime: estimated,
			})
		}

		// Prevent unused variable warning
		_ = line
	}

	result.Duration = time.Since(startTime)

	// Report final progress
	if progressCallback != nil {
		progressCallback(Progress{
			TotalBytes:   result.TotalBytes,
			ParsedBytes:  result.TotalBytes,
			Percentage:   100,
			EventsParsed: result.TotalLines,
			ElapsedTime:   result.Duration,
		})
	}

	return result, nil
}

// loadBackground loads a large file using background goroutines
func (l *FileLoader) loadBackground(reader *FileReader, result *LoadResult, startTime time.Time, progressCallback func(Progress)) (*LoadResult, error) {
	// For now, use the same approach as chunked but with more frequent progress updates
	// In a production system, this would use parallel chunk parsing
	return l.loadChunked(reader, result, startTime, progressCallback)
}
