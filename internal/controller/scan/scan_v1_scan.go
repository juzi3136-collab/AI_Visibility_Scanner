package scan

import (
	"context"

	"AI_Visibility_Scanner/api/scan/v1"
	"AI_Visibility_Scanner/internal/model"
)

func (c *ControllerV1) Scan(ctx context.Context, req *v1.ScanReq) (res *v1.ScanRes, err error) {
	// API DTO 转换成 workflow 层扫描请求。
	report, err := c.workflow.Scan(ctx, model.ScanRequest{
		WebsiteURL:  req.WebsiteURL,
		CompanyName: req.CompanyName,
		MaxPages:    req.MaxPages,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ScanRes{Report: report}, nil
}
