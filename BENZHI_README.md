基于 Go 实现的轨道交通牵引供电整流机组监控系统项目，一款轨道交通供电监控服务，完成牵引变电所整流机组启停、直流母线电压监测、保护跳闸与复归管理。

# TractionPowerControl

TractionPowerControl 是轨道交通牵引变电所整流机组监控服务。系统监测直流母线电压，控制整流机组启停与负荷分配，联动保护装置完成跳闸与复归管理，产生告警与遥测记录，并提供调度台页面与 HTTP 接口。

## 构建

```bash
go build -mod=vendor ./...
```

## 运行

```bash
go run -mod=vendor ./cmd/server -addr 127.0.0.1:8090 -dir ./data
```

启动后访问 http://127.0.0.1:8090/ 打开调度台页面。

## HTTP 接口

- `GET /healthz` 健康检查
- `GET /` 调度台页面
- `GET /api/v1/summary` 系统总览
- `POST /api/v1/unit/{id}/start` 启动整流机组
- `POST /api/v1/unit/{id}/stop` 停止整流机组
- `POST /api/v1/unit/{id}/local` 设置就地操作状态
- `POST /api/v1/protect/{id}/trip` 保护跳闸
- `POST /api/v1/protect/{id}/restore` 复归送电
- `POST /api/v1/telemetry` 上报母线电压遥测
- `GET /api/v1/records` 查询遥测记录
- `GET /api/v1/alerts` 查询告警
- `GET /api/v1/events` 查询机组状态事件
- `GET /api/v1/probe` 运行探测
