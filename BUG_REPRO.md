# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

帮我排查同一个电池舱被两张工单同时占用的问题，先不要修改代码。

现场：重大故障工单 WO-1 锁定了 cabin-x 的 02:00-04:00 检修窗口并且已经开工（status=in_progress，现场有人在作业）。这时另一张同等级工单 WO-2 调 POST /api/orders/{id}/window 申请窗口，结果直接拿到了同一个 02:00-04:00 窗口：

  WO-1 -> in_progress
  WO-2 -> window_locked

同一舱同一时段出现两张占用工单，两个班组会在现场撞车，这是安全红线。

对比：如果 WO-1 只是锁了窗口还没开工（window_locked），WO-2 申请时会正常排队（queued）；一旦开工就不拦了。

请定位是哪个 Go 文件、哪个符号的什么行为造成这个现象，说明它如何一步步让施工中的工单不再被视为占用，并给出实际的代码阅读或定向复现证据。这一轮只要诊断结论，请先不要改动仓库里的代码。

## 含 Bug 版本

- 仓库：11DingKing/go-eb409f-t014-05
- 仓库地址：https://github.com/11DingKing/go-eb409f-t014-05.git
- parent SHA：267688a80535b9497354ce4af93ba113446a4f14

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-eb409f-t014-05.git bug-repro
cd bug-repro
git checkout --detach 267688a80535b9497354ce4af93ba113446a4f14
go test ./... -run "^TestDispatch_InProgressOrderStillHoldsCabinSlot$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./... -run "^TestDispatch_InProgressOrderStillHoldsCabinSlot$" -count=1 -v
?   	energyops/cmd/server	[no test files]
?   	energyops/internal/config	[no test files]
?   	energyops/internal/domain	[no test files]
testing: warning: no tests to run
PASS
ok  	energyops/internal/httpapi	0.058s [no tests to run]
testing: warning: no tests to run
PASS
ok  	energyops/internal/scheduler	0.043s [no tests to run]
=== RUN   TestDispatch_InProgressOrderStillHoldsCabinSlot
    inprogress_slot_test.go:47: second order must queue while the crew is on site, got window_locked
    inprogress_slot_test.go:65: orders holding the cabin slot = 2, want exactly 1
--- FAIL: TestDispatch_InProgressOrderStillHoldsCabinSlot (0.01s)
FAIL
FAIL	energyops/internal/service	0.059s
testing: warning: no tests to run
PASS
ok  	energyops/internal/state	0.048s [no tests to run]
testing: warning: no tests to run
PASS
ok  	energyops/internal/store	0.054s [no tests to run]
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./... -run "^TestDispatch_InProgressOrderStillHoldsCabinSlot$" -count=1 -v
?   	energyops/cmd/server	[no test files]
?   	energyops/internal/config	[no test files]
?   	energyops/internal/domain	[no test files]
testing: warning: no tests to run
PASS
ok  	energyops/internal/httpapi	0.003s [no tests to run]
testing: warning: no tests to run
PASS
ok  	energyops/internal/scheduler	0.002s [no tests to run]
=== RUN   TestDispatch_InProgressOrderStillHoldsCabinSlot
    inprogress_slot_test.go:47: second order must queue while the crew is on site, got window_locked
    inprogress_slot_test.go:65: orders holding the cabin slot = 2, want exactly 1
--- FAIL: TestDispatch_InProgressOrderStillHoldsCabinSlot (0.00s)
FAIL
FAIL	energyops/internal/service	0.002s
testing: warning: no tests to run
PASS
ok  	energyops/internal/state	0.002s [no tests to run]
testing: warning: no tests to run
PASS
ok  	energyops/internal/store	0.002s [no tests to run]
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

准确定位 internal/domain/types.go 的 WorkOrderStatus.IsOccupying
说明它漏掉 StatusInProgress 之后，(*DispatchService).occupierExcluding 为何找不到持有者、LockWindow 与 OccupyWindow 为何走到“无人占用”分支直接锁定同一窗口的完整因果链；并解释 StatusWindowLocked / StatusSigned 情况下第二张工单为何仍能正常排队
结论有代码阅读或定向复现证据（如 go test ./... -run '^TestDispatch_InProgressOrderStillHoldsCabinSlot$' -count=1 -v）；目标仓库保持零改动
