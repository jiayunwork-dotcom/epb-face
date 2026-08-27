# epb-face：Go 盾构掌子面支护压力核算服务（HTTP API + 命令行）

盾构掌子面支护压力核算：输入覆土厚度、土的容重/黏聚力/内摩擦角、开挖直径、地下水位与安全余量，输出 Rankine 主动土压、掌子面水压、被动土压上界与推荐支护区间（含 K_a、K_p）。

## 构建 / 运行 / 测试

```text
go build -o epb-face .
./epb-face serve :8080
curl -s http://127.0.0.1:8080/health
curl -s -X POST http://127.0.0.1:8080/api/pressure -d '{"overburden_m":12,"diameter_m":6.2,"unit_weight_kpa_per_m":18.5,"cohesion_kpa":20,"phi_deg":20,"water_present":true,"water_table_depth_m":9,"water_unit_weight_kpa_per_m":9.81,"margin_kpa":20}'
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
docker run -d -P --name epb-face-b14 <image-name>:latest
curl -s http://127.0.0.1:$(docker port epb-face-b14 8080 | cut -d: -f2)/health
docker rm -f epb-face-b14
```
