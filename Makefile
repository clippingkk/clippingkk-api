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
	mockery --name=ImageService  --dir=./model/
	mockery --name=AppleService  --dir=./model/
	mockery --name=MailService  --dir=./model/

.PHONY: db
db:
	# docker run -v pgdata:/var/lib/postgresql/data -e POSTGRES_PASSWORD=admin -p 5432:5432 -d postgres:9.6
	docker run --rm -it -p 5432:5432 -e POSTGRES_PASSWORD='admin' -e POSTGRES_DB='clippingkk' -e PG_TRUST_LOCALNET=true -v pgdata:/var/lib/postgresql/data postgres:13

redis:
	docker run --rm -p 6379:6379 redis

version:
	git-chglog_windows_amd64.exe -o CHANGELOG.md
