; OmniMail 安装向导双语文案（简体中文 / English，适配双轨版本与多工作空间架构）

!if "${APP_CHANNEL}" == "beta"
  LangString WELCOME_TITLE ${LANG_SIMPCHINESE} "欢迎使用 OmniMail ${APP_VERSION}（Beta 测试版）安装向导"
  LangString WELCOME_TITLE ${LANG_ENGLISH} "Welcome to OmniMail ${APP_VERSION} (Beta) Setup"

  LangString WELCOME_TEXT ${LANG_SIMPCHINESE} "即将安装 OmniMail ${APP_VERSION}（Beta 测试版）。$\r$\n$\r$\n• 开源本地存储：无需注册账号，工作空间彼此独立，登录信息由系统加密保存。$\r$\n• 程序与数据分离：升级或重装不会覆盖本地邮件。$\r$\n$\r$\n【Beta 测试版提示】此版本用于体验新功能，升级前建议先在“设置 → 存储与数据”备份数据。点击“下一步”继续。"
  LangString WELCOME_TEXT ${LANG_ENGLISH} "This wizard will install OmniMail ${APP_VERSION} (Beta Channel).$\r$\n$\r$\n• Local-first & open source: No cloud account required, separate local profiles, and Windows-encrypted credentials.$\r$\n• Separate storage: Upgrading or reinstalling will not overwrite your local mail data.$\r$\n$\r$\n[Beta Notice] This build is for early feature testing. Before upgrading from an older version, please verify your backup in Settings → Storage & Data. Click Next to continue."
!else
  LangString WELCOME_TITLE ${LANG_SIMPCHINESE} "欢迎使用 OmniMail ${APP_VERSION} 安装向导"
  LangString WELCOME_TITLE ${LANG_ENGLISH} "Welcome to OmniMail ${APP_VERSION} Setup"

  LangString WELCOME_TEXT ${LANG_SIMPCHINESE} "即将安装 OmniMail ${APP_VERSION} 多账户桌面邮件客户端。$\r$\n$\r$\n• 本地存储：无需注册账号，各工作空间独立保存邮件、附件缓存和加密登录信息。$\r$\n• 程序与数据分离：升级或重装不会影响本地邮件数据。$\r$\n$\r$\n安装前建议先关闭正在运行的 OmniMail，点击“下一步”继续。"
  LangString WELCOME_TEXT ${LANG_ENGLISH} "This wizard will install OmniMail ${APP_VERSION}, an open-source multi-account desktop email workspace.$\r$\n$\r$\n• Local-first: No cloud account required. Each local profile keeps its own mail database, offline attachment cache, and Windows-encrypted credentials.$\r$\n• Separate storage: Future upgrades or reinstalls will not erase or modify your mail data.$\r$\n$\r$\nWe recommend closing OmniMail if it is running. Click Next to continue."
!endif

LangString MSG_WIN10_X64_ONLY ${LANG_SIMPCHINESE} "OmniMail 仅支持 64 位 Windows 10 或 Windows 11 操作系统。"
LangString MSG_WIN10_X64_ONLY ${LANG_ENGLISH} "OmniMail requires a 64-bit edition of Windows 10 or Windows 11."

LangString MSG_WEBVIEW2_MISSING ${LANG_SIMPCHINESE} "未检测到 Microsoft Edge WebView2 运行时组件。$\r$\n$\r$\nOmniMail 需要该组件来显示桌面界面。点击“是”可在默认浏览器中打开微软官方下载页并继续安装；点击“否”直接继续安装；点击“取消”退出向导。"
LangString MSG_WEBVIEW2_MISSING ${LANG_ENGLISH} "Microsoft Edge WebView2 Runtime was not detected.$\r$\n$\r$\nOmniMail needs this component to display its desktop interface. Click Yes to open Microsoft's official download page and continue setup, No to continue without opening, or Cancel to abort."

LangString MSG_APP_RUNNING ${LANG_SIMPCHINESE} "检测到 OmniMail 正在运行（可能最小化在右下角系统托盘中）。$\r$\n$\r$\n为避免文件被占用或影响本地邮件数据库，请先关闭程序：$\r$\n• 点击“是”：由向导尝试关闭正在运行的 OmniMail 并继续$\r$\n• 点击“否”：我已手动关闭，重新检测$\r$\n• 点击“取消”：取消本次操作"
LangString MSG_APP_RUNNING ${LANG_ENGLISH} "OmniMail is currently running (possibly minimized to the system tray).$\r$\n$\r$\nTo avoid file conflicts or mail database issues, please close it first:$\r$\n• Click Yes to close OmniMail and continue$\r$\n• Click No to check again after closing it manually$\r$\n• Click Cancel to abort"

LangString TITLE_SecCore ${LANG_SIMPCHINESE} "OmniMail 核心程序（必选）"
LangString TITLE_SecCore ${LANG_ENGLISH} "OmniMail Core Application (Required)"

LangString TITLE_SecDesktop ${LANG_SIMPCHINESE} "创建桌面快捷方式"
LangString TITLE_SecDesktop ${LANG_ENGLISH} "Create Desktop Shortcut"

LangString TITLE_SecStartMenu ${LANG_SIMPCHINESE} "创建开始菜单快捷方式"
LangString TITLE_SecStartMenu ${LANG_ENGLISH} "Create Start Menu Shortcuts"

LangString TITLE_SecAutostart ${LANG_SIMPCHINESE} "登录 Windows 时自动启动"
LangString TITLE_SecAutostart ${LANG_ENGLISH} "Launch automatically on Windows login"

LangString TITLE_SecSilentTray ${LANG_SIMPCHINESE} "开机启动时最小化到托盘"
LangString TITLE_SecSilentTray ${LANG_ENGLISH} "Start silently minimized to system tray on login"

LangString TITLE_SecProtocols ${LANG_SIMPCHINESE} "关联 mailto: 协议与 .eml / .ics 文件并注册为系统可选默认邮件客户端"
LangString TITLE_SecProtocols ${LANG_ENGLISH} "Associate mailto: & .eml / .ics and register as optional default mail client"

LangString DESC_SecCore ${LANG_SIMPCHINESE} "安装 OmniMail 主程序与图标资源（必选组件，覆盖升级时会保留全部工作空间与邮件数据）。"
LangString DESC_SecCore ${LANG_ENGLISH} "Install OmniMail core binary and resources (required; upgrades preserve all local profiles and mail data)."

LangString DESC_SecDesktop ${LANG_SIMPCHINESE} "在当前桌面创建 OmniMail 启动快捷方式。"
LangString DESC_SecDesktop ${LANG_ENGLISH} "Create an OmniMail shortcut on the Desktop."

LangString DESC_SecStartMenu ${LANG_SIMPCHINESE} "在开始菜单创建 OmniMail 快捷方式与卸载入口。"
LangString DESC_SecStartMenu ${LANG_ENGLISH} "Create OmniMail shortcuts and an uninstall entry in the Windows Start Menu."

LangString DESC_SecAutostart ${LANG_SIMPCHINESE} "写入当前用户启动项，登录 Windows 后自动启动 OmniMail 并同步邮件。"
LangString DESC_SecAutostart ${LANG_ENGLISH} "Add a startup entry for the current user so OmniMail launches and syncs mail automatically on sign-in."

LangString DESC_SecSilentTray ${LANG_SIMPCHINESE} "开机自动启动时直接最小化到系统托盘，不弹出主窗口，避免打断当前工作。"
LangString DESC_SecSilentTray ${LANG_ENGLISH} "When launched at sign-in, stay minimized to the system tray without opening the main window."

LangString DESC_SecProtocols ${LANG_SIMPCHINESE} "注册 mailto:、.eml、.ics 打开方式及系统可选默认邮件客户端（不会更改现有默认应用）。"
LangString DESC_SecProtocols ${LANG_ENGLISH} "Register mailto:, .eml, and .ics associations as an optional default mail client without changing your current defaults."

LangString DATADIR_TITLE ${LANG_SIMPCHINESE} "选择本地数据存储位置"
LangString DATADIR_TITLE ${LANG_ENGLISH} "Choose Local Data Storage Directory"

LangString DATADIR_SUBTITLE ${LANG_SIMPCHINESE} "工作空间与程序目录分开存放，建议选择非系统盘（如 D:\OmniMailData）以节省 C 盘空间"
LangString DATADIR_SUBTITLE ${LANG_ENGLISH} "Keep local profiles separate from program files (a non-system drive such as D:\OmniMailData is recommended to save C: space)"

LangString DATADIR_INFO ${LANG_SIMPCHINESE} "工作空间、邮件数据、附件缓存和登录信息都会保存在此，与程序目录分开存放。后续也可在“设置 → 存储与数据”中迁移："
LangString DATADIR_INFO ${LANG_ENGLISH} "All local profiles, mail databases, attachment caches, and encrypted credentials are stored here, separate from the program directory. You can move this folder later in Settings → Storage & Data:"

LangString DATADIR_LABEL ${LANG_SIMPCHINESE} "本地数据目录（可改为 D:\OmniMailData 等独立位置）："
LangString DATADIR_LABEL ${LANG_ENGLISH} "Local data directory (e.g., D:\OmniMailData):"

LangString DATADIR_BROWSE ${LANG_SIMPCHINESE} "浏览(&B)..."
LangString DATADIR_BROWSE ${LANG_ENGLISH} "Browse(&B)..."

LangString DATADIR_BROWSE_PROMPT ${LANG_SIMPCHINESE} "请选择存放 OmniMail 工作空间与邮件缓存的文件夹："
LangString DATADIR_BROWSE_PROMPT ${LANG_ENGLISH} "Select the folder for OmniMail local profiles and mail cache:"

LangString DATADIR_SPACE_PREFIX ${LANG_SIMPCHINESE} "目标分区可用空间："
LangString DATADIR_SPACE_PREFIX ${LANG_ENGLISH} "Available space on target drive: "

LangString DATADIR_SPACE_UNKNOWN ${LANG_SIMPCHINESE} "请输入有效的本地文件夹路径（例如 D:\OmniMailData）以查询可用空间"
LangString DATADIR_SPACE_UNKNOWN ${LANG_ENGLISH} "Please enter a valid local folder path (e.g., D:\OmniMailData) to check available space"

LangString DATADIR_ERR_EMPTY ${LANG_SIMPCHINESE} "数据文件夹不能为空，且必须是有效的完整本地文件夹路径（例如 D:\OmniMailData）。"
LangString DATADIR_ERR_EMPTY ${LANG_ENGLISH} "Data folder cannot be empty and must be a valid full local folder path (e.g., D:\OmniMailData)."

LangString DATADIR_ERR_SAME ${LANG_SIMPCHINESE} "数据存储目录不能等于程序安装目录或位于其子目录下，请选择相互独立的文件夹。"
LangString DATADIR_ERR_SAME ${LANG_ENGLISH} "Data directory cannot be identical to or inside the program installation directory. Please choose a separate folder."

LangString DATADIR_ERR_SYSTEM ${LANG_SIMPCHINESE} "请勿将邮件数据直接存放在磁盘根目录或系统目录（如 Windows、Program Files）中，请指定独立的子文件夹（如 D:\OmniMailData）。"
LangString DATADIR_ERR_SYSTEM ${LANG_ENGLISH} "Do not store mail data directly in a drive root or system directory (such as Windows or Program Files). Please choose a dedicated subfolder (e.g., D:\OmniMailData)."

LangString DATADIR_ERR_UNWRITABLE ${LANG_SIMPCHINESE} "当前用户对该目标目录没有写入权限，或路径无效。请更换其他可写文件夹（如 D:\OmniMailData）。"
LangString DATADIR_ERR_UNWRITABLE ${LANG_ENGLISH} "The current user does not have write permission to this directory, or the path is invalid. Please choose another writable folder (e.g., D:\OmniMailData)."

LangString DATADIR_WARN_LOWSPACE ${LANG_SIMPCHINESE} "检测到目标分区可用空间不足 500 MB，同步大量邮件与附件时可能占满磁盘。$\r$\n$\r$\n是否仍要继续使用该目录？"
LangString DATADIR_WARN_LOWSPACE ${LANG_ENGLISH} "The target drive has less than 500 MB of free space. Syncing many emails and attachments may fill the disk.$\r$\n$\r$\nContinue using this directory anyway?"

LangString FINISH_SUMMARY_TEXT ${LANG_SIMPCHINESE} "OmniMail ${APP_DISPLAY_TITLE_ZH} 已成功安装到你的计算机。$\r$\n$\r$\n• 程序安装目录：$INSTDIR$\r$\n• 本地数据目录：$SelectedDataDir$\r$\n$\r$\n点击“完成”退出安装向导。"
LangString FINISH_SUMMARY_TEXT ${LANG_ENGLISH} "OmniMail ${APP_DISPLAY_TITLE} has been installed on your computer.$\r$\n$\r$\n• Program Folder: $INSTDIR$\r$\n• Local Data Folder: $SelectedDataDir$\r$\n$\r$\nClick Finish to close Setup."

LangString FINISH_RUN_TEXT ${LANG_SIMPCHINESE} "立即启动 OmniMail"
LangString FINISH_RUN_TEXT ${LANG_ENGLISH} "Launch OmniMail now"

LangString UNINST_DATA_TITLE ${LANG_SIMPCHINESE} "安全卸载与工作空间数据保护"
LangString UNINST_DATA_TITLE ${LANG_ENGLISH} "Safe Uninstall & Local Profile Data Protection"

LangString UNINST_DATA_SUBTITLE ${LANG_SIMPCHINESE} "默认保留所有工作空间、本地邮件与登录信息，避免误删重要数据"
LangString UNINST_DATA_SUBTITLE ${LANG_ENGLISH} "All local profiles, mail databases, and encrypted credentials are preserved by default to avoid accidentally deleting important mail"

LangString UNINST_DATA_DESC ${LANG_SIMPCHINESE} "向导将移除 OmniMail 应用程序、快捷方式以及协议与文件关联。若计划重装、升级或保留历史邮件，请勿勾选下方选项："
LangString UNINST_DATA_DESC ${LANG_ENGLISH} "Setup will remove OmniMail program files, shortcuts, and file/protocol associations. Leave the checkbox below UNCHECKED if you plan to reinstall, upgrade, or keep your mail history:"

LangString UNINST_DATA_CHECKBOX ${LANG_SIMPCHINESE} "同时删除本地邮件数据、工作空间与登录信息（不可恢复）"
LangString UNINST_DATA_CHECKBOX ${LANG_ENGLISH} "Also permanently delete local mail data, profiles, and encrypted credentials (irreversible)"

LangString UNINST_DATA_CURRENT ${LANG_SIMPCHINESE} "当前本地数据目录："
LangString UNINST_DATA_CURRENT ${LANG_ENGLISH} "Current local data directory:"

LangString UNINST_CONFIRM_PURGE ${LANG_SIMPCHINESE} "【确认删除】你已勾选同时删除本地邮件数据与登录信息：$\r$\n$UninstDataDir$\r$\n$\r$\n删除后，离线邮件、规则与本地设置将无法恢复，确定要一并删除吗？"
LangString UNINST_CONFIRM_PURGE ${LANG_ENGLISH} "[Confirm Deletion] You chose to delete local mail data and encrypted credentials in:$\r$\n$UninstDataDir$\r$\n$\r$\nOffline mail, rules, and local settings cannot be recovered after deletion. Are you sure?"
