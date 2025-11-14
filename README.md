# Orders API For Kubernetes Deployment

This is a simple Orders API built with Go, designed for deployment on Kubernetes. The API allows you to create, retrieve, update, and delete orders. Each order consists of an ID, customer name, item list, total amount, and status.

## Endpoints

- `GET /v1/orders/{id}`: Retrieve an order by ID.
- `GET /v1/orders`: List all orders.
- `POST /v1/orders`: Create a new order.
- `PUT /v1/orders/{id}`: Update an existing order.
- `DELETE /v1/orders/{id}`: Delete an order by ID.
- `GET /health`: Liveness probe for Kubernetes.
- `GET /ready`: Readiness probe for Kubernetes.
- `PUT /v1/orders/{id}/process`: Process an order.
- `PUT /v1/orders/{id}/complete`: Complete an order.

## Configuration

The application can be configured using environment variables defined in the `.env` file:

- `ENV`: Application environment (e.g., development, production).
- `LOG_LEVEL`: Logging level (e.g., debug, info).
- `CORS_ALLOWED_ORIGINS`: Comma-separated list of allowed origins for CORS
- `DB_HOST`: Database host.
- `DB_PORT`: Database port.
- `DB_USER`: Database user.
- `DB_PASSWORD`: Database password.
- `DB_NAME`: Database name.
- `DB_SSLMODE`: Database SSL mode.

## How to Run

### Using Docker Compose

1. Clone the repository:

   ```bash
   git clone https://github.com/moabdelazem/orders.git
   cd orders
   ```

2. Create a `.env` file in the root directory and populate it with the necessary environment variables.

   ```bash
   cp .env.example .env
   ```

3. Build and run the application using Docker Compose:

   ```bash
   docker compose -f docker-compose.prod.yaml up --build
   ```

### Using Kubernetes

1. Ensure you have a Kubernetes cluster running (e.g., Minikube, Kind, or a cloud provider).

2. Apply the Kubernetes manifests:

   ```bash
   kubectl apply -f kubernetes/namespace.yaml
   kubectl apply -f kubernetes/infra/postgres/
   kubectl apply -f kubernetes/app/
   ```

3. Monitor the deployment:

   ```bash
   kubectl get pods -n orders-ns
   ```
