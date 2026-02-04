# Skiff

A CLI tool that converts Jsonnet files into individual Kubernetes YAML manifests.

## Quick Start

### Install

```bash
go install github.com/flokoe/skiff/cmd/sk@latest
```

Or build from source:

```bash
go build -o sk ./cmd/sk
```

### Basic Usage

```bash
# Render main.jsonnet to YAML files in current directory
sk

# Render a specific file
sk myconfig.jsonnet

# Render to a specific output directory
sk myconfig.jsonnet ./output/

# Preview output to stdout (no files written)
sk --show myconfig.jsonnet

# Overwrite existing files without prompts
sk --overwrite myconfig.jsonnet ./output/
```

### Example

Given a Jsonnet file that outputs Kubernetes objects:

```jsonnet
// app.jsonnet
{
  deployment: {
    apiVersion: 'apps/v1',
    kind: 'Deployment',
    metadata: { name: 'myapp', namespace: 'default' },
    spec: { replicas: 2 },
  },
  service: {
    apiVersion: 'v1',
    kind: 'Service',
    metadata: { name: 'myapp', namespace: 'default' },
    spec: { type: 'ClusterIP' },
  },
}
```

Running `sk app.jsonnet` generates:

```
deployment-myapp.yaml
service-myapp.yaml
```

See `examples/podinfo.jsonnet` for a complete example with Deployment, Service, ConfigMap, Secret, and ServiceAccount.

## How It Works

1. Evaluates the Jsonnet file
2. Recursively extracts valid Kubernetes objects (must have `apiVersion`, `kind`, and `metadata.name`)
3. Renders each object to a separate YAML file named `<kind>-<name>.yaml`

## Development

```bash
# Run tests
go test ./...

# Run linter
golangci-lint run
```
