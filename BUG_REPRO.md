# Bug 复现

## Bug 是什么

多步状态变更失败后部分提交。

## 如何触发

运行 `go test ./internal/application -run TestOwnershipTransferFailureKeepsOriginalOwner -count=1`。

## 错误信息

`application_test.go:230: failed transfer changed state`，其中 `pipeline.OwnerID` 已变为目标 worker，但旧、新 worker lease 仍保留原状态。
