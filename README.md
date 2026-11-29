# is-healthy

A small service with a single health endpoint, which for now is only used to test connectivity

# k8s

## Running locally

**Begin local k8s cluster**

Start a local k8s cluster (assuming minikube):
```bash
minikube start --driver=docker
```

Stop local k8s cluster:
```bash
minikube stop
```

**Eval minikube docker-env**

Points current shell's Docker CLI at minikube's Docker daemon, instead of the one on your host machine.
This will allow the minikube k8s cluster to find the locally built image.
```bash
eval $(minikube docker-env)
```

Undo it for the same shell:
```bash
eval $(minikube docker-env --unset)
```

**Build docker image**

Build docker image locally:
```bash
docker build -t is-healthy:local .
```

**Update k8s manifest with locally built image**

Update `k8s/is-healthy.yaml` `spec.tempalte.spec.containers` `image` of the `is-healthy` container so that it points to the image built locally
```yaml
spec:
  template:
    spec:
      # imagePullSecrets:
      #   - name: is-healthy-container-registry
      containers:
        - name: is-healthy
          # image: ghcr.io/jesse-rb/is-healthy:main
          image: is-healthy:local
          # imagePullPolicy: Always
          imagePullPolicy: Never   # use the locally built image, don't try to pull
```

**Apply k8s manifest**

Apply the k8s manifest:
```bash
kubectl apply -f k8s/
```

Delete the k8s manifest:
```bash
kubectl delete -f k8s/
```

**Verify the service is deployed and up/running (assuming defualt namespace)**

Check pods:
```bash
kubectl get pods -n is-healthy
```

Describe our service's pod:
```bash
kubectl describe pods -n is-healthy
```

Get logs from our service's pods:
```bash
kubectl logs service/api -n is-healthy
```

**Test the service**

Port forward the service:
```bash
kubectl port-forward service/api 8080:8080 -n is-healthy
```

Send a GET request to the service
```bash
curl localhost:8080/is-healthy/health
```

**Redeply after image updates**

After image updates e.g. code changes and rebuilding image, reploy pods:
```bash
kubectl rollout restart deployment/api -n is-healthy
```
