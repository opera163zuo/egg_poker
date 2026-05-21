# 发布说明

## 当前发布策略

- GitHub Release 维护 Windows 64 位 beta 版本。
- 发布版本使用 `vYYYY.MM.DD.N-beta`，例如 `v2026.05.22.1-beta`。
- Windows 产物命名为 `egg_poker_<version>_win64.exe` 和 `.zip`。
- 资源已内嵌到 exe 中，目标电脑不需要额外复制 `assets/` 目录。

## 当前产物命名

| 文件 | 说明 |
|------|------|
| `release/egg_poker_v2026.05.22.1-beta_win64.exe` | Windows 64 位独立运行程序 |
| `release/egg_poker_v2026.05.22.1-beta_win64.zip` | 同一程序的 zip 包 |

## 运行要求

- Windows 10 或更新版本
- 64 位系统

## 自行编译

```powershell
go test -timeout 60s ./...
go build -ldflags="-s -w -X main.Version=v2026.05.22.1-beta" -o release/egg_poker_v2026.05.22.1-beta_win64.exe .
powershell -NoProfile -Command "Compress-Archive -LiteralPath 'release/egg_poker_v2026.05.22.1-beta_win64.exe' -DestinationPath 'release/egg_poker_v2026.05.22.1-beta_win64.zip' -Force"
```

也可以直接运行：

```powershell
.\build.bat v2026.05.22.1-beta
```
