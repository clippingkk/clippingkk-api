FROM busybox
MAINTAINER AnnatarHe <iamhele1994@gmail.com>

WORKDIR /usr/app

COPY up-clippingkk-api .

EXPOSE 9654
CMD ['/bin/bash', '/usr/app/up-clippingkk-api']
