## clippingkk api

## develop

启动 redis， postgres，注意要 restore db/stash.sql

## build

go 1.10+ 把 timezone 的 file 分离出来了，所以生产环境的二进制包会失败。

所以生产环境打包需要用 `annatarhe/busybox-go:v0.0.1` 这个 docker 镜像。而且自己在 build 的时候还要在 docker-compose 里面再 build 一次

```docker
version: '2'
services:
    db:
        image: postgres
        volumes:
            - ~/sites/clippingkk-api/data:/var/lib/postgresql/data
        environment:
            - POSTGRES_PASSWORD=admin
            - POSTGRES_DB=clippingkk
    redis:
        image: redis
    api-server:
        build: ./container
        volumes:
            - ~/sites/clippingkk-api/server:/go
        command: /go/up-clippingkk-api
        ports:
            - "9654:9654"
        depends_on:
            - db
            - redis
        links:
            - db
            - redis
```

container.dockerfile:

```docker
FROM annatarhe/busybox-go:v0.0.1
MAINTAINER AnnatarHe <iamhele1994@gmail.com>

RUN mkdir -p /usr/local/opt/go/libexec/lib/time
RUN mv /go/lib/time/zoneinfo.zip /usr/local/opt/go/libexec/lib/time/
```

然而 build 只能在 mac 里进行，并且 `GOPATH=/usr/local/opt/go/libexec`

然后执行 `make release`

最后 scp 上传到服务器

## db

```sql
-- test user
insert into 
users(name, email, pwd, avatar, checked) 
values('AnnatarHe', '1@1.cn', 'bcb15f821479b4d5772bd0ca866c00ad5f926e3580720659cc80d39c9d09802a', 'https://avatars3.githubusercontent.com/u/8704175?v=4&s=460', true);

-- mstester001
INSERT INTO users(name, email, pwd, checked, avatar) VALUES('ms-tester', 'ms-tester@annatarhe.com', '2548423d810efc74aac843eff35e901ee4f7ab40974a3b7d185a2695188fc3ad', true, 'https://avatars3.githubusercontent.com/u/8704175?v=4&s=460');
```