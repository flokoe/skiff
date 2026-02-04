// Podinfo Kubernetes Deployment in Jsonnet
// Using nested objects for better organization

local config = {
  name: 'podinfo',
  namespace: 'default',
  image: {
    repository: 'ghcr.io/stefanprodan/podinfo',
    tag: '6.6.0',
    pullPolicy: 'IfNotPresent',
  },
  replicas: 2,
  port: 9898,
  resources: {
    requests: { cpu: '100m', memory: '64Mi' },
    limits: { cpu: '200m', memory: '128Mi' },
  },
  labels: {
    app: 'podinfo',
    version: '6.6.0',
  },
};

// Helper function for common metadata
local metadata(name, namespace=config.namespace) = {
  name: name,
  namespace: namespace,
  labels: config.labels,
};

// ServiceAccount
local serviceAccount = {
  apiVersion: 'v1',
  kind: 'ServiceAccount',
  metadata: metadata(config.name),
  automountServiceAccountToken: false,
};

// Secret with nested data
local secret = {
  apiVersion: 'v1',
  kind: 'Secret',
  metadata: metadata(config.name + '-secret'),
  type: 'Opaque',
  stringData: {
    'api-key': 'super-secret-api-key',
    'database-url': 'postgres://user:pass@db:5432/podinfo',
    config: std.manifestJsonEx({
      logging: {
        level: 'info',
        format: 'json',
      },
      features: {
        cache: true,
        metrics: true,
      },
    }, '  '),
  },
};

// ConfigMap with nested configuration
local configMap = {
  apiVersion: 'v1',
  kind: 'ConfigMap',
  metadata: metadata(config.name + '-config'),
  data: {
    'settings.json': std.manifestJsonEx({
      server: {
        port: config.port,
        timeout: '30s',
        gracefulShutdown: '10s',
      },
      observability: {
        metrics: {
          enabled: true,
          path: '/metrics',
        },
        healthcheck: {
          liveness: '/healthz',
          readiness: '/readyz',
        },
      },
    }, '  '),
  },
};

// Deployment with nested container spec
local deployment = {
  apiVersion: 'apps/v1',
  kind: 'Deployment',
  metadata: metadata(config.name),
  spec: {
    replicas: config.replicas,
    selector: {
      matchLabels: config.labels,
    },
    template: {
      metadata: {
        labels: config.labels,
        annotations: {
          'prometheus.io/scrape': 'true',
          'prometheus.io/port': std.toString(config.port),
        },
      },
      spec: {
        serviceAccountName: config.name,
        securityContext: {
          runAsNonRoot: true,
          runAsUser: 1000,
          fsGroup: 1000,
        },
        containers: [{
          name: config.name,
          image: '%(repository)s:%(tag)s' % config.image,
          imagePullPolicy: config.image.pullPolicy,
          ports: [{
            name: 'http',
            containerPort: config.port,
            protocol: 'TCP',
          }],
          env: [
            {
              name: 'PODINFO_PORT',
              value: std.toString(config.port),
            },
            {
              name: 'API_KEY',
              valueFrom: {
                secretKeyRef: {
                  name: config.name + '-secret',
                  key: 'api-key',
                },
              },
            },
            {
              name: 'DATABASE_URL',
              valueFrom: {
                secretKeyRef: {
                  name: config.name + '-secret',
                  key: 'database-url',
                },
              },
            },
          ],
          volumeMounts: [
            {
              name: 'config',
              mountPath: '/etc/podinfo',
              readOnly: true,
            },
            {
              name: 'secret-config',
              mountPath: '/etc/podinfo/secrets',
              readOnly: true,
            },
          ],
          resources: config.resources,
          securityContext: {
            allowPrivilegeEscalation: false,
            readOnlyRootFilesystem: true,
            capabilities: {
              drop: ['ALL'],
            },
          },
          livenessProbe: {
            httpGet: {
              path: '/healthz',
              port: 'http',
            },
            initialDelaySeconds: 5,
            periodSeconds: 10,
          },
          readinessProbe: {
            httpGet: {
              path: '/readyz',
              port: 'http',
            },
            initialDelaySeconds: 5,
            periodSeconds: 10,
          },
        }],
        volumes: [
          {
            name: 'config',
            configMap: {
              name: config.name + '-config',
            },
          },
          {
            name: 'secret-config',
            secret: {
              secretName: config.name + '-secret',
            },
          },
        ],
      },
    },
  },
};

// Service
local service = {
  apiVersion: 'v1',
  kind: 'Service',
  metadata: metadata(config.name),
  spec: {
    type: 'ClusterIP',
    selector: config.labels,
    ports: [{
      name: 'http',
      port: 80,
      targetPort: 'http',
      protocol: 'TCP',
    }],
  },
};

// Output as a list of resources
{
    sa: serviceAccount,
    conf: {
	  sec: secret,
      map: {
	    config: configMap,
      },
    },
    app: {
	  dep: deployment,
      serwitsche: service,
    },
}
