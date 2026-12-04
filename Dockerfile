# Hulane PR Checks / Gate C 专用镜像：只用公开基础镜像，无 secrets。
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/server .

FROM alpine:3.22
# 容器内必须绑定 0.0.0.0，发布端口才能到达；本机直跑默认仍是 127.0.0.1:4112。
ENV ADDR=0.0.0.0:4112
COPY --from=build /out/server /server
EXPOSE 4112
ENTRYPOINT ["/server"]
