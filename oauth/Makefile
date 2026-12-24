test:
	go test -race ./...
	go vet ./...
check:
	python3 labs/00-setup/check.py
up:
	docker compose up -d --build
down:
	docker compose down
