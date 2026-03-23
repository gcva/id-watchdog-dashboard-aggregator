package service

import (
	"context"
	"errors"
	"testing"

	"id-watchdog-dashboard-aggregator/internal/model"

	"github.com/stretchr/testify/assert"
)

// --- Mocks ---

type mockUserClient struct {
	user *model.User
	err  error
}

func (m *mockUserClient) GetUser(_ context.Context, _ int) (*model.User, error) {
	return m.user, m.err
}

type mockTodoClient struct {
	todos *model.TodosResponse
	err   error
}

func (m *mockTodoClient) GetTodos(_ context.Context, _ int) (*model.TodosResponse, error) {
	return m.todos, m.err
}

// --- calculateStatus ---

func TestCalculateStatus(t *testing.T) {
	tests := []struct {
		age      int
		expected string
	}{
		{age: 51, expected: "Veteran"},
		{age: 100, expected: "Veteran"},
		{age: 50, expected: "Rookie"},
		{age: 30, expected: "Rookie"},
		{age: 0, expected: "Rookie"},
	}

	for _, tt := range tests {
		result := calculateStatus(tt.age)
		assert.Equal(t, tt.expected, result)
	}
}

// --- todoFilter ---

func TestTodoFilter_NoPendingTodos(t *testing.T) {
	todos := &model.TodosResponse{
		Todos: []model.Todo{
			{ID: 1, Todo: "Task 1", Completed: true},
			{ID: 2, Todo: "Task 2", Completed: true},
		},
	}
	count, next := todoFilter(todos)
	assert.Equal(t, 0, count)
	assert.Nil(t, next)
}

func TestTodoFilter_AllPending(t *testing.T) {
	todos := &model.TodosResponse{
		Todos: []model.Todo{
			{ID: 1, Todo: "Task 1", Completed: false},
			{ID: 2, Todo: "Task 2", Completed: false},
		},
	}
	count, next := todoFilter(todos)
	assert.Equal(t, 2, count)
	assert.Equal(t, "Task 1", *next)
}

func TestTodoFilter_MixedTodos(t *testing.T) {
	todos := &model.TodosResponse{
		Todos: []model.Todo{
			{ID: 1, Todo: "Task 1", Completed: true},
			{ID: 2, Todo: "Task 2", Completed: false},
			{ID: 3, Todo: "Task 3", Completed: false},
		},
	}
	count, next := todoFilter(todos)
	assert.Equal(t, 2, count)
	assert.Equal(t, "Task 2", *next)
}

func TestTodoFilter_EmptyList(t *testing.T) {
	todos := &model.TodosResponse{Todos: []model.Todo{}}
	count, next := todoFilter(todos)
	assert.Equal(t, 0, count)
	assert.Nil(t, next)
}

// --- GetAggregatedResponse ---

func TestGetAggregatedResponse_Success(t *testing.T) {
	userClient := &mockUserClient{
		user: &model.User{ID: 1, FirstName: "Terry", LastName: "Medhurst", Age: 26},
	}
	todoClient := &mockTodoClient{
		todos: &model.TodosResponse{
			Todos: []model.Todo{
				{ID: 1, Todo: "Do something", Completed: false},
				{ID: 2, Todo: "Done task", Completed: true},
			},
		},
	}

	svc := NewAggregatorService(userClient, todoClient)
	resp, err := svc.GetAggregatedResponse(context.Background(), 1)

	assert.NoError(t, err)
	assert.Equal(t, 1, resp.ID)
	assert.Equal(t, "Terry Medhurst", resp.FullName)
	assert.Equal(t, "Rookie", resp.Status)
	assert.Equal(t, 1, resp.PendingTaskCount)
	assert.Equal(t, "Do something", *resp.NextUrgentTask)
	assert.Nil(t, resp.ErrorWarning)
}

func TestGetAggregatedResponse_VeteranStatus(t *testing.T) {
	userClient := &mockUserClient{
		user: &model.User{ID: 2, FirstName: "John", LastName: "Doe", Age: 55},
	}
	todoClient := &mockTodoClient{
		todos: &model.TodosResponse{Todos: []model.Todo{}},
	}

	svc := NewAggregatorService(userClient, todoClient)
	resp, err := svc.GetAggregatedResponse(context.Background(), 2)

	assert.NoError(t, err)
	assert.Equal(t, "Veteran", resp.Status)
}

func TestGetAggregatedResponse_UserFetchFails(t *testing.T) {
	userClient := &mockUserClient{err: errors.New("network error")}
	todoClient := &mockTodoClient{}

	svc := NewAggregatorService(userClient, todoClient)
	resp, err := svc.GetAggregatedResponse(context.Background(), 1)

	assert.Nil(t, resp)
	assert.ErrorContains(t, err, "failed to fetch user")
}

func TestGetAggregatedResponse_TodosFetchFails(t *testing.T) {
	userClient := &mockUserClient{
		user: &model.User{ID: 1, FirstName: "Terry", LastName: "Medhurst", Age: 26},
	}
	todoClient := &mockTodoClient{err: errors.New("todos unavailable")}

	svc := NewAggregatorService(userClient, todoClient)
	resp, err := svc.GetAggregatedResponse(context.Background(), 1)

	assert.NoError(t, err)
	assert.Equal(t, "Terry Medhurst", resp.FullName)
	assert.NotNil(t, resp.ErrorWarning)
	assert.Equal(t, "todos unavailable", *resp.ErrorWarning)
	assert.Equal(t, 0, resp.PendingTaskCount)
	assert.Nil(t, resp.NextUrgentTask)
}
