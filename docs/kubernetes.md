---
layout: page
title: Kubernetes
hide_hero: true
show_sidebar: false
menubar: docs-menu
---

# Kubernetes

The following snippet runs the ImageCashLetter Server on [Kubernetes](https://kubernetes.io/docs/tutorials/kubernetes-basics/) in the `apps` namespace. You can reach the ImageCashLetter instance at the following URL from inside the cluster.

```
# Needs to be ran from inside the cluster
$ curl http://imagecashletter.apps.svc.cluster.local:8083/ping
PONG
```

Kubernetes manifest - save in a file (`imagecashletter.yaml`) and apply with `kubectl apply -f imagecashletter.yaml`.

Notes on the manifest:

- The image tag is pinned. Replace `v0.18.3` with the [release](https://github.com/moov-io/imagecashletter/releases) you want to run.
- The default `MAX_UPLOAD_SIZE` is 100MB. The memory limit is `256Mi`. Raise the memory limit if you accept large uploads.
- `MAX_UPLOAD_SIZE` limits the v2 API (`/v2/files`) only. The v1 create route (`/files/create`) has no limit in the server, so set a request body limit at your ingress.
- Both probes use `/ping` on the HTTP port (`8083`), so the pod receives traffic only while the HTTP server answers, and it restarts if the HTTP server stops. The admin endpoints `/live` and `/ready` on port `9093` do not check the HTTP server, so the manifest does not use them.

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: apps
---
apiVersion: v1
kind: Service
metadata:
  name: imagecashletter
  namespace: apps
spec:
  type: ClusterIP
  selector:
    app: imagecashletter
  ports:
    - name: http
      protocol: TCP
      port: 8083
      targetPort: 8083
    - name: metrics
      protocol: TCP
      port: 9093
      targetPort: 9093
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: imagecashletter
  namespace: apps
  labels:
    app: imagecashletter
spec:
  replicas: 1
  selector:
    matchLabels:
      app: imagecashletter
  template:
    metadata:
      labels:
        app: imagecashletter
    spec:
      containers:
      - image: moov/imagecashletter:v0.18.3
        imagePullPolicy: IfNotPresent
        name: imagecashletter
        args:
          - -http.addr=:8083
          - -admin.addr=:9093
        ports:
          - containerPort: 8083
            name: http
            protocol: TCP
          - containerPort: 9093
            name: metrics
            protocol: TCP
        resources:
          limits:
            cpu: 0.1
            memory: 256Mi
          requests:
            cpu: 25m
            memory: 10Mi
        readinessProbe:
          httpGet:
            path: /ping
            port: 8083
          initialDelaySeconds: 5
          periodSeconds: 10
        livenessProbe:
          httpGet:
            path: /ping
            port: 8083
          initialDelaySeconds: 5
          periodSeconds: 10
      restartPolicy: Always
```