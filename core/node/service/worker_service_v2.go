package service

import (
	"context"
	config2 "crawlablite.local/core/config"
	"crawlablite.local/core/grpc/client"
	"crawlablite.local/core/interfaces"
	client2 "crawlablite.local/core/models/client"
	"crawlablite.local/core/models/models"
	models2 "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/networkmount"
	nodeconfig "crawlablite.local/core/node/config"
	"crawlablite.local/core/nodeenv"
	"crawlablite.local/core/pythonenv"
	"crawlablite.local/core/task/handler"
	"crawlablite.local/core/utils"
	grpc "crawlablite.local/grpc"
	"crawlablite.local/trace"
	"encoding/json"
	"github.com/apex/log"
	"go.mongodb.org/mongo-driver/bson"
	"sync"
	"time"
)

type WorkerServiceV2 struct {
	// dependencies
	cfgSvc     interfaces.NodeConfigService
	client     *client.GrpcClientV2
	handlerSvc *handler.ServiceV2

	// settings
	cfgPath           string
	address           interfaces.Address
	heartbeatInterval time.Duration

	// internals
	n *models2.NodeV2
	s grpc.NodeService_SubscribeClient
}

func (svc *WorkerServiceV2) Init() (err error) {
	// do nothing
	return nil
}

func (svc *WorkerServiceV2) Start() {
	// start grpc client
	if err := svc.client.Start(); err != nil {
		panic(err)
	}

	// register to master
	svc.Register()
	// Verify the read-only shared root before accepting any crawler process.
	// Credentials and mount syscalls remain exclusively on this host's Master.
	mountCtx, cancelMount := context.WithTimeout(context.Background(), 10*time.Second)
	_ = networkmount.Default().Start(mountCtx)
	cancelMount()

	// start receiving stream messages
	go pythonenv.RunAgent(context.Background(), svc.GetConfigService().GetNodeKey())
	go nodeenv.RunAgent(context.Background(), svc.GetConfigService().GetNodeKey())
	go svc.Recv()

	// start sending heartbeat to master
	go svc.ReportStatus()

	// start handler
	go svc.handlerSvc.Start()

	// wait for quit signal
	svc.Wait()

	// stop
	svc.Stop()
}

func (svc *WorkerServiceV2) Wait() {
	utils.DefaultWait()
}

func (svc *WorkerServiceV2) Stop() {
	networkmount.Default().Close()
	_ = svc.client.Stop()
	log.Infof("worker[%s] service has stopped", svc.cfgSvc.GetNodeKey())
}

func (svc *WorkerServiceV2) Register() {
	ctx, cancel := svc.client.Context()
	defer cancel()
	_, err := svc.client.NodeClient.Register(ctx, &grpc.NodeServiceRegisterRequest{
		Key:        svc.cfgSvc.GetNodeKey(),
		Name:       svc.cfgSvc.GetNodeName(),
		IsMaster:   svc.cfgSvc.IsMaster(),
		AuthKey:    svc.cfgSvc.GetAuthKey(),
		MaxRunners: int32(svc.cfgSvc.GetMaxRunners()),
	})
	if err != nil {
		panic(err)
	}
	svc.n, err = client2.NewModelServiceV2[models2.NodeV2]().GetOne(bson.M{"key": svc.GetConfigService().GetNodeKey()}, nil)
	if err != nil {
		panic(err)
	}
	log.Infof("worker[%s] registered to master. id: %s", svc.GetConfigService().GetNodeKey(), svc.n.Id.Hex())
	return
}

func (svc *WorkerServiceV2) Recv() {
	msgCh := svc.client.GetMessageChannel()
	for {
		// return if client is closed
		if svc.client.IsClosed() {
			return
		}

		// receive message from channel
		msg := <-msgCh

		// handle message
		if err := svc.handleStreamMessage(msg); err != nil {
			continue
		}
	}
}

func (svc *WorkerServiceV2) handleStreamMessage(msg *grpc.StreamMessage) (err error) {
	log.Debugf("[WorkerServiceV2] handle msg: %v", msg)
	switch msg.Code {
	case grpc.StreamMessageCode_PING:
		_, err := svc.client.NodeClient.SendHeartbeat(context.Background(), &grpc.NodeServiceSendHeartbeatRequest{
			Key: svc.cfgSvc.GetNodeKey(),
		})
		if err != nil {
			return trace.TraceError(err)
		}
	case grpc.StreamMessageCode_RUN_TASK:
		var t models.Task
		if err := json.Unmarshal(msg.Data, &t); err != nil {
			return trace.TraceError(err)
		}
		if err := svc.handlerSvc.Run(t.Id); err != nil {
			return trace.TraceError(err)
		}
	case grpc.StreamMessageCode_CANCEL_TASK:
		var t models.Task
		if err := json.Unmarshal(msg.Data, &t); err != nil {
			return trace.TraceError(err)
		}
		if err := svc.handlerSvc.Cancel(t.Id); err != nil {
			return trace.TraceError(err)
		}
	}

	return nil
}

func (svc *WorkerServiceV2) ReportStatus() {
	ticker := time.NewTicker(svc.heartbeatInterval)
	for {
		// return if client is closed
		if svc.client.IsClosed() {
			ticker.Stop()
			return
		}

		// report status
		svc.reportStatus()

		// sleep
		<-ticker.C
	}
}

func (svc *WorkerServiceV2) GetConfigService() (cfgSvc interfaces.NodeConfigService) {
	return svc.cfgSvc
}

func (svc *WorkerServiceV2) GetConfigPath() (path string) {
	return svc.cfgPath
}

func (svc *WorkerServiceV2) SetConfigPath(path string) {
	svc.cfgPath = path
}

func (svc *WorkerServiceV2) GetAddress() (address interfaces.Address) {
	return svc.address
}

func (svc *WorkerServiceV2) SetAddress(address interfaces.Address) {
	svc.address = address
}

func (svc *WorkerServiceV2) SetHeartbeatInterval(duration time.Duration) {
	svc.heartbeatInterval = duration
}

func (svc *WorkerServiceV2) reportStatus() {
	ctx, cancel := context.WithTimeout(context.Background(), svc.heartbeatInterval)
	defer cancel()
	_, err := svc.client.NodeClient.SendHeartbeat(ctx, &grpc.NodeServiceSendHeartbeatRequest{
		Key: svc.cfgSvc.GetNodeKey(),
	})
	if err != nil {
		trace.PrintError(err)
	}
}

var workerServiceV2 *WorkerServiceV2
var workerServiceV2Once = new(sync.Once)

func newWorkerServiceV2() (res *WorkerServiceV2, err error) {
	svc := &WorkerServiceV2{
		cfgPath:           config2.GetConfigPath(),
		heartbeatInterval: 15 * time.Second,
	}

	// dependency options
	var clientOpts []client.Option
	if svc.address != nil {
		clientOpts = append(clientOpts, client.WithAddress(svc.address))
	}

	// node config service
	svc.cfgSvc = nodeconfig.GetNodeConfigService()

	// grpc client
	svc.client = client.GetGrpcClientV2()

	// handler service
	svc.handlerSvc, err = handler.GetTaskHandlerServiceV2()
	if err != nil {
		return nil, err
	}

	// init
	err = svc.Init()
	if err != nil {
		return nil, err
	}

	return svc, nil
}

func GetWorkerServiceV2() (res *WorkerServiceV2, err error) {
	workerServiceV2Once.Do(func() {
		workerServiceV2, err = newWorkerServiceV2()
		if err != nil {
			log.Errorf("failed to get worker service: %v", err)
		}
	})
	return workerServiceV2, err
}
