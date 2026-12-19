# Project 06: Go application on Kubernetes

A tiny Go web server ([main.go](main.go)) with tests ([main_test.go](main_test.go)).
The program is **compiled in the CI**; the Dockerfile only copies the binary.
At startup it prints version, commit ID, commit date and pod info in color (`kubectl logs`).

```
test -> build (go build) -> docker (docker build + push) -> deploy (kubectl)
```

| Event | Jobs |
|-------|------|
| Push to dev | test -> build -> docker -> deploy-dev (rollback-dev: manual) |
| Push to main | test -> build |
| Tag `v1.2.3` | test -> build -> docker -> deploy-prod (manual, rollback-prod: manual) |

CI/CD variables: `REGISTRY_PASSWORD` (registry user `admin`), `K8S_CONFIG` (kubeconfig).

## Node setup (once, on every Kubernetes node) IF your registry is on HTTP

The registry is HTTP (no SSL). Without these steps, pods fail with `ImagePullBackOff`.

1. Add the registry to `/etc/hosts`:
   ```
   192.168.122.13 docker.anisa.local
   ```

2. Copy [hosts.toml](hosts.toml) (the name must be `hosts.toml`, not `host.toml`):
   ```bash
   sudo mkdir -p /etc/containerd/certs.d/docker.anisa.local
   sudo cp hosts.toml /etc/containerd/certs.d/docker.anisa.local/hosts.toml
   ```

3. In `/etc/containerd/config.toml`, set `config_path` (it is `''` by default). On containerd 2.x, change both lines:
   ```toml
   [plugins.'io.containerd.cri.v1.images'.registry]
     config_path = '/etc/containerd/certs.d'

   [plugins.'io.containerd.transfer.v1.local']
     config_path = '/etc/containerd/certs.d'
   ```

4. Restart containerd:
   ```bash
   sudo systemctl restart containerd
   ```

5. Test:
   ```bash
   sudo ctr -n k8s.io images pull --hosts-dir /etc/containerd/certs.d docker.anisa.local/go-webapp:<tag>
   ```

## Run locally

```bash
go test ./...
go run .
curl localhost:8080
```

