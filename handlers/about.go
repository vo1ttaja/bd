package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ShowAboutPage отображает страницу "Об авторе"
func ShowAboutPage(c *gin.Context) {
	c.HTML(http.StatusOK, "about.html", gin.H{
		"title": "Об авторе",
	})
}

