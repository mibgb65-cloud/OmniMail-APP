# TASK-20261129-006：构建 Windows Alpha 13 并修复证书查找

- 状态：Completed（签名、打包和校验已完成，未本地安装）
- 需求：提交 Outlook 修复，并在 `dist/release/` 构建供本地更新的 Windows Alpha 安装包。
- 现象：`task package:windows:alpha VERSION=v0.0.2-alpha.13` 已通过生产编译，但当前 Windows PowerShell 不接受 `Get-ChildItem -CodeSigningCert`。已确认前一版使用的 `CN=OmniMail` 证书仍有效、包含私钥和代码签名用途。
- 实现：直接读当前用户证书库，按主题、有效期、私钥及代码签名 EKU 筛选；从 `$PSHOME` 显式加载系统签名模块；用系统加密库计算 SHA-256。不修改证书信任或导出私钥。
- 相关提交：`7635248`、`c4a842b`、`93ec48d`、`d41cd4a`。Outlook 修复提交：`6b12014`。
- 验证：`task verify` 通过；最终 `task package:windows:alpha VERSION=v0.0.2-alpha.13` 成功，NSIS `/WX` 通过。独立校验 PE `0.0.2.13`、产品版本 `v0.0.2-alpha.13` 和 SHA-256 清单一致；安装包带时间戳，签名证书与 Alpha 12 相同（`CN=OmniMail`）。本机信任链仍不信任自签名根，未修改信任配置。
- 产物与哈希详见 [Outlook Graph 发件任务](TASK-20261129-005-outlook-graph-sending.md)。未启动、未安装、未打标签、未推送。
