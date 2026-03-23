package service

import (
	"context"
	"fmt"
	"id-watchdog-dashboard-aggregator/internal/model"
)

type userResult struct {
	user *model.User
	err  error
}

type todosResult struct {
	todos *model.TodosResponse
	err   error
}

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
	userCh := make(chan userResult, 1)
	todosCh := make(chan todosResult, 1)

	go func() {
		user, err := s.users.GetUser(ctx, id)
		userCh <- userResult{user, err}
	}()

	go func() {
		todos, err := s.todos.GetTodos(ctx, id)
		todosCh <- todosResult{todos, err}
	}()

	uRes := <-userCh
	if uRes.err != nil {
		return nil, fmt.Errorf("failed to fetch user: %w", uRes.err)
	}

	response := &model.AggregatedResponse{
		ID:       uRes.user.ID,
		FullName: uRes.user.FirstName + " " + uRes.user.LastName,
		Status:   calculateStatus(uRes.user.Age),
	}

	tRes := <-todosCh
	if tRes.err != nil {
		warning := "todos unavailable"
		response.ErrorWarning = &warning
		return response, nil
	}
	pendingTaskCount, nextUrgentTask := todoFilter(tRes.todos)
	response.PendingTaskCount = pendingTaskCount
	response.NextUrgentTask = nextUrgentTask

	return response, nil
}
