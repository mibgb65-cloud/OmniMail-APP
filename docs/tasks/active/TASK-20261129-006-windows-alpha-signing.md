# TASK-20261129-006：构建 Windows Alpha 13 并修复证书查找

- 状态：In Progress
- 需求：提交 Outlook 修复，并在 `dist/release/` 构建供本地更新的 Windows Alpha 安装包。
- 现象：`task package:windows:alpha VERSION=v0.0.2-alpha.13` 已通过生产编译，但当前 Windows PowerShell 不接受 `Get-ChildItem -CodeSigningCert`。已确认前一版使用的 `CN=OmniMail` 证书仍有效、包含私钥和代码签名用途。
- 方案：枚举当前用户证书库，再按主题、有效期、私钥和代码签名 EKU 筛选；不变更证书信任。重新构建，核验版本、签名者与 SHA-256，回填任务记录。不启动、不安装、不推送。
