package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// parseID converts /:id into an integer and returns 400 for non-integer ID
func parseID(c *gin.Context) (int, error) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		// Ex: /topics/abc
		respondError(c, http.StatusBadRequest, CodeInvalidID, "ID given is not a valid integer")
		return 0, err
	}
	return id, nil
}
