# BENZHI_README

## 项目说明

- 项目：11DingKing/go-eb409f-t014-05
- 项目用途：储能电池舱协同运维后端。围绕 储能电池舱、风电光伏场站、黑启动控制屏 三处实体， 由调度值班员、运维班组长、巡检员与电池厂家工程师协同完成 日常巡检、异常上报、维修派单、 并网验收 四类流程。
- Go 工具链：`golang:1.26`
- 前端工具链：无

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd '/app' && GOTOOLCHAIN=local go build ./...

# 启动
cd '/app' && GOTOOLCHAIN=local go run ./cmd/server

# 测试
cd '/app' && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-task-65-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-task-65-arm64 linux/arm64
docker run -it benzhi-task-65-amd64:latest
docker run -it --platform linux/arm64 benzhi-task-65-arm64:latest
```

## 题目验证命令

1. 预期退出码 1：`go test ./... -run "^TestDispatch_InProgressOrderStillHoldsCabinSlot$" -count=1 -v`

## Bug 复现

Bug 现象、触发步骤和完整错误信息见 `BUG_REPRO.md`。
