package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"id-watchdog-dashboard-aggregator/internal/model"
	"io"
	"net/http"
	"time"
)

type DummyJSONClient struct {
	httpClient *http.Client
}

func NewDummyJSONClient() *DummyJSONClient {
	return &DummyJSONClient{
		httpClient: &http.Client{
			Timeout: 2 * time.Second,
		},
	}
}

func validateUserID(id int) error {
	if id < 1 || id > 8 {
		return ErrInvalidUserID
	}
	return nil
}

func (c *DummyJSONClient) GetUser(ctx context.Context, id int) (*model.User, error) {
	if err := validateUserID(id); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://dummyjson.com/users/%d", id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("%w", context.DeadlineExceeded)
		}
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var user model.User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (c *DummyJSONClient) GetTodos(ctx context.Context, id int) (*model.TodosResponse, error) {
	if err := validateUserID(id); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://dummyjson.com/todos/user/%d", id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("%w", context.DeadlineExceeded)
		}
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var todos model.TodosResponse
	if err := json.NewDecoder(resp.Body).Decode(&todos); err != nil {
		return nil, err
	}

	return &todos, nil
}
