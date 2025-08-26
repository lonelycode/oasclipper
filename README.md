# oasclipper

A lightweight CLI utility for managing and trimming OpenAPI/Swagger specifications. Extract only the operations you need from large API specs, reducing file size and improving documentation clarity.

## Features

- 📋 **List Operations**: Display all available operations in an OpenAPI spec
- 🔍 **Search Operations**: Find operations by keyword in descriptions and summaries
- ✂️ **Prune Specifications**: Extract specific operations and their dependencies to create minimal specs
- 🔄 **Version Support**: Works with both OpenAPI 3.x and Swagger 2.0 specs (pruning only for v3)
- 📦 **Dependency Resolution**: Automatically includes all schemas, parameters, and components referenced by selected operations
- 🎯 **Smart Reference Normalization**: Handles namespaced component references intelligently

## Installation

### Prerequisites

- Go 1.23.4 or higher

### Build from Source

```bash
git clone https://github.com/yourusername/oasclipper.git
cd oasclipper
go build -o oasclipper main.go
```

### Install with Go

```bash
go install github.com/yourusername/oasclipper@latest
```

## Usage

### List All Operations

Display all available operations in an OpenAPI specification:

```bash
oasclipper list --spec=<file>
```

**Example:**
```bash
oasclipper list --spec=specs/jira.json
```

**Output:**
```
Detected OpenAPI v3.x spec
GET     /rest/api/2/application-properties
  operationId: getApplicationProperty
  summary: Get application property
  description: Returns all application properties or a single application property.
POST    /rest/api/2/applicationrole
  operationId: getAllApplicationRoles
  summary: Get all application roles
  description: Returns all application roles...
...
```

### Search Operations by Keyword

Find operations that contain specific keywords in their descriptions or summaries:

```bash
oasclipper search --spec=<file> --keyword=<keyword>
```

**Example:**
```bash
oasclipper search --spec=specs/jira.json --keyword="issue"
```

**Output:**
```
GET     /rest/api/2/issue/{issueIdOrKey}
  operationId: getIssue
  summary: Get issue
  description: Returns the details for an issue...
POST    /rest/api/2/issue
  operationId: createIssue
  summary: Create issue
  description: Creates an issue or a subtask...
...
```

### Prune Specification

Extract specific operations and their dependencies to create a minimal spec file:

```bash
oasclipper prune --spec=<file> --operations=<op1,op2,...> --output=<output-file>
```

**Example:**
```bash
oasclipper prune \
  --spec=specs/jira.json \
  --operations="getIssue,createIssue,updateIssue" \
  --output=specs/jira-issues-only.yaml
```

This command will:
- Extract only the specified operations (by operationId)
- Include all referenced schemas, parameters, and components
- Remove unused components to minimize file size
- Output a clean, minimal spec file

## Advanced Features

### Intelligent Reference Resolution

The pruner automatically handles complex component references including:
- Nested schema dependencies
- Shared parameters and responses
- Request/response body schemas
- Array item schemas
- AllOf/AnyOf/OneOf compositions
- Namespaced references (e.g., `prefix.ComponentName`)

### Namespace Normalization

The tool normalizes component references with namespace prefixes, ensuring consistent resolution across different naming conventions. For example:
- `api.UserSchema` → `UserSchema`
- `v2_ResponseBody` → `ResponseBody`

## Examples

### Creating a Minimal API Client Spec

If you're building a client that only uses specific endpoints:

```bash
# List all operations to find the ones you need
oasclipper list --spec=api-full.yaml | grep -i "user"

# Extract only user-related operations
oasclipper prune \
  --spec=api-full.yaml \
  --operations="getUser,createUser,updateUser,deleteUser,listUsers" \
  --output=api-users-only.yaml
```

### Searching for Authentication Endpoints

```bash
oasclipper search --spec=api.yaml --keyword="auth"
oasclipper search --spec=api.yaml --keyword="login"
oasclipper search --spec=api.yaml --keyword="token"
```

### Creating Documentation Subsets

For large APIs, create focused documentation for different teams:

```bash
# Extract billing operations for the finance team
oasclipper prune \
  --spec=platform-api.yaml \
  --operations="getBilling,updateBilling,getInvoices" \
  --output=docs/billing-api.yaml

# Extract user management for the admin team  
oasclipper prune \
  --spec=platform-api.yaml \
  --operations="listUsers,createUser,updateUser,deleteUser" \
  --output=docs/user-management-api.yaml
```

## Supported Formats

- **Input**: YAML or JSON OpenAPI/Swagger specifications
- **Output**: YAML format (for pruned specs)
- **Versions**: 
  - OpenAPI 3.0.x, 3.1.x (full support)
  - Swagger 2.0 (list and search only, no pruning)

## Use Cases

- **Reduce API Documentation Size**: Extract only the endpoints your application uses
- **Create Microservice Contracts**: Generate minimal specs for service-to-service communication
- **Simplify Client Generation**: Use pruned specs for generating cleaner client SDKs
- **Focus Documentation**: Create targeted API docs for specific user groups or features
- **Speed Up Development**: Work with smaller, more manageable API specifications

## Dependencies

This tool is built with:
- [libopenapi](https://github.com/pb33f/libopenapi) - OpenAPI parsing and manipulation
- [go-ordered-map](https://github.com/wk8/go-ordered-map) - Preserve JSON/YAML key ordering
- [yaml.v3](https://gopkg.in/yaml.v3) - YAML parsing

## Contributing

Contributions are welcome! Please feel free to submit issues and pull requests.

## License

[Specify your license here]

## Author

[Your name/organization]
