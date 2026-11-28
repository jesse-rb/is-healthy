go-up:
	cd cmd && go run main.go

up: go-up

k8s-docker-registry-access: ## for documentation purposes only
	kubectl create secret docker-registry is-healthy-container-registry \
	  --docker-server=[registry e.g. ghcr.io] \
	  --docker-username=[username e.g. jesse-rb] \
	  --docker-password=[password] \
	  --namespace=default

k8s-apply:
	kubectl apply -f k8s/

k8s-delete:
	kubectl delete -f k8s/

k8s-port-forward:
	kubectl port-forward service/is-healthy 8080:8080
