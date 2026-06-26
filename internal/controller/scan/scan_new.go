package scan

import (
	"AI_Visibility_Scanner/internal/ai/workflow"
)

type ControllerV1 struct {
	workflow workflow.Scanner
}

func NewV1WithWorkflow(scanner workflow.Scanner) *ControllerV1 {
	return &ControllerV1{workflow: scanner}
}
