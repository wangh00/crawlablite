package service

import (
	"crawlablite.local/core/errors"
	"crawlablite.local/core/interfaces"
	models2 "crawlablite.local/core/models/models"
	"crawlablite.local/db/mongo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func convertTypeNode(d interface{}, err error) (res *models2.Node, err2 error) {
	if err != nil {
		return nil, err
	}
	res, ok := d.(*models2.Node)
	if !ok {
		return nil, errors.ErrorModelInvalidType
	}
	return res, nil
}

func (svc *Service) GetNodeById(id primitive.ObjectID) (res *models2.Node, err error) {
	d, err := svc.GetBaseService(interfaces.ModelIdNode).GetById(id)
	return convertTypeNode(d, err)
}

func (svc *Service) GetNode(query bson.M, opts *mongo.FindOptions) (res *models2.Node, err error) {
	d, err := svc.GetBaseService(interfaces.ModelIdNode).Get(query, opts)
	return convertTypeNode(d, err)
}

func (svc *Service) GetNodeList(query bson.M, opts *mongo.FindOptions) (res []models2.Node, err error) {
	l, err := svc.GetBaseService(interfaces.ModelIdNode).GetList(query, opts)
	for _, doc := range l.GetModels() {
		d := doc.(*models2.Node)
		res = append(res, *d)
	}
	return res, nil
}

func (svc *Service) GetNodeByKey(key string, opts *mongo.FindOptions) (res *models2.Node, err error) {
	query := bson.M{"key": key}
	return svc.GetNode(query, opts)
}
