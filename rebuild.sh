#!/bin/bash
set -e

echo "=== 1. Docker build ==="
docker build --no-cache -t catalog-service:latest .
docker images | grep catalog-service

echo "=== 2. Load into containerd (Docker Desktop K8s) ==="
docker save catalog-service:latest -o /tmp/catalog-service.tar
docker cp /tmp/catalog-service.tar desktop-control-plane:/tmp/ 2>/dev/null || true
docker exec -it desktop-control-plane ctr -n k8s.io images import /tmp/catalog-service.tar 2>/dev/null || true
docker exec -it desktop-control-plane crictl images | grep catalog-service || echo "WARN: образ не в containerd, но может быть виден через Docker daemon"

echo "=== 3. Reset K8s ==="
kubectl delete -f k8s/ --ignore-not-found
kubectl delete configmap catalog-config --ignore-not-found
kubectl delete secret catalog-secret --ignore-not-found

echo "=== 4. Apply K8s ==="
kubectl apply -f k8s/

echo "=== 5. Wait for pods ==="
kubectl wait --for=condition=Ready pod -l app=catalog-service --timeout=180s || {
  echo "ERROR: pods not ready, showing logs:"
  kubectl get pods
  kubectl describe pod -l app=catalog-service | tail -30
  kubectl logs -l app=catalog-service --tail=30
  exit 1
}

kubectl get pods

echo "=== 6. Test API ==="
kubectl port-forward svc/catalog-service 8080:80 &
PF_PID=$!
sleep 2

echo "load-movies:"
curl -s 'http://localhost:8080/load-movies?from=1&to=3' | head -c 300
echo ""
echo "last-movie:"
curl -s 'http://localhost:8080/last-movie'
echo ""
echo "search:"
curl -s 'http://localhost:8080/search?q=solaris' | head -c 300
echo ""

kill $PF_PID 2>/dev/null || true
echo "=== DONE ==="