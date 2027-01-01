# Changelog

## v0.1.5
_发布日期：2027-01-01_

- fix: `SqlxConnectionManager.Take` 在 `sqlx.DB` 为 nil 时会把 nil `*sql.DB` 交回上层（后续 QueryContext 段错误），改为返回错误；`Shutdown` 改为不关闭应用的连接池（原实现直接 `Close()`，会把调用方自己的数据库句柄关掉）。
- test: 新增 `connection_manager_contract_test.go`（共享池句柄同一性、Shutdown 后池仍可用、nil DB 报错）。
- ci: workflow 改用 `go-version-file` 读取 go.mod 的 Go 版本，不再写死 1.23/1.25

## v0.1.4
_发布日期：2026-12-30_

- build: 依赖对齐到 go-storage v0.2.0 / go-storage-lock v0.3.8

## v0.0.3
_发布日期：2026-10-24_

- build: require published go-events v0.0.5

## v0.0.2
_发布日期：2026-10-12_

- build: 去掉最后一批本地 replace，改为已发布版本

## v0.0.1
_发布日期：2026-10-12_

- build: 依赖改为已发布版本，移除本地 replace

## v0.1.3
_发布日期：2026-12-30_

### 测试

- 临时探针 zz_* 转正为正式回归测试

