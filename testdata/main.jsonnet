local lib = import 'lib.libsonnet';

{
  namespace: lib.namespace('myapp'),
  deployments: [
    {
      apiVersion: 'apps/v1',
      kind: 'Deployment',
      metadata: { name: 'frontend' },
      spec: { replicas: 2 },
    },
  ],
}
