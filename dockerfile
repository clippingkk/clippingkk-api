FROM alpine:latest
LABEL MAINTAINER="AnnatarHe <Annatar.He+docker@gmail.com>"

RUN apk --no-cache add ca-certificates
WORKDIR /usr/app

COPY up-clippingkk-api .

EXPOSE 9654
CMD ["/usr/app/up-clippingkk-api"]
ENTRYPOINT ["/usr/app/up-clippingkk-api"]
