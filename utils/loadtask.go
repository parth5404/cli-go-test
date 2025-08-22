package utils

import (
	"encoding/json"
	"os"
)
var taskFile = "tasks.json"

type Task struct {
	Name string `json:"name"`
	Done bool   `json:"done"`
}

func LoadTasks() []Task {
	file, err := os.ReadFile(taskFile)
	if err != nil {
		return []Task{}
	}
	var tasks []Task
	_ = json.Unmarshal(file, &tasks)
	return tasks
}

func SaveTasks(tasks []Task) {
	data, _ := json.MarshalIndent(tasks, "", "  ")
	_ = os.WriteFile(taskFile, data, 0644)
}

func ClearAll(){
	data := []Task{}
	jsonData, _ := json.MarshalIndent(data, "", "  ")
	_ = os.WriteFile(taskFile, jsonData, 0644)
}