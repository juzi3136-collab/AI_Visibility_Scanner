package scan

import (
	"context"

	"AI_Visibility_Scanner/api/scan/v1"
)

type IScanV1 interface {
	// Scan 返回完整 AI 可见性扫描报告。
	Scan(ctx context.Context, req *v1.ScanReq) (res *v1.ScanRes, err error)
}
