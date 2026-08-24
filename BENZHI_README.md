# protein-crystal-screening-yq

基于 Go 实现的蛋白质晶体筛选与衍射质量评估台 Web 项目，一款Web 应用，这是一个面向结构生物学实验室的全栈实验工作台，它把蛋白构建体、样品纯度与聚集风险、结晶条件矩阵、晶体形态、冷冻保护剂兼容性、X 射线衍射统计和独立复核串成一条可追踪的科研流程。

项目源代码、依赖描述和评测专用 Docker 文件共同构成自包含任务；不依赖本机预编译二进制。

## 标准构建、运行和测试命令

```bash
go build ./...
go run ./cmd/server
go test ./...
```

## 前端标准命令

```bash
cd web
npm install
npm run build
```
## 评测容器

评测专用 Dockerfile 为 `benzhi.Dockerfile`，构建脚本为 `build_benzhi_docker.sh`。

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh my-go-task linux/arm64
./build_benzhi_docker.sh my-go-task linux/amd64
docker run -it my-go-task:latest
```
