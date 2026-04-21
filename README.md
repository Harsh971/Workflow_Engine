# Enterprise Task & Workflow Automation Engine

A production-grade, enterprise-level backend workflow automation system built with Go, similar to Zapier. This system enables users to create, manage, and execute complex workflows with triggers, actions, and comprehensive execution tracking.

## 🏗️ Architecture Overview

This project follows **Clean Architecture** principles with clear separation of concerns:

```
workflow-engine/
├── cmd/
│   └── api/              # Application entry points
├── internal/
│   ├── domain/           # Business entities and interfaces
│   ├── usecase/          # Business logic
│   ├── repository/       # Data access implementations
│   ├── delivery/http/    # HTTP handlers and routing
│   └── infrastructure/   # External services (DB, Redis, Logger, Worker)
├── pkg/                  # Reusable packages
│   ├── errors/           # Custom error types
│   ├── middleware/       # HTTP middlewares
│   ├── response/         # Response helpers
│   └── validator/        # Input validation
├── config/               # Configuration management
├── migrations/           # Database migrations
├── web/                  # Frontend (HTML, CSS, JS)
└── docker/               # Docker configurations
```

### Architecture Layers

1. **Domain Layer** (`internal/domain/`)
   - Contains business entities (User, Workflow, Execution, etc.)
   - Defines repository interfaces
   - No dependencies on other layers

2. **Use Case Layer** (`internal/usecase/`)
   - Implements business logic
   - Orchestrates data flow between layers
   - Depends only on domain layer

3. **Repository Layer** (`internal/repository/`)
   - Implements data access logic
   - PostgreSQL for persistent storage
   - Redis for caching

4. **Delivery Layer** (`internal/delivery/http/`)
   - HTTP handlers and routing
   - Request/response transformation
   - Authentication middleware

5. **Infrastructure Layer** (`internal/infrastructure/`)
   - Database connections
   - Redis client
   - Structured logging
   - Worker/executor for async processing

## 🚀 Features

### Core Features

- **User Authentication**
  - JWT-based authentication
  - Secure password hashing with bcrypt
  - Token-based session management

- **Workflow Management**
  - Create, read, update, delete workflows
  - Activate/deactivate workflows
  - Support for multiple trigger types (webhook, manual, schedule)
  - Step-based workflow definition

- **Action System**
  - **HTTP Action**: Make HTTP requests to external APIs
  - **Delay Action**: Add delays between steps
  - **Log Action**: Log messages at different levels

- **Execution Engine**
  - Asynchronous workflow execution
  - Step-by-step processing with state tracking
  - Automatic retry with exponential backoff
  - Comprehensive execution logging

- **Worker System**
  - Background job processing
  - Configurable worker pool
  - Graceful shutdown handling

- **Observability**
  - Structured JSON logging
  - Request ID tracking
  - Health check endpoints
  - Execution history and logs

### Advanced Features

- **Idempotency**: Prevents duplicate executions
- **Context Propagation**: Request context throughout the system
- **Error Handling**: Custom error types with retry logic
- **Graceful Shutdown**: Proper cleanup on termination
- **CORS Support**: Cross-origin resource sharing
- **Input Validation**: Comprehensive request validation

## 📋 Prerequisites

- Docker & Docker Compose
- Go 1.21+ (for local development)
- Make (optional, for convenience)

## 🛠️ Installation & Setup

### Quick Start with Docker

1. **Clone the repository**
```bash
git clone <repository-url>
cd workflow-engine
```

2. **Copy environment file**
```bash
cp .env.example .env
```

3. **Start all services**
```bash
docker-compose up --build
```

The application will be available at:
- **Web UI**: http://localhost:8080
- **API**: http://localhost:8080/api/v1
- **Health Check**: http://localhost:8080/api/v1/health

### Using Makefile

```bash
# Build and start all services
make docker-up

# View logs
make docker-logs

# Stop all services
make docker-down

# Restart services
make docker-restart

# Clean up
make clean
```

### Local Development

1. **Install dependencies**
```bash
make install-deps
```

2. **Start PostgreSQL and Redis**
```bash
docker-compose up postgres redis -d
```

3. **Update .env for local development**
```env
DB_HOST=localhost
REDIS_HOST=localhost
```

4. **Run migrations**
```bash
make migrate-up
```

5. **Run the application**
```bash
make run
```

## 📊 Database Schema

### Users Table
```sql
CREATE TABLE users (
    id UUID PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);
```

### Workflows Table
```sql
CREATE TABLE workflows (
    id UUID PRIMARY KEY,
    user_id UUID REFERENCES users(id),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    trigger_type VARCHAR(50) NOT NULL,
    status VARCHAR(50) NOT NULL,
    config JSONB,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);
```

### Workflow Steps Table
```sql
CREATE TABLE workflow_steps (
    id UUID PRIMARY KEY,
    workflow_id UUID REFERENCES workflows(id),
    name VARCHAR(255) NOT NULL,
    action_type VARCHAR(50) NOT NULL,
    config JSONB NOT NULL,
    "order" INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);
```

### Executions Table
```sql
CREATE TABLE executions (
    id UUID PRIMARY KEY,
    workflow_id UUID REFERENCES workflows(id),
    status VARCHAR(50) NOT NULL,
    trigger_data JSONB,
    started_at TIMESTAMP NOT NULL,
    completed_at TIMESTAMP,
    error TEXT,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);
```

### Execution Logs Table
```sql
CREATE TABLE execution_logs (
    id UUID PRIMARY KEY,
    execution_id UUID REFERENCES executions(id),
    step_id UUID NOT NULL,
    step_name VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL,
    input JSONB,
    output JSONB,
    error TEXT,
    retry_count INTEGER NOT NULL,
    started_at TIMESTAMP NOT NULL,
    completed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL
);
```

## 🔌 API Endpoints

### Authentication

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/register` | Register a new user |
| POST | `/api/v1/auth/login` | Login and get JWT token |

### Workflows

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/api/v1/workflows` | Create a workflow | ✅ |
| GET | `/api/v1/workflows` | Get all user workflows | ✅ |
| GET | `/api/v1/workflows/:id` | Get workflow by ID | ✅ |
| PUT | `/api/v1/workflows/:id` | Update workflow | ✅ |
| DELETE | `/api/v1/workflows/:id` | Delete workflow | ✅ |
| POST | `/api/v1/workflows/:id/activate` | Activate workflow | ✅ |
| POST | `/api/v1/workflows/:id/deactivate` | Deactivate workflow | ✅ |
| POST | `/api/v1/workflows/:workflow_id/trigger` | Trigger workflow execution | ✅ |
| GET | `/api/v1/workflows/:workflow_id/executions` | Get workflow executions | ✅ |

### Executions

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/executions/:id` | Get execution details | ✅ |
| GET | `/api/v1/executions/:id/logs` | Get execution logs | ✅ |

### Health

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/health` | Health check |

## 📝 API Examples

### Register User
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "name": "John Doe"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

### Create Workflow
```bash
curl -X POST http://localhost:8080/api/v1/workflows \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "name": "My First Workflow",
    "description": "Test workflow",
    "trigger_type": "manual",
    "steps": [
      {
        "name": "Log Start",
        "action_type": "log",
        "config": {
          "message": "Workflow started",
          "level": "info"
        },
        "order": 0
      },
      {
        "name": "Call API",
        "action_type": "http",
        "config": {
          "url": "https://jsonplaceholder.typicode.com/posts/1",
          "method": "GET"
        },
        "order": 1
      },
      {
        "name": "Wait",
        "action_type": "delay",
        "config": {
          "duration": 2
        },
        "order": 2
      }
    ]
  }'
```

### Trigger Workflow
```bash
curl -X POST http://localhost:8080/api/v1/workflows/{workflow_id}/trigger \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "trigger_data": {
      "user_id": "123",
      "action": "test"
    }
  }'
```

## 🎨 Web Interface

The application includes a fully functional web-based UI built with vanilla JavaScript, HTML, and CSS. Features include:

- **User Authentication**: Login and registration forms
- **Dashboard**: View all workflows at a glance
- **Workflow Builder**: Create and edit workflows with a visual interface
- **Execution Monitoring**: Track workflow executions in real-time
- **Execution Logs**: View detailed logs for each step

Access the web interface at: http://localhost:8080

## 🔧 Configuration

Configuration is managed through environment variables:

```env
# Server
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
SERVER_MODE=debug

# Database
DB_HOST=postgres
DB_PORT=5432
DB_USER=workflow_user
DB_PASSWORD=workflow_pass
DB_NAME=workflow_engine

# Redis
REDIS_HOST=redis
REDIS_PORT=6379

# JWT
JWT_SECRET=your-super-secret-jwt-key
JWT_EXPIRY=24h

# Worker
WORKER_POOL_SIZE=10
WORKER_MAX_RETRIES=3
WORKER_RETRY_BASE_DELAY=1s
WORKER_RETRY_MAX_DELAY=60s

# Logging
LOG_LEVEL=info
LOG_FORMAT=json
```

## 🏃 Worker System

The worker system handles asynchronous workflow execution:

- **Configurable Pool Size**: Control concurrent execution
- **Retry Logic**: Exponential backoff for failed steps
- **Graceful Shutdown**: Completes in-flight executions
- **Context Cancellation**: Proper cleanup on termination

## 🧪 Testing

Run tests:
```bash
make test
```

## 📈 System Design

### Workflow Execution Flow

1. **Trigger**: User triggers workflow via API or webhook
2. **Queue**: Execution is queued for processing
3. **Worker**: Worker picks up execution from queue
4. **Execute**: Each step is executed sequentially
5. **Retry**: Failed steps are retried with backoff
6. **Log**: All execution details are logged
7. **Complete**: Final status is updated

### Retry Mechanism

- Configurable max retries
- Exponential backoff between retries
- Retryable vs non-retryable errors
- Maximum delay cap

### Concurrency

- Worker pool for parallel execution
- Goroutines for async processing
- Context-based cancellation
- Proper synchronization

## 🔒 Security

- **Password Hashing**: bcrypt with proper cost factor
- **JWT Tokens**: Secure token generation and validation
- **Input Validation**: Comprehensive validation on all inputs
- **SQL Injection**: Protected via parameterized queries
- **CORS**: Configurable CORS policies

## 🚀 Production Considerations

### Scaling

- **Horizontal Scaling**: Run multiple API instances behind load balancer
- **Worker Scaling**: Increase worker pool size or add worker instances
- **Database**: Use connection pooling and read replicas
- **Redis**: Use Redis Cluster for high availability

### Monitoring

- Structured JSON logs for log aggregation
- Health check endpoints for monitoring
- Execution metrics and tracking
- Error rate monitoring

### Performance

- Database indexes on frequently queried fields
- Connection pooling for database
- Redis caching for frequently accessed data
- Async execution for long-running tasks

## 🔮 Future Improvements

1. **Advanced Triggers**
   - Scheduled workflows (cron-like)
   - Event-driven triggers
   - Webhook verification

2. **More Actions**
   - Email notifications
   - Database operations
   - File operations
   - Third-party integrations (Slack, Twilio, etc.)

3. **Conditional Logic**
   - If/else branches
   - Switch cases
   - Parallel execution paths

4. **Variable System**
   - Pass data between steps
   - Template system for dynamic values
   - Environment variables

5. **Monitoring & Alerting**
   - Prometheus metrics
   - Grafana dashboards
   - Failure alerting

6. **API Enhancements**
   - Webhook management
   - API rate limiting
   - API versioning

7. **UI Improvements**
   - Visual workflow builder
   - Drag-and-drop interface
   - Real-time execution updates

8. **Testing**
   - Unit tests
   - Integration tests
   - E2E tests

## 📄 License

This is a showcase project for educational and portfolio purposes.

## 👨‍💻 Development

### Project Structure

- **Clean separation of concerns**: Each layer has a specific responsibility
- **Dependency injection**: Easy to test and swap implementations
- **Interface-based design**: Decoupled components
- **Error handling**: Comprehensive error types and handling

### Code Style

- Follow Go best practices
- Use meaningful variable names
- Add comments for complex logic
- Keep functions small and focused

### Contributing

This is a portfolio project, but suggestions and improvements are welcome!

## 📞 Support

For questions or issues, please open an issue in the repository.

---

**Built with ❤️ using Go, PostgreSQL, Redis, and vanilla JavaScript**
