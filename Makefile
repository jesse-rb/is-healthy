go-up:
	cd cmd && go run main.go

up: go-up

k8s-apply:
	kubectl apply -f k8s/

k8s-delete:
	kubectl delete -f k8s/

k8s-port-forward:
	kubectl port-forward service/is-healthy 8080:8080
