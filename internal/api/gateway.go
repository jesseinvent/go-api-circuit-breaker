package api

import (
	"errors"
	"log"
	"time"

	"github.com/jesseinvent/rpc-circuit-breaker/internal/providers"
)

/**
	Orchestrator: Tracks open and close providers using circuit breaker
**/
type Gateway struct {
	CircuitBreaker *CircuitBreaker
	Providers []providers.ProviderAdapter
	// Other providers
}

func NewGateway(circuitBreaker *CircuitBreaker, providers ...providers.ProviderAdapter) *Gateway {
	// Loop Register all providers on circuitBreaker

	for _, provider := range providers {
		log.Printf("%s provider registered on circuit breaker..\n", string(provider.GetName()))
		circuitBreaker.Register(string(provider.GetName()))
	}
	
	return &Gateway{
		CircuitBreaker: circuitBreaker,
		Providers: providers,
	}
}

// Function wrapper using a Generic function to abstract circuit breaker implementation
func Execute[T any](
		cb *CircuitBreaker, 
		allProviders []providers.ProviderAdapter, 
		fn func(providers.ProviderAdapter) (T, error),
	)(T, error) {

 	var response T
	var err error

	maxRetryRounds := 2

	for round := range maxRetryRounds {

		log.Printf("Trying all providers for round - %d", round)

		for _, provider := range allProviders {

			providerName := string(provider.GetName())

			log.Printf("Checking if %s provider can request", providerName)

			if !cb.CanRequest(providerName) {
				log.Printf("%s provider cannot request, skipping to next provider", providerName)

				// Skip to next provider
				continue
			}

			log.Printf("%s provider can request", providerName)

			response, err = fn(provider)

			if err != nil {
				log.Printf(`ERROR - %s`, err.Error())
				if err.Error() == "too many requests" {
					// Open only on too many requests error
					cb.RecordFailure(providerName)

					// Try next provider
					continue
				}

				// Other error occurred, stop function and return
				return response, err
			}
		
			// Record success
			cb.RecordSuccess(providerName)

			// Successful, stop loop
			return response, err
		}

		// Wait for 2 seconds before trying all providers again
		log.Printf("All providers failed on round - %d", round)
		time.Sleep(2 * time.Second)
	}

	return response, errors.New("all providers failed")
}

func (g *Gateway) GetBlockByHash(hash string ) (*providers.GetBlockResponse, error) {
	var blockResponse *providers.GetBlockResponse
	var err error

	blockResponse, err = Execute(
		g.CircuitBreaker,
		g.Providers,
		func(p providers.ProviderAdapter) (*providers.GetBlockResponse, error) {
			return p.GetBlockByHash(hash)
		},
	)
	
	return blockResponse, err
}

func (g *Gateway) GetTxByHash(hash string) (*providers.GetTransactionResponse, error) {

	var txResponse *providers.GetTransactionResponse
	var err error

	txResponse, err = Execute(
		g.CircuitBreaker, 
		g.Providers, 
		func(p providers.ProviderAdapter) (*providers.GetTransactionResponse, error) {
			return p.GetTransactionByHash(hash)
		},
	)

	return txResponse, err
}