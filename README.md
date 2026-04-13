# inspection-war-game

评审检查场景沙盘推演器 — 以检查官视角模拟等级评审/飞检现场，生成最可能被遗漏的条款清单和优先整改建议，供信息科和医务科演练使用。

## 项目介绍

本工具旨在帮助医院信息科和医务科人员准备等级评审和飞行检查。系统以检查官视角，模拟检查场景，生成最可能被遗漏的条款清单和优先整改建议。

### 核心概念

- **检查官视角**：模拟真实检查人员的行为模式，重点关注高风险区域
- **沙盘推演**：在安全环境下演练，发现真实检查时可能遗漏的问题
- **Ledger式报告**：符合中式台账表达习惯的评估报告，直观呈现整改优先级

### 技术特点

- **纯规则引擎**：无 LLM 幻觉风险，输出结果可解释、可复现
- **双模式**：CLI 工具（快速演练）+ Web 界面（可视化展示）
- **可配置**：支持自定义检查类型、时间限制、随机种子

## 快速开始

### 安装

```bash
# 克隆项目后，进入目录
cd inspection-war-game

# 初始化 Go module
go mod tidy

# 构建 CLI 工具
go build -o inspection-war-game.exe ./cmd/cli

# 构建 Web 服务
go build -o inspection-war-game-web.exe ./cmd/web
```

### CLI 使用

#### 全局选项

```
inspection-war-game [command]

全局选项：
  -d, --duration int    时间限制（分钟） (default 120)
  -f, --format string   输出格式：text/json/html (default "text")
  -o, --output string   输出文件路径（可选）
  -s, --seed int        随机种子（0=随机）
  -t, --type string     检查类型：等级评审/飞检 (default "等级评审")
```

#### simulate 子命令

模拟检查场景，生成场景清单和优先整改建议。

```
inspection-war-game simulate [flags]

示例：
  inspection-war-game simulate
  inspection-war-game simulate --type 等级评审 --duration 120 --seed 42
  inspection-war-game simulate -t 飞检 -d 90 -o result.json -f json

Flags:
  -h, --help   help for simulate
```

**常用命令示例：**

```bash
# 基本模拟（等级评审，120分钟）
./inspection-war-game.exe simulate --type 等级评审 --duration 120

# 指定随机种子（可复现结果）
./inspection-war-game.exe simulate --type 飞检 --duration 90 --seed 42

# 导出 JSON 报告
./inspection-war-game.exe simulate --type 等级评审 --duration 120 --output report.json --format json

# 导出 HTML 报告
./inspection-war-game.exe simulate --type 等级评审 --duration 120 --output report.html --format html

# 短参数写法
./inspection-war-game.exe simulate -t 飞检 -d 60 -s 100 -f html -o flycheck.html
```

#### list 子命令

列出条款数据库中的所有条款，支持多种筛选方式。

```
inspection-war-game list [flags]

示例：
  inspection-war-game list
  inspection-war-game list --category 医疗质量
  inspection-war-game list --chapter 第一章
  inspection-war-game list --core
  inspection-war-game list --chapters

Flags:
  -c, --category string   按类别筛选条款
      --chapter string    按章节筛选条款
      --chapters          按章节分组显示
      --core              仅显示核心条款
  -h, --help              help for list
```

**常用命令示例：**

```bash
# 列出所有条款
./inspection-war-game.exe list

# 按类别筛选条款
./inspection-war-game.exe list --category 医疗质量

# 按章节筛选条款
./inspection-war-game.exe list --chapter 第一章

# 仅显示核心条款
./inspection-war-game.exe list --core

# 按章节分组显示
./inspection-war-game.exe list --chapters

# 组合筛选：核心条款 + 按章节分组
./inspection-war-game.exe list --core --chapters
```

#### report 子命令

根据已有场景或条款数据生成评估报告。

```
inspection-war-game report [flags]

示例：
  inspection-war-game report --scenario-id SCEN-001
  inspection-war-game report -f json -o report.json
  inspection-war-game report --format html --output example.html

Flags:
  -c, --category string      按类别筛选条款
      --chapters             按章节分组显示
      --core                 仅显示核心条款
  -h, --help                 help for report
      --scenario-id string   场景ID（用于生成特定场景报告）
```

**常用命令示例：**

```bash
# 生成文本格式报告
./inspection-war-game.exe report --scenario-id SCEN-001

# 导出 JSON 格式报告
./inspection-war-game.exe report -f json -o report.json

# 导出 HTML 格式报告
./inspection-war-game.exe report --format html --output example.html

# 按核心条款筛选生成报告
./inspection-war-game.exe report --core --format html -o core_report.html

# 按章节分组生成报告
./inspection-war-game.exe report --chapters -f json -o chapters_report.json
```

#### serve 子命令

启动Web服务，提供图形界面和API接口。

```
inspection-war-game serve [flags]

示例：
  inspection-war-game serve
  inspection-war-game serve --port 8080
  inspection-war-game serve -p 9000

Flags:
  -h, --help          help for serve
  -p, --port string   Web服务端口 (default "8080")
```

**常用命令示例：**

```bash
# 启动 Web 服务（默认端口 8080）
./inspection-war-game.exe serve

# 指定端口启动
./inspection-war-game.exe serve --port 9000

# 短参数写法
./inspection-war-game.exe serve -p 9000
```

### Web 界面

启动 Web 服务后，访问 http://localhost:8080

功能：
1. **条款浏览**：支持按章节/类别筛选
2. **模拟配置**：选择检查类型、设置时间限制
3. **结果展示**：Ledger 式清单 + 整改建议 + 优先级排行榜

## 项目结构

```
inspection-war-game/
├── cmd/
│   ├── cli/          # CLI 工具入口
│   └── web/          # Web 服务入口
├── internal/
│   ├── models/       # 数据模型
│   ├── clause/       # 条款数据库
│   ├── engine/       # 场景生成引擎
│   ├── reporter/     # 报告生成器
│   ├── server/       # Web 服务器
│   ├── config/       # 配置管理
│   └── log/          # 日志记录
├── web/              # Web 前端资源
├── data/             # 示例数据
├── templates/        # 报告模板
├── go.mod
└── README.md
```

## 配置文件说明

配置文件位于 `data/config.yaml`，包含以下配置项：

- `inspection_type`：检查类型（等级评审/飞检）
- `duration_minutes`：时间限制（分钟）
- `random_seed`：随机种子（用于结果复现）
- `port`：Web 服务端口

## 输出报告解读

### Ledger 报告格式

报告包含以下部分：

1. **场景总览**：检查类型、时间、条款数
2. **条款优先级排行榜**：按遗漏概率排序
3. **优先整改清单**：TOP 10 条款 + 整改建议
4. **统计摘要**：通过率预测、主要风险点

### 优先级评分说明

- 0-0.3：低风险，执行良好
- 0.3-0.6：中风险，需关注
- 0.6-1.0：高风险，优先整改

## 数据来源

条款数据基于《三级医院评审标准（2022年版）》，包含约61节条款，涵盖：

- 第一章 至 第四章：医院资质、临床服务、质量安全等

## 常见问题

**Q: 如何保证结果可复现？**
A: 使用 `--seed` 参数指定随机种子，相同种子产生相同结果。

**Q: Web 界面无法访问？**
A: 检查端口是否被占用：`lsof -i :8080` 或 `netstat -ano | findstr :8080`

**Q: 报告导出的 HTML 如何分享？**
A: HTML 文件为独立文件，可直接通过邮件或文件共享发送，无需网络。

## 许可证

MIT License

---

## 支持作者

如果您觉得这个项目对您有帮助，欢迎打赏支持！
Wechat:gdgdmp
![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| 币种 | 地址 |
|------|------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
