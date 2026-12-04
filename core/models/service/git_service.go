package service

import (
	"crawlablite.local/core/errors"
	"crawlablite.local/core/interfaces"
	models2 "crawlablite.local/core/models/models"
	"crawlablite.local/db/mongo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func convertTypeGit(d interface{}, err error) (res *models2.Git, err2 error) {
	if err != nil {
		return nil, err
	}
	res, ok := d.(*models2.Git)
	if !ok {
		return nil, errors.ErrorModelInvalidType
	}
	return res, nil
}

func (svc *Service) GetGitById(id primitive.ObjectID) (res *models2.Git, err error) {
	d, err := svc.GetBaseService(interfaces.ModelIdGit).GetById(id)
	return convertTypeGit(d, err)
}

func (svc *Service) GetGit(query bson.M, opts *mongo.FindOptions) (res *models2.Git, err error) {
	d, err := svc.GetBaseService(interfaces.ModelIdGit).Get(query, opts)
	return convertTypeGit(d, err)
}

func (svc *Service) GetGitList(query bson.M, opts *mongo.FindOptions) (res []models2.Git, err error) {
	l, err := svc.GetBaseService(interfaces.ModelIdGit).GetList(query, opts)
	if l == nil {
		return nil, nil
	}
	for _, doc := range l.GetModels() {
		d := doc.(*models2.Git)
		res = append(res, *d)
	}
	return res, nil
}
