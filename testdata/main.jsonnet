local lib = import 'lib.libsonnet';

{
  namespace: {
    apiVersion: 'v1',
    kind: 'Namespace',
    metadata: { name: 'myapp' },
  },
  deployments: [
    {
      apiVersion: 'apps/v1',
      kind: 'Deployment',
      metadata: { name: 'frontend' },
      spec: { replicas: 2 },
    },
  ],
  fromLib: lib.configMap('app-config'),
}
