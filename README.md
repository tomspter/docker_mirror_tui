# Docker 镜像源选择器 TUI

使用 bubbletea 构建的 Docker 镜像源选择器，可以从 YAML 文件读取镜像源列表并提供交互式选择界面。

## 功能特性

- 从 YAML 文件读取 Docker 镜像源列表
- 交互式终端界面 (TUI)
- 支持多选镜像源
- 显示镜像源的名称、URL 和所属国家
- 支持键盘导航和选择操作

## 使用方法

### 运行程序

```bash
go run main.go
```

### 键盘快捷键

- `↑/↓` - 导航列表
- `空格` - 选择/取消选择镜像源
- `Enter` - 确认选择并显示结果
- `Esc` - 退出程序或返回列表
- `Ctrl+C` - 退出程序

### YAML 文件格式

程序会读取 `mirrors.yaml` 文件，格式如下：

```yaml
mirrors:
  - name: "Docker Hub"
    url: "https://registry-1.docker.io"
    country: "Global"
  - name: "阿里云镜像加速"
    url: "https://hub-mirror.c.163.com"
    country: "China"
```

## 依赖项

- Go 1.18+
- bubbletea TUI 框架
- YAML 解析库

安装依赖：

```bash
go mod tidy
```

## 输出示例

选择完成后，程序会显示已选择的镜像源信息：

```
已选择的镜像源：
1. 阿里云镜像加速 (China)
   URL: https://hub-mirror.c.163.com
2. 网易云镜像 (China)
   URL: https://hub.c.163.com
```