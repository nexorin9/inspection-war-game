# inspection-war-game

Assessment & Inspection Scenario Simulator — simulates hospital grade assessment and unannounced inspection scenarios from the inspector's perspective, generating lists of most likely overlooked clauses and prioritized remediation suggestions for IT and medical staff to practice.

## Project Overview

This tool helps hospital IT departments and medical affairs personnel prepare for hospital grade assessments and unannounced inspections. The system simulates inspection scenarios from the inspector's perspective, generating lists of most likely overlooked clauses and prioritized remediation suggestions.

### Core Concepts

- **Inspector Perspective**: Simulates real inspector behavior patterns, focusing on high-risk areas
- **Sandbox Simulation**: Practice in a safe environment to discover issues that might be missed during real inspections
- **Ledger-Style Reports**: Assessment reports following Chinese administrative habits, clearly showing remediation priorities

### Technical Features

- **Pure Rule Engine**: No LLM hallucination risk, explainable and reproducible results
- **Dual Mode**: CLI tool (fast practice) + Web interface (visual display)
- **Configurable**: Supports custom inspection types, time limits, and random seeds

## Quick Start

### Installation

```bash
# After cloning, enter the directory
cd inspection-war-game

# Initialize Go module
go mod tidy

# Build CLI tool
go build -o inspection-war-game.exe ./cmd/cli

# Build Web server
go build -o inspection-war-game-web.exe ./cmd/web
```

### CLI Usage

#### Global Options

```
inspection-war-game [command]

Global Options:
  -d, --duration int    Time limit (minutes) (default 120)
  -f, --format string   Output format: text/json/html (default "text")
  -o, --output string   Output file path (optional)
  -s, --seed int        Random seed (0=random)
  -t, --type string     Inspection type: 等级评审/飞检 (default "等级评审")
```

#### simulate Command

Simulates an inspection scenario, generating scenario lists and prioritized remediation suggestions.

```
inspection-war-game simulate [flags]

Examples:
  inspection-war-game simulate
  inspection-war-game simulate --type 等级评审 --duration 120 --seed 42
  inspection-war-game simulate -t 飞检 -d 90 -o result.json -f json

Flags:
  -h, --help   help for simulate
```

**Common Commands:**

```bash
# Basic simulation (grade assessment, 120 minutes)
./inspection-war-game.exe simulate --type 等级评审 --duration 120

# Specify random seed (reproducible results)
./inspection-war-game.exe simulate --type 飞检 --duration 90 --seed 42

# Export JSON report
./inspection-war-game.exe simulate --type 等级评审 --duration 120 --output report.json --format json

# Export HTML report
./inspection-war-game.exe simulate --type 等级评审 --duration 120 --output report.html --format html

# Short parameter syntax
./inspection-war-game.exe simulate -t 飞检 -d 60 -s 100 -f html -o flycheck.html
```

#### list Command

Lists all clauses in the database, supporting various filtering options.

```
inspection-war-game list [flags]

Examples:
  inspection-war-game list
  inspection-war-game list --category 医疗质量
  inspection-war-game list --chapter 第一章
  inspection-war-game list --core
  inspection-war-game list --chapters

Flags:
  -c, --category string   Filter clauses by category
      --chapter string    Filter clauses by chapter
      --chapters          Display clauses grouped by chapter
      --core              Show only core clauses
  -h, --help              help for list
```

**Common Commands:**

```bash
# List all clauses
./inspection-war-game.exe list

# Filter by category
./inspection-war-game.exe list --category 医疗质量

# Filter by chapter
./inspection-war-game.exe list --chapter 第一章

# Show only core clauses
./inspection-war-game.exe list --core

# Display grouped by chapter
./inspection-war-game.exe list --chapters

# Combined filter: core clauses + grouped by chapter
./inspection-war-game.exe list --core --chapters
```

#### report Command

Generates assessment reports based on existing scenarios or clause data.

```
inspection-war-game report [flags]

Examples:
  inspection-war-game report --scenario-id SCEN-001
  inspection-war-game report -f json -o report.json
  inspection-war-game report --format html --output example.html

Flags:
  -c, --category string      Filter clauses by category
      --chapters             Display grouped by chapter
      --core                 Show only core clauses
  -h, --help                 help for report
      --scenario-id string   Scenario ID (for generating specific scenario reports)
```

**Common Commands:**

```bash
# Generate text format report
./inspection-war-game.exe report --scenario-id SCEN-001

# Export JSON format report
./inspection-war-game.exe report -f json -o report.json

# Export HTML format report
./inspection-war-game.exe report --format html --output example.html

# Filter by core clauses and generate report
./inspection-war-game.exe report --core --format html -o core_report.html

# Generate report grouped by chapter
./inspection-war-game.exe report --chapters -f json -o chapters_report.json
```

#### serve Command

Starts the Web server, providing a graphical interface and API.

```
inspection-war-game serve [flags]

Examples:
  inspection-war-game serve
  inspection-war-game serve --port 8080
  inspection-war-game serve -p 9000

Flags:
  -h, --help          help for serve
  -p, --port string   Web server port (default "8080")
```

**Common Commands:**

```bash
# Start Web server (default port 8080)
./inspection-war-game.exe serve

# Start with specified port
./inspection-war-game.exe serve --port 9000

# Short parameter syntax
./inspection-war-game.exe serve -p 9000
```

### Web Interface

After starting the Web server, visit http://localhost:8080

Features:
1. **Clause Browser**: Filter by chapter/category
2. **Simulation Config**: Select inspection type, set time limit
3. **Results Display**: Ledger-style checklist + remediation suggestions + priority ranking

## Project Structure

```
inspection-war-game/
├── cmd/
│   ├── cli/          # CLI tool entry point
│   └── web/          # Web server entry point
├── internal/
│   ├── models/       # Data models
│   ├── clause/       # Clause database
│   ├── engine/       # Scenario generation engine
│   ├── reporter/     # Report generator
│   ├── server/       # Web server
│   ├── config/       # Configuration management
│   └── log/          # Logging
├── web/              # Web frontend resources
├── data/             # Sample data
├── templates/        # Report templates
├── go.mod
└── README.md
```

## Configuration File

Configuration file is located at `data/config.yaml`, containing:

- `inspection_type`: Inspection type (等级评审/飞检)
- `duration_minutes`: Time limit (minutes)
- `random_seed`: Random seed (for result reproducibility)
- `port`: Web server port

## Output Report Guide

### Ledger Report Format

Report contains the following sections:

1. **Scenario Overview**: Inspection type, time, clause count
2. **Clause Priority Ranking**: Sorted by oversight probability
3. **Priority Remediation List**: TOP 10 clauses + remediation suggestions
4. **Statistics Summary**: Pass rate prediction, main risk points

### Priority Score Guide

- 0-0.3: Low risk, good execution
- 0.3-0.6: Medium risk, needs attention
- 0.6-1.0: High risk, prioritize remediation

## Data Source

Clause data is based on "Grade 3 Hospital Assessment Standards (2022 Edition)", containing approximately 61 sections of clauses, covering:

- Chapters 1-4: Hospital qualifications, clinical services, quality safety, etc.

## FAQ

**Q: How to ensure reproducible results?**
A: Use the `--seed` parameter to specify a random seed; the same seed produces the same results.

**Q: Cannot access Web interface?**
A: Check if port is occupied: `lsof -i :8080` or `netstat -ano | findstr :8080`

**Q: How to share exported HTML reports?**
A: HTML files are standalone and can be shared directly via email or file sharing without network access.

## License

MIT License

---

## Support the Author

If you find this project helpful, feel free to buy me a coffee! ☕

![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| Chain | Address |
|-------|---------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
