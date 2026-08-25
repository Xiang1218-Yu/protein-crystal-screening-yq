# syntax=docker/dockerfile:1.7
# 官方 Go 镜像，自带完整工具链
FROM golang:1.22

# 以 Go 镜像为基础，再装 Node.js，两套工具链都保留
RUN apt-get update && apt-get install -y curl \
    && curl -fsSL https://deb.nodesource.com/setup_20.x | bash - \
    && apt-get install -y nodejs \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# 前端依赖（web/ 目录）
COPY web/package*.json ./web/
RUN cd web && npm install

# 复制所有项目文件
COPY . .

# 预编译，确认基础代码健康
RUN --mount=type=cache,target=/root/.cache/go-build,id=go-build-cache \
    go build ./... && cd web && npm run build

# 容器启动后进入 shell，方便模型操作
CMD ["bash"]
