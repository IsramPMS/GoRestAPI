package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"restapi/todo"
	"time"

	"github.com/gorilla/mux"
)

type HttpHandlers struct {
	todoList *todo.List
}

// Иследовать
func NewHttpHandlers(todoList *todo.List) *HttpHandlers {
	return &HttpHandlers{
		todoList: todoList,
	}
}

/*
------------------------------------------------------------
pattern: /tasks
method:  POST
info: 	 JSON in HTTP request body

succeed:

	-status code:	201 Created
	-response body: JSON reprensent created task

failed:

	-status code:	400->
	-response body: JSON with error + time
*/
func (h *HttpHandlers) HandlerCreateTask(w http.ResponseWriter, r *http.Request) {
	var taskDTO TaskDTO
	if err := json.NewDecoder(r.Body).Decode(&taskDTO); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	if err := taskDTO.ValidateForCreate(); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	todoTask := todo.NewTask(taskDTO.Title, taskDTO.Description)
	if err := h.todoList.AddTask(todoTask); err != nil {

		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		if errors.Is(err, todo.ErrTaskAlreadyExists) {
			http.Error(w, errDTO.ToString(), http.StatusConflict)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}

		return
	}

	b, err := json.MarshalIndent(todoTask, "", "	")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Failed to write http response: ", err)
	}

}

/*
-----------------------------------------------------------
patterns:	/tasks/{title}
method:	  	GET
info:		pattern

scceed:

	-status code:	200 Ok
	-response body:	JSON represented found task

failed:

	-status code:	400->
	-response body: JSON with error + time
*/
func (h *HttpHandlers) HandlerGetTask(w http.ResponseWriter, r *http.Request) {
	title := mux.Vars(r)["title"]

	task, err := h.todoList.GetTask(title)
	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		if errors.Is(err, todo.ErrTaskNotFound) {
			http.Error(w, errDTO.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}
		return
	}

	b, err := json.MarshalIndent(task, "", "	")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response :", err)
		return
	}
}

/*
------------------------------------------------------------
pattern:	/tasks
method:		GET
Info:		pattern

succeed:

	-status code: 	200 Ok
	-response body: JSON represent all tasks

failed:

	-status code:	400->
	-response body:	JSON with error + time
*/
func (h *HttpHandlers) HandlerGetAllTasks(w http.ResponseWriter, r *http.Request) {
	tasks := h.todoList.ListTasks()
	b, err := json.MarshalIndent(tasks, "", "	")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response :", err)
		return
	}
}

/*
------------------------------------------------------------
pattern:	/tasks?completed=true
method:		GET
Info:		query params

succeed:

	-status code:	200 Ok
	-response body:	JSON represented all uncompleted tasks

failed:

	-status code:	400->
	-response body:	JSON with error + time
*/
func (h *HttpHandlers) HandlerAllUncompletedTasks(w http.ResponseWriter, r *http.Request) {
	notCompletedTasks := h.todoList.ListNotCompletedTasks()
	b, err := json.MarshalIndent(notCompletedTasks, "", "	")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response :", err)
		return
	}
}

/*
---------------------------------------------------------------
pattern:	/tasks/{title}
method: 	PATCH
Info: 		pattern + JSON in request body

succeed:

	-status code:	200 Ok
	-response body:	JSON represened changed task

failed:

	-status code:	400->
	-response body:	JSON with error + time
*/
func (h *HttpHandlers) HandleCompleteTask(w http.ResponseWriter, r *http.Request) {
	var completeDto CompleteTasksDTO
	if err := json.NewDecoder(r.Body).Decode(&completeDto); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	title := mux.Vars(r)["title"]

	if completeDto.Complet {
		//Это можно в одну функцию
		if err := h.todoList.CompleteTask(title); err != nil {
			errDto := ErrorDTO{
				Message: err.Error(),
				Time:    time.Now(),
			}

			if errors.Is(err, todo.ErrTaskNotFound) {
				http.Error(w, errDto.ToString(), http.StatusNotFound)
			} else {
				http.Error(w, errDto.ToString(), http.StatusInternalServerError)
			}

			return
		}
	} else {
		if err := h.todoList.UncompleteTask(title); err != nil {
			errDto := ErrorDTO{
				Message: err.Error(),
				Time:    time.Now(),
			}

			if errors.Is(err, todo.ErrTaskNotFound) {
				http.Error(w, errDto.ToString(), http.StatusNotFound)
			} else {
				http.Error(w, errDto.ToString(), http.StatusInternalServerError)
			}

			return
		}
	}

}

/*
---------------------------------------------------------------
pattern:	/tasks/{title}
method: 	DELETE
Info: 		pattern

succeed:

	-status code:	204 No Content
	-response body:	"" - nothing

failed:

	-status code:	400->
	-response body:	JSON with error + time
*/
func (h *HttpHandlers) HandleDeleteTask(w http.ResponseWriter, r *http.Request) {
	title := mux.Vars(r)["title"]

	if err := h.todoList.DeleteTask(title); err != nil {
		errDto := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		if errors.Is(err, todo.ErrTaskNotFound) {
			http.Error(w, errDto.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errDto.ToString(), http.StatusInternalServerError)
		}

		return
	}

}
