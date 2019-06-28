FROM busybox
MAINTAINER AnnatarHe <iamhele1994@gmail.com>

WORKDIR /usr/app

COPY up-clippingkk-api .

EXPOSE 9654
CMD ['/bin/sh', '/usr/app/up-clippingkk-api']
