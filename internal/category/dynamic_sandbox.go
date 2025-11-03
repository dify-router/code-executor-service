// internal/category/dynamic_sandbox.go
package category

import "time"

// DynamicSandboxMorphism 动态沙箱态射管理器
type DynamicSandboxMorphism struct {
	system *SandboxCategorySystem
}

func NewDynamicSandboxMorphism(system *SandboxCategorySystem) *DynamicSandboxMorphism {
	return &DynamicSandboxMorphism{
		system: system,
	}
}

// CreateDynamicMorphism 动态创建沙箱态射
func (dsm *DynamicSandboxMorphism) CreateDynamicMorphism(req *DynamicMorphismRequest) (*Morphism, error) {
	config := SandboxMorphismConfig{
		ID:          "sandbox_" + req.ID,
		Name:        req.Name,
		Code:        req.Code,
		SourceType:  req.SourceType,
		TargetType:  req.TargetType,
		Description: req.Description,
		Timeout:     time.Duration(req.Timeout) * time.Second,
		Executor:    dsm.system.executor,
	}

	morphism := CreateSandboxMorphism(config)
	
	if err := dsm.system.RegisterMorphism(morphism); err != nil {
		return nil, err
	}

	return &morphism, nil
}

// DynamicMorphismRequest 动态态射请求
type DynamicMorphismRequest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	SourceType  string `json:"source_type"`
	TargetType  string `json:"target_type"`
	Description string `json:"description"`
	Timeout     int    `json:"timeout"` // 秒
}
