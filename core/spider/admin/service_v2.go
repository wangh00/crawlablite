package admin

import (
	"context"
	config2 "crawlablite.local/core/config"
	"crawlablite.local/core/constants"
	"crawlablite.local/core/errors"
	"crawlablite.local/core/interfaces"
	models2 "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/node/config"
	"crawlablite.local/core/pythonenv"
	"crawlablite.local/core/task/scheduler"
	"crawlablite.local/trace"
	"fmt"
	log2 "github.com/apex/log"
	"github.com/robfig/cron/v3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"sync"
)

type ServiceV2 struct {
	// dependencies
	nodeCfgSvc   interfaces.NodeConfigService
	schedulerSvc *scheduler.ServiceV2
	cron         *cron.Cron
	syncLock     bool

	// settings
	cfgPath string
}

var (
	ErrPythonNodeUnavailable = fmt.Errorf("Python环境所属节点未在线或未启用")
	ErrPythonNodeMismatch    = fmt.Errorf("所选Python环境属于单个节点；请使用随机节点模式（自动绑定环境节点），或只指定该节点")
	ErrNoOnlineNode          = fmt.Errorf("no online enabled node selected")
	ErrSelectedNodeOffline   = fmt.Errorf("指定的节点未在线或未启用")
)

func (svc *ServiceV2) Schedule(id primitive.ObjectID, opts *interfaces.SpiderRunOptions) (taskIds []primitive.ObjectID, err error) {
	// spider
	s, err := service.NewModelServiceV2[models2.SpiderV2]().GetById(id)
	if err != nil {
		return nil, err
	}

	// assign tasks
	return svc.scheduleTasks(s, opts)
}

func (svc *ServiceV2) scheduleTasks(s *models2.SpiderV2, opts *interfaces.SpiderRunOptions) (taskIds []primitive.ObjectID, err error) {
	if opts.TimeoutSeconds < 0 || opts.TimeoutSeconds > 604800 {
		return nil, fmt.Errorf("timeout_seconds must be 0..604800")
	}
	// main task
	t := &models2.TaskV2{
		SpiderId:       s.Id,
		TimeoutSeconds: opts.TimeoutSeconds,
		Args:           opts.Args,
		UseArgs:        opts.UseArgs,
		Mode:           opts.Mode,
		NodeIds:        opts.NodeIds,
		Cmd:            opts.Cmd,
		Param:          opts.Param,
		ScheduleId:     opts.ScheduleId,
		Priority:       opts.Priority,
	}
	t.SetId(primitive.NewObjectID())

	// normalize
	if t.Mode == "" {
		t.Mode = s.Mode
	}
	if t.NodeIds == nil {
		t.NodeIds = s.NodeIds
	}
	if t.Cmd == "" {
		t.Cmd = s.Cmd
	}
	if t.Param == "" {
		t.Param = s.Param
	}
	if t.Priority == 0 {
		t.Priority = s.Priority
	}

	if t.Mode == "" {
		t.Mode = constants.RunTypeRandom
	}
	if t.Mode != constants.RunTypeRandom && t.Mode != constants.RunTypeAllNodes && t.Mode != constants.RunTypeSelectedNodes {
		return nil, errors.ErrorSpiderForbidden
	}
	normalized := *opts
	normalized.Mode, normalized.NodeIds = t.Mode, t.NodeIds
	nodeIds, err := svc.getNodeIds(&normalized)
	if err != nil {
		return nil, err
	}
	if t.Mode == constants.RunTypeRandom {
		nodeIds = []primitive.ObjectID{primitive.NilObjectID}
	}
	if !s.PythonEnvironmentId.IsZero() {
		env, e := pythonenv.Ready(context.Background(), s.PythonEnvironmentId)
		if e != nil {
			return nil, e
		}
		n, e := service.NewModelServiceV2[models2.NodeV2]().GetById(env.NodeId)
		if e != nil {
			return nil, e
		}
		if !n.Active || !n.Enabled || n.Status != constants.NodeStatusOnline || n.PythonRuntime == nil {
			return nil, ErrPythonNodeUnavailable
		}
		if t.Mode != constants.RunTypeRandom && (len(nodeIds) != 1 || nodeIds[0] != env.NodeId) {
			return nil, ErrPythonNodeMismatch
		}
		nodeIds = []primitive.ObjectID{env.NodeId}
	}
	if len(nodeIds) == 0 {
		return nil, ErrNoOnlineNode
	}
	for _, child := range buildNodeTasks(t, nodeIds) {
		t2, err := svc.schedulerSvc.Enqueue(child, opts.UserId)
		if err != nil {
			return taskIds, err
		}
		taskIds = append(taskIds, t2.Id)
	}
	return taskIds, nil
}

func (svc *ServiceV2) getNodeIds(opts *interfaces.SpiderRunOptions) (nodeIds []primitive.ObjectID, err error) {
	if opts.Mode == constants.RunTypeAllNodes {
		query := bson.M{
			"active":  true,
			"enabled": true,
			"status":  constants.NodeStatusOnline,
		}
		nodes, err := service.NewModelServiceV2[models2.NodeV2]().GetMany(query, nil)
		if err != nil {
			return nil, err
		}
		for _, node := range nodes {
			nodeIds = append(nodeIds, node.Id)
		}
	} else if opts.Mode == constants.RunTypeSelectedNodes {
		seen := make(map[primitive.ObjectID]bool)
		for _, id := range opts.NodeIds {
			if seen[id] {
				continue
			}
			n, err := service.NewModelServiceV2[models2.NodeV2]().GetById(id)
			if err != nil {
				return nil, err
			}
			if !n.Active || !n.Enabled || n.Status != constants.NodeStatusOnline {
				return nil, fmt.Errorf("%w：%s", ErrSelectedNodeOffline, id.Hex())
			}
			seen[id] = true
			nodeIds = append(nodeIds, id)
		}
	}
	return nodeIds, nil
}

func (svc *ServiceV2) isMultiTask(opts *interfaces.SpiderRunOptions) (res bool) {
	if opts.Mode == constants.RunTypeAllNodes {
		query := bson.M{
			"active":  true,
			"enabled": true,
			"status":  constants.NodeStatusOnline,
		}
		nodes, err := service.NewModelServiceV2[models2.NodeV2]().GetMany(query, nil)
		if err != nil {
			trace.PrintError(err)
			return false
		}
		return len(nodes) > 1
	} else if opts.Mode == constants.RunTypeRandom {
		return false
	} else if opts.Mode == constants.RunTypeSelectedNodes {
		return len(opts.NodeIds) > 1
	} else {
		return false
	}
}

func newSpiderAdminServiceV2() (svc2 *ServiceV2, err error) {
	svc := &ServiceV2{
		nodeCfgSvc: config.GetNodeConfigService(),
		cfgPath:    config2.GetConfigPath(),
	}
	svc.schedulerSvc, err = scheduler.GetTaskSchedulerServiceV2()
	if err != nil {
		return nil, err
	}

	// cron
	svc.cron = cron.New()

	// validate node type
	if !svc.nodeCfgSvc.IsMaster() {
		return nil, trace.TraceError(errors.ErrorSpiderForbidden)
	}

	return svc, nil
}

var svcV2 *ServiceV2
var svcV2Once = new(sync.Once)

func GetSpiderAdminServiceV2() (svc2 *ServiceV2, err error) {
	if svcV2 != nil {
		return svcV2, nil
	}
	svcV2Once.Do(func() {
		svcV2, err = newSpiderAdminServiceV2()
		if err != nil {
			log2.Errorf("[GetSpiderAdminServiceV2] error: %v", err)
		}
	})
	if err != nil {
		return nil, err
	}
	return svcV2, nil
}

// Create independent task records; a selected node list must not collapse to its first item.
func buildNodeTasks(template *models2.TaskV2, nodeIds []primitive.ObjectID) []*models2.TaskV2 {
	result := make([]*models2.TaskV2, 0, len(nodeIds))
	for _, nodeId := range nodeIds {
		child := *template
		child.SetId(primitive.NewObjectID())
		child.NodeId = nodeId
		result = append(result, &child)
	}
	return result
}
