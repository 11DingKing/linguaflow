# BENZHI_README

这是一个基于 Go 实现的后端服务，用于协调客户、译员、审校员与项目经理之间的翻译与本地化交付流程。

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd /app && GOTOOLCHAIN=local go build ./...

# 启动
cd /app && GOTOOLCHAIN=local go run ./cmd/server

# 测试
cd /app && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh linguaflow-amd64 linux/amd64
./build_benzhi_docker.sh linguaflow-arm64 linux/arm64
docker run -it linguaflow-amd64:latest
docker run -it --platform linux/arm64 linguaflow-arm64:latest
```
