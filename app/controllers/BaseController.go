package controllers

import (
	"github.com/gin-gonic/gin"
)

// BaseController defines the base structure for all controllers in the application
type BaseController struct {
	Context *gin.Context
}
