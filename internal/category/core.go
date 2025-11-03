// internal/category/core.go
package category

import (
	"sync"
	"time"
)

// Object 执行对象
type Object struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"`
	Data     map[string]interface{} `json:"data"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// Morphism 态射（处理单元）
type Morphism struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	SourceType  string                 `json:"source_type"`
	TargetType  string                 `json:"target_type"`
	Process     func(Object) Object    `json:"-"`
	Description string                 `json:"description"`
	Timeout     time.Duration          `json:"timeout"`
	Config      map[string]interface{} `json:"config,omitempty"`
}

// Composition 组合
type Composition struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Morphisms []Morphism `json:"morphisms"`
}

// ExecutionPipeline 执行管道
type ExecutionPipeline struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Composition Composition `json:"composition"`
	InputType   string      `json:"input_type"`
	OutputType  string      `json:"output_type"`
	CreatedAt   int64       `json:"created_at"`
}

// PipelineResult 管道执行结果
type PipelineResult struct {
	Success  bool           `json:"success"`
	Output   Object         `json:"output,omitempty"`
	Steps    []ExecutionStep `json:"steps,omitempty"`
	Duration time.Duration  `json:"duration"`
	Error    string         `json:"error,omitempty"`
}

// ExecutionStep 执行步骤
type ExecutionStep struct {
	MorphismID string        `json:"morphism_id"`
	Input      Object        `json:"input"`
	Output     Object        `json:"output"`
	Duration   time.Duration `json:"duration"`
	Error      string        `json:"error,omitempty"`
}

// CategorySystem 范畴系统
type CategorySystem struct {
	mu           sync.RWMutex
	morphisms    map[string]Morphism
	pipelines    map[string]ExecutionPipeline
	compositions map[string]Composition
}

func NewCategorySystem() *CategorySystem {
	system := &CategorySystem{
		morphisms:    make(map[string]Morphism),
		pipelines:    make(map[string]ExecutionPipeline),
		compositions: make(map[string]Composition),
	}
	system.registerBuiltinMorphisms()
	return system
}
