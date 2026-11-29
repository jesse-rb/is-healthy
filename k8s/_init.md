## Scripts for documenting initial k8s cluster CI/CD setup 

# Create secret for k8s cluster to access image from a private container registry
```bash
kubectl create secret docker-registry is-healthy-container-registry \
  --docker-server=[registry e.g. ghcr.io] \
  --docker-username=[username e.g. jesse-rb] \
  --docker-password=[password] \
  --namespace=is-healthy
```

# 1. Create temporary CD config file for
# 2. Base64 encode it to add as CD secret variable

SERVER
```bash
kubectl config view --minify -o jsonpath='{.clusters[0].cluster.server}'
```

CA CERT
```bash
kubectl get secret github-deployer-token -o jsonpath='{.data.ca\.crt}' -n is-healthy
```

TOKEN
```bash
kubectl get secret github-deployer-token -o jsonpath='{.data.token}' -n is-healthy | base64 -d
```

```yaml
# cd.kubeconfig
apiVersion: v1
kind: Config
clusters:
  - name: is-healthy-cluster
    cluster:
      server: <SERVER>
      certificate-authority-data: <CA CERT>
users:
  - name: github-deployer
    user:
      token: <TOKEN>
contexts:
  - name: cd
    context:
      cluster: is-healthy-cluster
      user: github-deployer
      namespace: is-healthy
current-context: ci
```

```bash
base64 -w0 cd.kubeconfig
```
