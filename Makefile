release:
	go build -tags release -o up-clippingkk-api main.go
db:
	docker run -it -p 5432:5432 -e POSTGRES_PASSWORD='admin' -e POSTGRES_DB='clippingkk' postgres
redis:
	docker run -p 6379:6379 redis