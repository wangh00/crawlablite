package pythonenv

import (
	"context"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"errors"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func Ready(ctx context.Context, id primitive.ObjectID) (*models.PythonEnvironmentV2, error) {
	e, err := service.NewModelServiceV2[models.PythonEnvironmentV2]().GetByIdContext(ctx, id)
	if err != nil {
		return nil, err
	}
	if e.Deleted || e.Status != "ready" {
		return nil, errors.New("所选Python环境未就绪，请先完成创建/安装并检查日志")
	}
	return e, nil
}
func ValidateBinding(ctx context.Context, s *models.SpiderV2) error {
	if s.PythonEnvironmentId.IsZero() {
		return nil
	}
	e, err := Ready(ctx, s.PythonEnvironmentId)
	if err != nil {
		return err
	}
	_, err = CommandArgs(s.Cmd, &models.PythonEnvironmentSnapshot{Id: e.Id, NodeId: e.NodeId, Name: e.Name})
	return err
}
