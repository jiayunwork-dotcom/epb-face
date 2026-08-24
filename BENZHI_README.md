# epb-face：盾构掌子面支护压力核算命令行工具

盾构掌子面支护压力核算：输入覆土厚度、土的容重/黏聚力/内摩擦角、开挖直径、地下水位与安全余量，输出 Rankine 主动土压、掌子面水压、被动土压上界与推荐支护区间（含 K_a、K_p）。

## 构建 / 运行 / 测试

```text
go build -o epb-face .
./epb-face pressure example/clay-12m.json
go test ./...
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
