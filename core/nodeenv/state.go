package nodeenv

import (
	"context"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"errors"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func Active(ctx context.Context, spider primitive.ObjectID) (bool, error) {
	n, e := service.NewModelServiceV2[models.NodeDependencyJobV2]().Count(bson.M{"spider_id": spider, "status": bson.M{"$in": []string{"queued", "running"}}})
	return n > 0, e
}
func CheckDispatch(ctx context.Context, spider, node primitive.ObjectID) error {
	if busy, e := Active(ctx, spider); e != nil {
		return e
	} else if busy {
		return errors.New("该爬虫正在安装npm依赖，完成后再运行")
	}
	n, e := service.NewModelServiceV2[models.NodeDependencyV2]().Count(bson.M{"spider_id": spider, "node_id": node, "status": "error"})
	if e != nil {
		return e
	}
	if n > 0 {
		return errors.New("该节点的项目npm依赖需处理，请在项目依赖页重试安装")
	}
	return nil
}
