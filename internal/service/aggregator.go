package service

import (
	"context"
	"fmt"
	"id-watchdog-dashboard-aggregator/internal/model"
)

type UserGet interface {
	GetUser(ctx context.Context, id int) (*model.User, error)
}

type TodoGet interface {
	GetTodos(ctx context.Context, id int) (*model.TodosResponse, error)
}

type AggregatorService struct {
	users UserGet
	todos TodoGet
}

func NewAggregatorService(users UserGet, todos TodoGet) *AggregatorService {
	return &AggregatorService{users: users, todos: todos}
}

func calculateStatus(age int) string {
	if age > 50 {
		return "Veteran"
	}
	return "Rookie"
}

func todoFilter(todos *model.TodosResponse) (int, *string) {
	var pendingTodo []model.Todo
	for _, t := range todos.Todos {
		if !t.Completed {
			pendingTodo = append(pendingTodo, t)
		}
	}

	if len(pendingTodo) == 0 {
		return 0, nil
	}
	return len(pendingTodo), &pendingTodo[0].Todo
}

func (s *AggregatorService) GetAggregatedResponse(ctx context.Context, id int) (*model.AggregatedResponse, error) {
	user, err := s.users.GetUser(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user: %w", err)
	}

	response := &model.AggregatedResponse{
		ID:       user.ID,
		FullName: user.FirstName + " " + user.LastName,
		Status:   calculateStatus(user.Age),
	}

	todos, err := s.todos.GetTodos(ctx, id)
	if err != nil {
		warning := "todos unavailable"
		response.ErrorWarning = &warning
		return response, nil
	}
	pendingTaskCount, nextUrgentTask := todoFilter(todos)
	response.PendingTaskCount = pendingTaskCount
	response.NextUrgentTask = nextUrgentTask

	return response, nil
}
