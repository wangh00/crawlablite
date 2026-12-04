package controllers

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/schedule"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetScheduleCronPreview(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	HandleSuccessWithData(c, schedule.PreviewCron(c.Query("cron"), time.Now(), time.Local))
}

func GetScheduleTriggers(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		accessError(c, err)
		return
	}
	plan, err := service.NewModelServiceV2[models.ScheduleV2]().GetByIdContext(c.Request.Context(), id)
	if err != nil {
		accessError(c, err)
		return
	}
	// Bind the ledger to the currently authorized spider as well as the plan.
	// Reassigning a plan does not expose the previous spider's task IDs.
	if !tokenAllowsSpider(c, plan.SpiderId) {
		accessError(c, tokenScopeError())
		return
	}
	if _, err = requireSpiderManager(c, plan.SpiderId); err != nil {
		accessError(c, err)
		return
	}
	rows, err := schedule.ListTriggers(c.Request.Context(), plan.Id, plan.SpiderId)
	if err != nil {
		HandleErrorNoPrint(http.StatusServiceUnavailable, c, errors.New("暂时读取不到触发记录，请稍后重试"))
		return
	}
	next := schedule.NextRun{State: "waiting", Zone: time.Local.String()}
	if !plan.Enabled {
		next.State = "disabled"
	} else if svc, err := schedule.GetScheduleServiceV2(); err == nil {
		next = svc.NextFor(*plan)
	}
	HandleSuccessWithData(c, gin.H{"next_run": next, "triggers": rows})
}

func PostSchedule(c *gin.Context) {
	saveSchedule(c, true)
}

func PutScheduleById(c *gin.Context) {
	saveSchedule(c, false)
}

func PatchSchedules(c *gin.Context) {
	var body struct {
		IDs    []primitive.ObjectID `json:"ids"`
		Update schedule.PlanChanges `json:"update"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		HandleErrorNoPrint(http.StatusBadRequest, c, errors.New("定时任务参数不正确"))
		return
	}
	if id := body.Update.SpiderID; id != nil {
		if !tokenAllowsSpider(c, *id) {
			accessError(c, tokenScopeError())
			return
		}
		if _, err := requireSpiderManager(c, *id); err != nil {
			accessError(c, err)
			return
		}
	}
	svc, err := schedule.GetScheduleServiceV2()
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	updated, err := svc.Patch(c.Request.Context(), body.IDs, body.Update, GetUserFromContextV2(c).Id)
	if err != nil {
		if updated > 0 {
			HandleErrorNoPrint(http.StatusConflict, c, fmt.Errorf("已保存 %d 项，其余未获确认。请刷新列表核对后再操作", updated))
		} else {
			handleScheduleError(c, err)
		}
		return
	}
	HandleSuccessWithData(c, gin.H{"updated": updated})
}

func saveSchedule(c *gin.Context, create bool) {
	var plan models.ScheduleV2
	if err := c.ShouldBindJSON(&plan); err != nil {
		HandleErrorNoPrint(http.StatusBadRequest, c, errors.New("定时任务参数不正确"))
		return
	}
	if !create {
		id, err := primitive.ObjectIDFromHex(c.Param("id"))
		if err != nil || id != plan.Id {
			HandleErrorNoPrint(http.StatusBadRequest, c, errors.New("定时任务标识不正确"))
			return
		}
	}
	svc, err := schedule.GetScheduleServiceV2()
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	saved, err := svc.Save(c.Request.Context(), plan, GetUserFromContextV2(c).Id, create)
	if err != nil {
		handleScheduleError(c, err)
		return
	}
	HandleSuccessWithData(c, saved)
}

func PostScheduleEnable(c *gin.Context)  { setScheduleEnabled(c, true) }
func PostScheduleDisable(c *gin.Context) { setScheduleEnabled(c, false) }

func setScheduleEnabled(c *gin.Context, enabled bool) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		accessError(c, err)
		return
	}
	svc, err := schedule.GetScheduleServiceV2()
	if err == nil {
		err = svc.SetEnabled(c.Request.Context(), id, GetUserFromContextV2(c).Id, enabled)
	}
	if err != nil {
		handleScheduleError(c, err)
		return
	}
	HandleSuccess(c)
}

func handleScheduleError(c *gin.Context, err error) {
	if errors.Is(err, schedule.ErrInvalidCron) || errors.Is(err, schedule.ErrInvalidSchedule) {
		HandleErrorNoPrint(http.StatusBadRequest, c, err)
		return
	}
	accessError(c, err)
}
