// internal/category/factory.go
package category

import (
	"fmt"
)

// PipelineFactory 管道工厂
type PipelineFactory struct {
	system *CategorySystem
}

func NewPipelineFactory(system *CategorySystem) *PipelineFactory {
	return &PipelineFactory{system: system}
}

// CreateDynamicPipeline 动态创建管道
func (pf *PipelineFactory) CreateDynamicPipeline(name string, morphismNames []string) (ExecutionPipeline, error) {
	var morphisms []Morphism
	
	for _, morphismName := range morphismNames {
		morphism, exists := pf.system.GetMorphism(morphismName)
		if !exists {
			return ExecutionPipeline{}, fmt.Errorf("态射不存在: %s", morphismName)
		}
		morphisms = append(morphisms, morphism)
	}
	
	if len(morphisms) == 0 {
		return ExecutionPipeline{}, fmt.Errorf("至少需要一个态射")
	}
	
	composition := pf.system.Compose(name, morphisms...)
	pipeline := pf.system.CreatePipeline(name, "动态创建的管道", composition)
	
	return pipeline, nil
}
