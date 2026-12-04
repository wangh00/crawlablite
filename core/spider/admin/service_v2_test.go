package admin

import (
	models "crawlablite.local/core/models/models/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"testing"
)

func TestBuildNodeTasks(t *testing.T) {
	nodeIds := []primitive.ObjectID{primitive.NewObjectID(), primitive.NewObjectID()}
	template := &models.TaskV2{Cmd: "python main.py", Args: []string{"--name", "中文 空格"}, UseArgs: true}
	tasks := buildNodeTasks(template, nodeIds)
	if len(tasks) != 2 {
		t.Fatal(tasks)
	}
	if tasks[0].Id == tasks[1].Id || tasks[0] == tasks[1] {
		t.Fatal("tasks share identity")
	}
	for i, task := range tasks {
		if task.NodeId != nodeIds[i] || !task.UseArgs || task.Args[1] != "中文 空格" {
			t.Fatal(task)
		}
	}
	if !template.Id.IsZero() || !template.NodeId.IsZero() {
		t.Fatal("template mutated")
	}
}
