package dataset

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"

	"github.com/yongPhone/agentbench/core"
)

// ============================================================================
// 数据集加载器
// ============================================================================

// DatasetLoader 数据集加载器接口
type DatasetLoader[Input, Output any] interface {
	Load(ctx context.Context) (*core.TestSuite[Input, Output], error)
}

// ============================================================================
// JSON 加载器
// ============================================================================

// JSONLoader JSON 数据集加载器
type JSONLoader[Input, Output any] struct {
	filePath string
	registry *core.ScorerRegistry[Input, Output]
}

// NewJSONLoader 创建 JSON 加载器
func NewJSONLoader[Input, Output any](filePath string, registry *core.ScorerRegistry[Input, Output]) *JSONLoader[Input, Output] {
	return &JSONLoader[Input, Output]{
		filePath: filePath,
		registry: registry,
	}
}

// Load 加载 JSON 数据集
func (l *JSONLoader[Input, Output]) Load(ctx context.Context) (*core.TestSuite[Input, Output], error) {
	data, err := os.ReadFile(l.filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return core.LoadTestSuiteFromJSON[Input, Output](data, l.registry)
}

// ============================================================================
// CSV 加载器
// ============================================================================

// CSVLoader CSV 数据集加载器
type CSVLoader[Input, Output any] struct {
	filePath      string
	inputParser   func(row []string) (Input, error)
	nameColumn    int
	inputColumn   int
	hasHeader     bool
	defaultScorer core.Scorer[Input, Output]
}

// CSVLoaderConfig CSV 加载器配置
type CSVLoaderConfig[Input, Output any] struct {
	FilePath      string
	InputParser   func(row []string) (Input, error)
	NameColumn    int
	InputColumn   int
	HasHeader     bool
	DefaultScorer core.Scorer[Input, Output]
}

// NewCSVLoader 创建 CSV 加载器
func NewCSVLoader[Input, Output any](config CSVLoaderConfig[Input, Output]) *CSVLoader[Input, Output] {
	return &CSVLoader[Input, Output]{
		filePath:      config.FilePath,
		inputParser:   config.InputParser,
		nameColumn:    config.NameColumn,
		inputColumn:   config.InputColumn,
		hasHeader:     config.HasHeader,
		defaultScorer: config.DefaultScorer,
	}
}

// Load 加载 CSV 数据集
func (l *CSVLoader[Input, Output]) Load(ctx context.Context) (*core.TestSuite[Input, Output], error) {
	file, err := os.Open(l.filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	suite := core.NewTestSuite[Input, Output](l.filePath)

	// 跳过表头
	if l.hasHeader {
		if _, err := reader.Read(); err != nil {
			return nil, fmt.Errorf("failed to read header: %w", err)
		}
	}

	rowNum := 0
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read row %d: %w", rowNum, err)
		}

		name := fmt.Sprintf("test_%d", rowNum)
		if l.nameColumn >= 0 && l.nameColumn < len(row) {
			name = row[l.nameColumn]
		}

		input, err := l.inputParser(row)
		if err != nil {
			return nil, fmt.Errorf("failed to parse input for row %d: %w", rowNum, err)
		}

		tc := &core.TestCase[Input, Output]{
			Name:   name,
			Input:  input,
			Scorer: l.defaultScorer,
		}

		suite.AddTestCase(tc)
		rowNum++
	}

	return suite, nil
}

// ============================================================================
// 内存加载器
// ============================================================================

// MemoryLoader 内存数据集加载器
type MemoryLoader[Input, Output any] struct {
	suite *core.TestSuite[Input, Output]
}

// NewMemoryLoader 创建内存加载器
func NewMemoryLoader[Input, Output any](suite *core.TestSuite[Input, Output]) *MemoryLoader[Input, Output] {
	return &MemoryLoader[Input, Output]{suite: suite}
}

// Load 加载内存数据集
func (l *MemoryLoader[Input, Output]) Load(ctx context.Context) (*core.TestSuite[Input, Output], error) {
	return l.suite, nil
}

// ============================================================================
// 组合加载器
// ============================================================================

// CompositeLoader 组合加载器（加载多个数据集）
type CompositeLoader[Input, Output any] struct {
	loaders []DatasetLoader[Input, Output]
	name    string
}

// NewCompositeLoader 创建组合加载器
func NewCompositeLoader[Input, Output any](name string, loaders []DatasetLoader[Input, Output]) *CompositeLoader[Input, Output] {
	return &CompositeLoader[Input, Output]{
		loaders: loaders,
		name:    name,
	}
}

// Load 加载所有数据集并合并
func (l *CompositeLoader[Input, Output]) Load(ctx context.Context) (*core.TestSuite[Input, Output], error) {
	suite := core.NewTestSuite[Input, Output](l.name)

	for _, loader := range l.loaders {
		subSuite, err := loader.Load(ctx)
		if err != nil {
			return nil, err
		}

		for _, tc := range subSuite.TestCases {
			suite.AddTestCase(tc)
		}
	}

	return suite, nil
}

// ============================================================================
// 数据集转换器
// ============================================================================

// DatasetTransformer 数据集转换器
type DatasetTransformer[Input, Output any] struct {
	loader    DatasetLoader[Input, Output]
	transform func(*core.TestCase[Input, Output]) *core.TestCase[Input, Output]
}

// NewDatasetTransformer 创建数据集转换器
func NewDatasetTransformer[Input, Output any](
	loader DatasetLoader[Input, Output],
	transform func(*core.TestCase[Input, Output]) *core.TestCase[Input, Output],
) *DatasetTransformer[Input, Output] {
	return &DatasetTransformer[Input, Output]{
		loader:    loader,
		transform: transform,
	}
}

// Load 加载并转换数据集
func (t *DatasetTransformer[Input, Output]) Load(ctx context.Context) (*core.TestSuite[Input, Output], error) {
	suite, err := t.loader.Load(ctx)
	if err != nil {
		return nil, err
	}

	for i, tc := range suite.TestCases {
		suite.TestCases[i] = t.transform(tc)
	}

	return suite, nil
}

// ============================================================================
// 数据集采样器
// ============================================================================

// DatasetSampler 数据集采样器
type DatasetSampler[Input, Output any] struct {
	loader     DatasetLoader[Input, Output]
	sampleSize int
	seed       int64
}

// NewDatasetSampler 创建数据集采样器
func NewDatasetSampler[Input, Output any](loader DatasetLoader[Input, Output], sampleSize int, seed int64) *DatasetSampler[Input, Output] {
	return &DatasetSampler[Input, Output]{
		loader:     loader,
		sampleSize: sampleSize,
		seed:       seed,
	}
}

// Load 加载并采样数据集
func (s *DatasetSampler[Input, Output]) Load(ctx context.Context) (*core.TestSuite[Input, Output], error) {
	suite, err := s.loader.Load(ctx)
	if err != nil {
		return nil, err
	}

	if len(suite.TestCases) <= s.sampleSize {
		return suite, nil
	}

	// 简单随机采样（可以改进为更复杂的采样策略）
	sampledSuite := core.NewTestSuite[Input, Output](suite.Name + "_sampled")
	
	// 使用简单的步长采样
	step := len(suite.TestCases) / s.sampleSize
	for i := 0; i < s.sampleSize && i*step < len(suite.TestCases); i++ {
		sampledSuite.AddTestCase(suite.TestCases[i*step])
	}

	return sampledSuite, nil
}

// ============================================================================
// 数据集过滤器
// ============================================================================

// DatasetFilter 数据集过滤器
type DatasetFilter[Input, Output any] struct {
	loader    DatasetLoader[Input, Output]
	predicate func(*core.TestCase[Input, Output]) bool
}

// NewDatasetFilter 创建数据集过滤器
func NewDatasetFilter[Input, Output any](
	loader DatasetLoader[Input, Output],
	predicate func(*core.TestCase[Input, Output]) bool,
) *DatasetFilter[Input, Output] {
	return &DatasetFilter[Input, Output]{
		loader:    loader,
		predicate: predicate,
	}
}

// Load 加载并过滤数据集
func (f *DatasetFilter[Input, Output]) Load(ctx context.Context) (*core.TestSuite[Input, Output], error) {
	suite, err := f.loader.Load(ctx)
	if err != nil {
		return nil, err
	}

	filteredSuite := core.NewTestSuite[Input, Output](suite.Name + "_filtered")

	for _, tc := range suite.TestCases {
		if f.predicate(tc) {
			filteredSuite.AddTestCase(tc)
		}
	}

	return filteredSuite, nil
}

