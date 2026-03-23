package model

type Todo struct {
	ID        int    `json:"id"`
	Todo      string `json:"todo"`
	Completed bool   `json:"completed"`
	UserID    int    `json:"userId"`
}

type TodosResponse struct {
	Todos []Todo `json:"todos"`
	Total int    `json:"total"`
}
