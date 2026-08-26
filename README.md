# GeoRaster Processing Service (028)

纯 Go 地理空间栅格后端，提供 GeoTIFF/COG 安全元数据检查、GeoJSON Polygon 校验、WGS84/Web Mercator/UTM 基础投影与有界任务编排。默认使用内存仓储和模拟对象存储，可在没有外部数据库时完整启动。

## 快速启动

```bash
go test ./...
go vet ./...
go build ./...
go run ./cmd/georaster
```

健康检查：`GET /healthz`。数据集和任务 API 位于 `/api/v1`，具体契约见 `api/openapi/openapi.yaml`。投影请求：`POST /api/v1/crs`，JSON 为 `{"source":"EPSG:4326","target":"EPSG:3857","x":139.7,"y":35.6}`。

## 架构与安全

```mermaid
flowchart LR
 Client --> HTTP[REST /api/v1]
 HTTP --> App[Application service]
 App --> Domain[Raster / CRS / Geometry / Job]
 App --> Repo[(Memory repository)]
 App --> Obj[(Object storage port)]
 App --> Pool[Bounded worker pool]
```

TIFF 解析限制 IFD 条目、输入大小、尺寸和偏移，拒绝畸形元数据；几何解析限制顶点数并检查闭环、面积和有限数值。任务状态为 planned/running/succeeded/failed/cancelled，使用版本字段实现乐观锁和取消传播。

## 运维

配置通过 `GEORASTER_HTTP_ADDR`、`GEORASTER_WORKERS` 环境变量覆盖；提供 Dockerfile、Compose、Kubernetes 部署、Makefile、迁移占位与 smoke 脚本。生产部署应替换内存仓储/对象存储适配器，并接入 OTel exporter、持久化租约和真实 GeoTIFF 压缩块读取器。
