package controllers

import (
	"context"
	"crawlablite.local/db/mongo"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"net"
	"net/http"
	"time"
)

func GetHealth(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	client, err := mongo.GetMongoClient(mongo.WithContext(ctx))
	if err == nil {
		err = client.Database("crawlablite").RunCommand(ctx, bson.M{"ping": 1}).Err()
	}
	if err == nil {
		var conn net.Conn
		conn, err = (&net.Dialer{Timeout: time.Second}).DialContext(ctx, "tcp", "127.0.0.1:9666")
		if conn != nil {
			conn.Close()
		}
	}
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
