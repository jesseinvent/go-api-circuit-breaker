package api

import (
	"github.com/gin-gonic/gin"
	httprequest "github.com/jesseinvent/rpc-circuit-breaker/internal/pkg/http_request"
	"github.com/jesseinvent/rpc-circuit-breaker/internal/providers"
)

// Flow: Routes -> Handler -> Gateway (Checks circuit breaker for available APIs) -> Providers (API/RPC provider)
func RegisterRoutes(r *gin.Engine) {

	// Load config

	httpRequest := httprequest.NewHttpRequest()

	// Providers
	mempoolProvider := providers.NewMempoolProvider("https://mempool.space", httpRequest)
	blockCypherProvider := providers.NewBlockCypherProvider("https://api.blockcypher.com/v1/btc/main", httpRequest)
	// other providers

	// CircuitBreaker
	circuitBreaker := NewCircuitBreaker()

	// Gateway
	gateway := NewGateway(circuitBreaker, mempoolProvider, blockCypherProvider)

	// Handler
	handlers := NewHandler(gateway)

	// Routes
	routes := r.Group("/api")

	routes.GET("/block/:hash", handlers.GetBlock)
	routes.GET("/tx/:hash", handlers.GetTx)
}