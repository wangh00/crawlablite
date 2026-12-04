package controllers

import (
	"crawlablite.local/core/constants"
	"crawlablite.local/core/entity"
	"crawlablite.local/core/export"
	"crawlablite.local/core/interfaces"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
)

func PostExport(c *gin.Context) {
	exportType := c.Param("type")
	exportTarget := c.Query("target")
	exportFilter, _ := GetFilter(c)
	exportFilter, scopeErr := constrainMemberExport(c, exportTarget, exportFilter)
	if scopeErr != nil {
		accessError(c, scopeErr)
		return
	}

	var exportId string
	var err error
	switch exportType {
	case constants.ExportTypeCsv:
		exportId, err = export.GetCsvService().Export(exportType, exportTarget, exportFilter)
	case constants.ExportTypeJson:
		exportId, err = export.GetJsonService().Export(exportType, exportTarget, exportFilter)
	default:
		HandleErrorBadRequest(c, errors.New(fmt.Sprintf("invalid export type: %s", exportType)))
		return
	}
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	var created interfaces.Export
	if exportType == constants.ExportTypeCsv {
		created, _ = export.GetCsvService().GetExport(exportId)
	} else {
		created, _ = export.GetJsonService().GetExport(exportId)
	}
	if record, ok := created.(*entity.Export); ok {
		record.CreatedBy = GetUserFromContextV2(c).Id
	}
	HandleSuccessWithData(c, exportId)
}

func GetExport(c *gin.Context) {
	exportType := c.Param("type")
	exportId := c.Param("id")

	var exp interfaces.Export
	var err error
	switch exportType {
	case constants.ExportTypeCsv:
		exp, err = export.GetCsvService().GetExport(exportId)
	case constants.ExportTypeJson:
		exp, err = export.GetJsonService().GetExport(exportId)
	default:
		HandleErrorBadRequest(c, errors.New(fmt.Sprintf("invalid export type: %s", exportType)))
	}
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	if !canReadExport(c, exp) {
		return
	}
	HandleSuccessWithData(c, exp)
}

func GetExportDownload(c *gin.Context) {
	exportType := c.Param("type")
	exportId := c.Param("id")

	var exp interfaces.Export
	var err error
	switch exportType {
	case constants.ExportTypeCsv:
		exp, err = export.GetCsvService().GetExport(exportId)
	case constants.ExportTypeJson:
		exp, err = export.GetJsonService().GetExport(exportId)
	default:
		HandleErrorBadRequest(c, errors.New(fmt.Sprintf("invalid export type: %s", exportType)))
	}
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	if !canReadExport(c, exp) {
		return
	}
	switch exportType {
	case constants.ExportTypeCsv:
		c.Header("Content-Type", "text/csv")
	case constants.ExportTypeJson:
		c.Header("Content-Type", "text/plain")
	default:
		HandleErrorBadRequest(c, errors.New(fmt.Sprintf("invalid export type: %s", exportType)))
	}
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", exp.GetDownloadPath()))
	c.File(exp.GetDownloadPath())
}
