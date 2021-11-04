release: export GOOS=linux
release: export GOARCH=amd64

release:
	go build -ldflags="-s -w -X main.GitCommit=${GITHUB_SHA}" -tags release -o up-clippingkk-api main.go

dbmigrate:
	curl -L https://github.com/golang-migrate/migrate/releases/download/$(version)/migrate.$(platform)-amd64.tar.gz | tar xvz
	go-db-migrate -source file:./db/migrations -database postgres://postgres:admin@localhost:5432/clippingkk?sslmode=disable up

do-mock:
	mockery --name=WechatService  --dir=./model/
	mockery --name=LeancloudService  --dir=./model/

.PHONY: db
db:
	docker run -v pgdata:/var/lib/postgresql/data -e POSTGRES_PASSWORD=admin -p 5432:5432 -d postgres:9.6
	docker run --rm -it -p 5432:5432 -e POSTGRES_PASSWORD='admin' -e POSTGRES_DB='clippingkk' -v /home/annatarhe/pgdata:/var/lib/postgresql/data postgres:13

redis:
	docker run --rm -p 6379:6379 redis

deps:
	go get -u github.com/kataras/iris
	go get -u github.com/satori/go.uuid
	go get github.com/jmoiron/sqlx
	go get -u github.com/iris-contrib/middleware/jwt
	go get -u gopkg.in/go-playground/validator.v9
	go get -u github.com/aliyun/alibaba-cloud-sdk-go/services/dm
	go get -u github.com/bsm/redis-lock

version:
	git-chglog_windows_amd64.exe -o CHANGELOG.md
