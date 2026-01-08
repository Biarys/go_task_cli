package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
	"strconv"
)

type Task struct {
	ID          int
	Description string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func addTask(tasks *[]Task, add string) int {
	id := 1
	if len(*tasks) > 0 {
		id = (*tasks)[len(*tasks)-1].ID + 1
	} 
	*tasks = append(*tasks, Task{
		ID:          id,
		Description: add,
		Status:      "not started",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	})
	return id
}

func updateTask(tasks *[]Task, update int, newDescription string) {
	for i, task := range *tasks {
		if task.ID == update {
			(*tasks)[i].Description = newDescription
		}
	}
}

func deleteTask(tasks *[]Task, delete int) []Task {
	copied := []Task{}
	if len(*tasks) > 0 {
		for i, task := range *tasks {
			if task.ID != delete {
				copied = append(copied, (*tasks)[i])
			}
		}
	} else {
		fmt.Println("List is empty")
	}
	return copied
}

func markInProgress(tasks *[]Task, id int) {
	for i, task := range *tasks {
		if task.ID == id {
			(*tasks)[i].Status = "pending"
		}
	}
}

func markCompleted(tasks *[]Task, id int) {
	for i, task := range *tasks {
		if task.ID == id {
			(*tasks)[i].Status = "completed"
		}
	}
}

func listTasks(tasks *[]Task, filter string) {
	if filter != "" {
		for _, task := range *tasks {
			if task.Status == filter {
				fmt.Printf("ID: %d, Description: %s, Status: %s\n", task.ID, task.Description, task.Status)
			}
		}
	} else {
		for _, task := range *tasks {
			fmt.Printf("ID: %d, Description: %s, Status: %s\n", task.ID, task.Description, task.Status)
		}
	}
}

func main() {
	args := os.Args[1:]

	var tasks []Task

	path := "tasks.json"
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0644)
	if errors.Is(err, os.ErrNotExist) {
		file, err = os.Create(path)
		if err != nil {
			fmt.Printf("Fatal error occured while creating the file: %s\n", path)
			fmt.Println(err)
			return
		}
	} 
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		fmt.Println("Error reading json:", err)
	}
	json.Unmarshal(data, &tasks)

	switch args[0] {
	case "add":
		id := addTask(&tasks, args[1])
		fmt.Println("Task added successfully. ID: ", id)
	case "update":
		i, err := strconv.Atoi(args[1])
		if err != nil {
			fmt.Println("Invalid ID:", err)
			return
		}
		updateTask(&tasks, i, args[2])
	case "delete":
		i, err := strconv.Atoi(args[1])
		if err != nil {
			fmt.Println("Invalid ID:", err)
			return
		}
		tasks = deleteTask(&tasks, i)
	case "mark-in-progress":
		i, err := strconv.Atoi(args[1])
		if err != nil {
			fmt.Println("Invalid ID:", err)
			return
		}
		markInProgress(&tasks, i)
	case "mark-done":
		i, err := strconv.Atoi(args[1])
		if err != nil {
			fmt.Println("Invalid ID:", err)
			return
		}
		markCompleted(&tasks, i)
	case "list":
		if len(args) > 1 {
			listTasks(&tasks, args[1])
		} else {
			listTasks(&tasks, "")
		}
	default:
		fmt.Println("Unknown command")
	} 

	tasksJson, _ := json.MarshalIndent(tasks, "", "\t")
	os.WriteFile("tasks.json", tasksJson, 0644)

}
