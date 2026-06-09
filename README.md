## Node API Circuit Breaker

 Simulates a Blockchain API that connects to multiple Node APIs to retrieve data. 
 Uses a gateway and circuit breaker implementation that monitors the health of each blockchain data provider. When a provider starts returning errors, whether it’s a downtime, timeouts, or any non-successful response, the circuit trips and traffic is automatically routed to next healthy provider, with automatic recovery when the failing provider becomes reliable again.

## 

## Architecture
The architecture consists of the following components:
- **Node API**: Simulates a blockchain data provider. It can be configured to return successful responses or simulate failures (e.g., downtime, timeouts, errors).
- **Gateway**: Acts as a orchestrator that routes incoming requests to the Node APIs. It implements the circuit breaker pattern to monitor the health of each Node API and route traffic accordingly.
- **Circuit Breaker**: Monitors the health of each Node API. It tracks the number of successful and failed requests. If a Node API exceeds a certain failure threshold, the circuit breaker trips, and the gateway stops routing traffic to that Node API until it recovers.

## Architecture Diagram

![diagram](./circuit-breaker.png)

## Use cases
- High availability: Ensures that the application remains responsive even when one or more Node APIs are experiencing issues.
- Load balancing: Distributes traffic across multiple Node APIs to optimize performance and reduce latency.
- Fault tolerance: Automatically detects and isolates failing Node APIs, preventing them from affecting the overall system performance.
- Scalability: Allows for easy addition of new Node APIs without significant changes to the gateway or circuit breaker logic.

## Getting Started
1. Clone the repository:
   ```bash
         git clone https://github.com/jesseinvent/go-api-circuit-breaker
        cd go-api-circuit-breaker
    ```
2. Build the application:
   ```bash
        make build
    ```
3. Run the application:
   ```bash
        make run
    ```
4. To run with Docker:
   ```bash
        docker-compose up --build
    ``` 

## Load Testing with K6
1. Install K6: https://k6.io/docs/getting-started/installation/
2. Run the load test:
   ```bash
        k6 run load-test.js
    ```