FROM alpine:3.20 AS build
RUN apk add --no-cache build-base
WORKDIR /src
COPY agent.c .
RUN gcc -std=c11 -O2 -Wall -Wextra -Werror -o /apex-agent agent.c
FROM alpine:3.20
RUN apk add --no-cache libcurl
COPY --from=build /apex-agent /usr/local/bin/apex-agent
ENTRYPOINT ["/usr/local/bin/apex-agent"]
