package scan

import (
	"AI_Visibility_Scanner/internal/ai/workflow"
)

type ControllerV1 struct {
	workflow workflow.Scanner // 注入的扫描 workflow
}

//func NewV1() scanapi.IScanV1 {
//	return &ControllerV1{
//		workflow: workflow.NewScanner(workflow.Options{}),
//	}
//}

func NewV1WithWorkflow(scanner workflow.Scanner) *ControllerV1 {
	// 方便 main 或测试注入不同配置的 workflow。
	return &ControllerV1{workflow: scanner}
}
