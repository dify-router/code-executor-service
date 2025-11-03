// internal/category/pipelines.go
package category

import (
	"context"
	"fmt"
	"time"
)

// RegisterMorphism 注册态射
func (cs *CategorySystem) RegisterMorphism(morphism Morphism) error {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	if _, exists := cs.morphisms[morphism.ID]; exists {
		return fmt.Errorf("态射已存在: %s", morphism.ID)
	}

	cs.morphisms[morphism.ID] = morphism
	return nil
}

// GetMorphism 获取态射
func (cs *CategorySystem) GetMorphism(id string) (Morphism, bool) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	morphism, exists := cs.morphisms[id]
	return morphism, exists
}

// GetAllMorphisms 获取所有态射
func (cs *CategorySystem) GetAllMorphisms() map[string]Morphism {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	result := make(map[string]Morphism)
	for k, v := range cs.morphisms {
		result[k] = v
	}
	return result
}

// Compose 组合态射
func (cs *CategorySystem) Compose(name string, morphisms ...Morphism) Composition {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	compositionID := fmt.Sprintf("composition_%s_%d", name, time.Now().UnixNano())
	comp := Composition{
		ID:        compositionID,
		Name:      name,
		Morphisms: morphisms,
	}

	cs.compositions[comp.ID] = comp
	return comp
}

// CreatePipeline 创建管道
func (cs *CategorySystem) CreatePipeline(name, description string, composition Composition) ExecutionPipeline {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	pipelineID := fmt.Sprintf("pipeline_%s_%d", name, time.Now().UnixNano())
	pipeline := ExecutionPipeline{
		ID:          pipelineID,
		Name:        name,
		Description: description,
		Composition: composition,
		InputType:   composition.Morphisms[0].SourceType,
		OutputType:  composition.Morphisms[len(composition.Morphisms)-1].TargetType,
		CreatedAt:   time.Now().Unix(),
	}

	cs.pipelines[pipeline.ID] = pipeline
	return pipeline
}

// GetPipeline 获取管道
func (cs *CategorySystem) GetPipeline(id string) (ExecutionPipeline, bool) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	pipeline, exists := cs.pipelines[id]
	return pipeline, exists
}

// 确保 GetAllPipelines 返回指针类型
func (cs *CategorySystem) GetAllPipelines() map[string]*ExecutionPipeline {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	result := make(map[string]*ExecutionPipeline)
	for k, v := range cs.pipelines {
		// 创建副本的指针
		pipelineCopy := v
		result[k] = &pipelineCopy
	}
	return result
}

// ExecutePipeline 执行管道
func (cs *CategorySystem) ExecutePipeline(ctx context.Context, pipelineID string, input Object) PipelineResult {
	startTime := time.Now()
	result := PipelineResult{
		Steps: []ExecutionStep{},
	}

	// 获取管道
	pipeline, exists := cs.GetPipeline(pipelineID)
	if !exists {
		result.Error = "管道不存在"
		result.Success = false
		return result
	}

	currentInput := input
	var steps []ExecutionStep

	// 顺序执行每个态射
	for i, morphism := range pipeline.Composition.Morphisms {
		stepStart := time.Now()
		
		step := ExecutionStep{
			MorphismID: morphism.ID,
			Input:      currentInput,
		}

		// 执行态射
		output := morphism.Process(currentInput)
		step.Output = output
		step.Duration = time.Since(stepStart)

		steps = append(steps, step)
		currentInput = output

		// 检查上下文是否被取消
		select {
		case <-ctx.Done():
			result.Error = "执行被取消"
			result.Success = false
			result.Steps = steps
			result.Duration = time.Since(startTime)
			return result
		default:
			// 继续执行
		}

		// 如果是最后一步，设置结果
		if i == len(pipeline.Composition.Morphisms)-1 {
			result.Output = output
			result.Success = true
		}
	}

	result.Steps = steps
	result.Duration = time.Since(startTime)
	return result
}
