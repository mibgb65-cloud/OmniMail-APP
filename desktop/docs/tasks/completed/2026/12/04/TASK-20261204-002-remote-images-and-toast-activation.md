# TASK-20261204-002：外链图片代理加载兼容优化与 Windows 通知点击唤醒跳转

- 状态：Completed（代码已提交至 `fix/remote-images-and-toast-activation`，本地 Alpha 31 安装包已构建；未推送或线上发版）
- 原始需求：
  1. 邮件正文部分远程图片仍显示「远程图片加载失败」，排查并优化远程图片受控转发链路。
  2. 点击 Windows 右下角系统通知弹窗后未能自动拉起 OmniMail 主窗口并跳转到对应邮件。
- 范围：桌面端（`desktop/`）受控外链图片转发网关、URL 规范化与嗅探校验、Windows 原生 Toast COM 激活回调与主窗口置前唤醒及 NSIS 注册表清理；不放松外链隐私/SSRF 防护。

## 根因总结

1. **受控外链图片转发兼容缺口**：
   - `desktop/remote_image_stream.go` 发送非浏览器 `User-Agent`（`OmniMailImageProxy/1.0`），易触发图片 CDN/WAF 返回 403。
   - `desktop/internal/sysproxy/remote_image_http.go` 的 `dialCheckedDirect` 仅拨号首个解析 IP（`ips[0]`），无 IPv4 优先与多 IP 顺序回退；非严格系统代理失败时未统一经 `dialCheckedDirect` 做 IP 校验回退。
   - 响应嗅探在二进制魔数之前做文本子串扫描易误伤含 EXIF/XMP 的图片，未识别 `octet-stream` 下 AVIF/ICO/TIFF 与 `image/pjpeg`/`image/x-png`/`image/apng` 等别名，且一刀切拦截现代事务邮件常见的安全静态 SVG 品牌图标。
   - `RestoreRemoteImagesProxied` 二次调用 `html.UnescapeString` 导致含双重实体转义查询参数的 URL 与入库 HTML 归属校验错配（403）；含空格/圆括号的图片 URL 被直接丢弃，编码长度上限 4096 对超长预签名 URL 偏紧。
   - 注：部分发件方自身失效资源（如实测截图邮件所引用的 `gomoney-website-assets.s3.eu-west-2.amazonaws.com` 私有桶返回 `403 AccessDenied`）属于远端源站不可访问，客户端无法凭空恢复。
2. **Windows 桌面通知点击无响应**：
   - 未打包 Win32 应用此前仅依赖 `<toast activationType="protocol" launch="omnimail://...">`，缺少 Win32 官方要求的 COM `CustomActivator`（`AppUserModelId\OmniMail\CustomActivator` + `CLSID\...\LocalServer32` + 进程内 `CoRegisterClassObject` 实现 `IClassFactory`/`INotificationActivationCallback`），在 Windows 11 下点击通知极易被系统忽略或无法稳定获得前台唤醒与跳转。
   - `raiseNativeWindow` 缺少隐藏/最小化状态下的 `ShowWindow` 与 `AttachThreadInput` 置前兜底；`parseToastURI` 未兼容外壳可能附加的尾部 `/`。

## 实际改动

- **受控外链图片转发与 URL 处理**：
  - `desktop/internal/security/html_img_attrs.go`、`html_sanitizer.go`、`html_bg_attrs.go`、`remote_image_proxy.go`：拆分单次反转义（`sanitizeRemoteImageURL`）与已解码规范化（`normalizeDecodedRemoteImageURL`），消除双重反转义错配；对空格与圆括号进行百分号编码（`%20`/`%28`/`%29`）；提升编码段上限至 8192。
  - `desktop/internal/sysproxy/remote_image_http.go`：`dialCheckedDirect` 在校验全部解析 IP 非内网/回环后优先按 IPv4→IPv6 顺序逐一拨号；非严格系统代理失败时走 `dialCheckedDirect` 安全回退，专用/自定义代理保持严格失败不直连。
  - `desktop/remote_image_stream.go` + 新增 `desktop/remote_image_sniff.go`：切换为现代浏览器 `User-Agent` 与标准图片 `Accept`/`Sec-Fetch-*` 请求头、10 跳重定向与瞬时连接失败单次重试；优先按二进制魔数识别 PNG/JPEG/GIF/WebP/AVIF/BMP/ICO/TIFF；新增 `validateStaticSVG` 严格 XML 审计（阻断 `<script>`、`on*`、`<foreignObject>`、`<image>`、外部引用、`DOCTYPE`/实体），放行静态矢量 SVG 并施加 `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; sandbox`。
- **Windows 通知 COM 激活与置前唤醒**：
  - 新增 `desktop/notify_activator_windows.go`：纯 Go 零 CGO 实现 `IClassFactory` 与 `INotificationActivationCallback`，在独立 MTA 线程注册稳定 CLSID `{7E5A9B4C-2D18-4F6E-9A31-5C8B7D4E2F10}`；运行态点击通知由进程内直接唤醒窗口并转发 `OpenMailIntent`，未运行态由 Windows COM 通过 `LocalServer32` 拉起冷启动直达。
  - 更新 `desktop/notify_windows.go`、`launch_intent.go`、`instance_windows.go`、`instance_other.go`、`main.go`、`desktop/build/windows/installer/omnimail-assoc.nsh`：注册并卸载清理 `CustomActivator` 与 `CLSID\...\LocalServer32`，切换 Toast 为 `activationType="foreground"`（保留 `omnimail://` 协议注册并兼容尾斜杠），加固 `raiseNativeWindow` 的 `ShowWindow`、`AttachThreadInput` 与 Z-Order 轻推置前逻辑。
- **测试与文档**：
  - 新增 `desktop/remote_image_sniff_test.go`、`desktop/internal/security/remote_image_proxy_test.go`、`desktop/internal/sysproxy/remote_image_http_test.go`，并更新 `desktop/notify_windows_test.go`、`desktop/launch_intent_test.go`。
  - 同步更新 [架构概览](../../../../../architecture/OVERVIEW.md) 与 [当前状态](../../../../../plans/CURRENT.md)。

## 验证结果

- `task verify` 全量通过：Wails TypeScript 绑定生成、`gofmt`、`prettier`、`eslint`（0 错误）、`tsc`、`vite build`、172 个 Node 用例、36 个文件 73 个 Vitest 用例、`go vet ./...`、全量 `go test ./...`（含原生 WinRT ABI、COM 激活回调生命周期、安全静态 SVG 与恶意 SVG 拦截、AVIF 魔数、空格/双转义 URL 及多 IP 排序单测）与 Windows 开发构建均通过。
- 跨平台编译验证：`GOOS=darwin GOARCH=arm64 go build -tags=purego` 与 `GOOS=linux GOARCH=amd64 go build -tags=purego,gtk3` 通过。
- 全部新增与修改的手写源码文件均 `<= 200` 行。

## 未验证事项

- 未启动 GUI 界面；真实 Windows 11 通知中心点击（前台、最小化、关闭驻留托盘、冷启动未运行）及真实多封含外链图片邮件渲染需由用户安装本次 Alpha 31 后实机复核。

## 本地 Alpha 交付

- 实现分支与提交：`fix/remote-images-and-toast-activation`（`c71db7dbab5132480c995e452677bfc29653e761`，`fix(desktop): 优化外链图片代理兼容性并补齐 Windows 通知 COM 唤醒跳转`）。
- 打包命令：`task package:windows:alpha VERSION=v0.0.2-alpha.31` 构建通过。
- 产物：`dist/release/v0.0.2-alpha.31/OmniMail-windows-Setup-v0.0.2.alpha.31.exe`（8,633,320 字节 / 8.23 MB），产品版本 `v0.0.2-alpha.31`，PE 数字版本 `0.0.2.31`。
- 校验摘要：独立计算 SHA-256 与同目录 `SHA256SUMS.txt` 一致：`047e9b21a88d0b80b25225105003ff62f1957e09dfca2b73cf074170e32c045f`。
- 签名：沿用本机 `CN=OmniMail` 自签名证书（指纹 `9A7EA83575F5CDCA6D3B63EA697E199298E8789D`），未运行安装程序、未推送远端或打标签。

## 关联文档

- [架构概览](../../../../../architecture/OVERVIEW.md) · [当前状态](../../../../../plans/CURRENT.md)
