# Windows 本机开发环境配置

状态 Completed

需求为配置 OmniMail 完整开发环境。本记录仅涉及 android 端的工具、依赖及本机配置。

当前缺少 JDK 和 Android SDK。准备 JDK 21、SDK 35、Build Tools 与平台工具，写入本机 SDK 路径，使用仓库 Wrapper 执行 task android:verify 并检查 Debug APK。

关联文档 [构建指南](../../../../../development/BUILD.md) 。

项目 PowerShell 脚本在当前会话中加载 Temurin JDK 21、Android SDK 35、Build Tools 35.0.0 和 Platform Tools 37.0.3。已写入本机 android/local.properties，并使用 Gradle Wrapper 8.14.5。

task android:verify 通过。数据层 53 项、应用层 8 项单测全部通过，契约模块无测试源码。Lint 有 0 项错误、26 项警告。Gradle 对 SDK XML v4 给出了版本兼容提示。Debug APK 已生成，核对包名 app.omnimail.android、目标 API 35 和签名通过。

真机运行与发布打包未执行。

本机工具链和构建结果已核验，本次归档开发环境验证记录。
