基于 Go 实现的城市污水泵站群控系统项目，一款市政排水控制服务，完成多泵站联动调度、液位控制、泵组轮换与溢流告警管理。

# SewagePumpControl

SewagePumpControl 是城市污水泵站群控服务。多个泵站持续上报液位，调度服务按液位启停泵组，串联泵站联动排水防止冒溢；泵组按运行时长轮换均衡磨损，出现溢流时立即告警并联动。服务提供 HTTP 控制台，可在浏览器中查看各泵站液位、泵组状态、调度结果与告警列表。

## 构建

```bash
go build -mod=vendor ./...
```

## 运行

```bash
go run -mod=vendor ./cmd/sewage -addr 127.0.0.1:8090 -dir ./data
```

启动后访问 http://127.0.0.1:8090/ 打开控制台页面。

## HTTP 接口

- `POST /api/v1/stations/{id}/level` 上报泵站液位
- `POST /api/v1/stations/{id}/pumps/{pid}/start` 启动泵
- `POST /api/v1/stations/{id}/pumps/{pid}/stop` 停止泵
- `POST /api/v1/stations/{id}/overflow` 标记溢流
- `POST /api/v1/stations/{id}/recover` 恢复泵站
- `GET /api/v1/stations` 查询全部泵站
- `GET /api/v1/dispatch` 查询调度表
- `GET /api/v1/alarms` 查询告警列表
- `GET /healthz` 健康检查

## 状态机

- 液位：low -> normal -> high -> overflow -> dropping
- 泵组：idle -> starting -> running -> stopped
- 调度：planning -> dispatching -> settled
