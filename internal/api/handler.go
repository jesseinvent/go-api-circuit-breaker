package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jesseinvent/rpc-circuit-breaker/internal/pkg/response"
)

type Handler struct {
	Gateway *Gateway
}

func NewHandler(gateway *Gateway) *Handler {
	return &Handler{
		Gateway: gateway,
	}
}

func (h *Handler) GetBlock(c *gin.Context) {
	 
	hash := c.Param("hash")

	if hash == "" {
		c.JSON(http.StatusBadRequest, response.Error("Please pass in block hash"))
		return
	}

	block, err := h.Gateway.GetBlockByHash(hash)

	if err != nil {
		c.JSON(http.StatusBadRequest, response.Error(fmt.Sprintf("Error getting block by hash - %s", err)))
		return
	}

	c.JSON(http.StatusOK, response.Success("Block", block))
}

func (h *Handler) GetTx(c *gin.Context) {
	 
	hash := c.Param("hash")

	if hash == "" {
		c.JSON(http.StatusBadRequest, response.Error("Please pass in tx hash"))
		return
	}

	block, err := h.Gateway.GetTxByHash(hash)

	if err != nil {
		c.JSON(http.StatusBadRequest, response.Error(fmt.Sprintf("Error getting tx by hash - %s", err)))
		return
	}

	c.JSON(http.StatusOK, response.Success("Tx", block))
}