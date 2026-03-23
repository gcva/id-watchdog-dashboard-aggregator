package main

import (
	"id-watchdog-dashboard-aggregator/internal/client"
	"id-watchdog-dashboard-aggregator/internal/handler"
	"id-watchdog-dashboard-aggregator/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	c := client.NewDummyJSONClient()
	s := service.NewAggregatorService(c, c)
	h := handler.NewDashboardHandler(s)

	r := gin.Default()
	r.GET("/dashboard/:id", h.GetDashboardInfo)
	r.Run(":8080")
}
