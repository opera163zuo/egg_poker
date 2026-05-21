# 发布说明

## 当前发布策略

- GitHub Release 继续维护 Windows 64 位 beta 版本。
- 每次 push 会通过 GitHub Actions 自动构建 Windows 64 位和 Linux 64 位产物。
- 发布版本使用 `vYYYY.MM.DD.N-beta`，例如 `v2026.05.22.1-beta`。
- Release 附件上传 Windows 的 `.exe`/`.zip`，以及 Linux 的可执行文件/`.tar.gz`。
- 资源已内嵌到 exe 中，目标电脑不需要额外复制 `assets/` 目录。

## 当前产物

| 文件 | 说明 |
|------|------|
| `release/upgrade_v2026.05.22.1-beta_win64.exe` | Windows 64 位独立运行程序 |
| `release/upgrade_v2026.05.22.1-beta_win64.zip` | 同一程序的 zip 包 |

## 自动构建

`.github/workflows/build.yml` 会在每次 push 后运行：

- Windows：运行测试，生成 `upgrade_<version>_win64.exe` 和 `.zip`。
- Linux：安装 Ebitengine 所需依赖，运行测试，生成 `upgrade_<version>_linux64` 和 `.tar.gz`。
- 产物会上传到对应 GitHub Actions 运行记录的 Artifacts 中。

## 运行要求

- Windows 10 或更新版本
- 64 位系统

## 自行编译

```powershell
go test -timeout 60s ./...
go build -ldflags="-s -w -X main.Version=v2026.05.22.1-beta" -o release/upgrade_v2026.05.22.1-beta_win64.exe .
powershell -NoProfile -Command "Compress-Archive -LiteralPath 'release/upgrade_v2026.05.22.1-beta_win64.exe' -DestinationPath 'release/upgrade_v2026.05.22.1-beta_win64.zip' -Force"
```

也可以直接运行：

```powershell
.\build.bat v2026.05.22.1-beta
```

## GitHub Release

发布页使用同名 tag，例如 `v2026.05.22.1-beta`，并勾选 pre-release。
