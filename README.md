# 🚽 AI Control (IoT-Hub) · 家庭智能物联网平台与健康监测系统

<p align="center">
  <img src="web-admin/public/favicon.svg" width="80" height="80" alt="AI Control Logo" />
</p>

<p align="center">
  <strong>高内聚、低耦合、支持无限泛化的家庭私有物联云边端一体化系统</strong><br>
  首期落地：基于 ESP32 + 毫米波/PIR 红外传感的智能卫生间占用监测与如厕时序行为（大便/小便）自动识别分析
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat&logo=go" alt="Go" />
  <img src="https://img.shields.io/badge/Gin-v1.12-008080?style=flat" alt="Gin" />
  <img src="https://img.shields.io/badge/React-18.3-61DAFB?style=flat&logo=react" alt="React" />
  <img src="https://img.shields.io/badge/Vue-3.x-4FC08D?style=flat&logo=vue.js" alt="Vue" />
  <img src="https://img.shields.io/badge/MQTT-v5.0-660066?style=flat&logo=mqtt" alt="MQTT" />
  <img src="https://img.shields.io/badge/ESP32-C3%2FS3-E7352C?style=flat&logo=espressif" alt="ESP32" />
  <img src="https://img.shields.io/badge/Docker-Compose-2496ED?style=flat&logo=docker" alt="Docker" />
</p>

---

## 📖 项目简介

**AI Control (IoT-Hub)** 是一套完整的家庭私有物联网（IoT）平台解决方案，旨在打通**硬件端（Edge/Firmware） ➔ 消息总线（MQTT Broker） ➔ 后端微服务（Golang Core） ➔ Web 控制台（React） ➔ 移动端小程序（Uni-app）** 全链路。

### 🌟 核心特性
1. **智能时序行为识别**：通过带防抖的有限状态机（FSM）与持续时间（Duration）窗口算法，自动过滤误触/路过（Glance），精准推断并区分**小便（Pee）**与**大便（Poop）**。
2. **多模态低功耗硬件**：支持 ESP32-C3 结合微型红外 PIR + 毫米波雷达（HLK-LD2410C），支持 USB Type-C 与锂电池双供电自动无缝切换与电量采集。
3. **高可用降级引擎**：Go 后端支持 PostgreSQL / Redis；在无外部依赖环境下，自动平滑降级到内嵌 **SQLite** 与进程内内存状态缓存，开箱即用。
4. **全链路实时推流**：内置 WebSocket 实时广播，卫生间占用状态与时长秒级同步至大屏与手机端。
5. **AI 友好型知识与 Agent 技能**：内置专属 AI Coding Agent 研发技能（`.agents/skills/go-mid-platform-dev`）与代码知识图谱规范，支持大模型辅助理解架构与中台自动化代码生成。

---

## 🏗️ 系统架构

```mermaid
flowchart TD
    subgraph Edge["1. 边缘硬件层 (Edge / Sensor)"]
        ESP["ESP32-C3 Sensor<br>(AM312 PIR + LD2410C 雷达)"]
        Sim["Sensor Simulator<br>(Go 模拟器)"]
    end

    subgraph Broker["2. 通信与消息总线 (Broker)"]
        EMQX["EMQX / Mosquitto MQTT Broker<br>(Port: 1883)"]
    end

    subgraph Backend["3. 后端服务层 (Golang Core)"]
        MQTT_Sub["MQTT Client & Topic Dispatcher"]
        FSM["时序防抖与行为状态机 (FSM)"]
        Gin_API["Gin RESTful API & WebSocket Push"]
        DB_Layer["GORM (PostgreSQL / SQLite 降级)"]
    end

    subgraph Clients["4. 用户终端应用 (Clients)"]
        WebAdmin["Web 管理看板<br>(React + Vite + TailwindCSS)"]
        MiniApp["移动端 / 微信小程序<br>(Uni-app Vue3 + TypeScript)"]
    end

    ESP -- "iot/toilet_sensor/{id}/up" --> EMQX
    Sim -- "iot/toilet_sensor/{id}/up" --> EMQX
    EMQX --> MQTT_Sub
    MQTT_Sub --> FSM
    FSM --> DB_Layer
    FSM -- "WS /ws/v1/live" --> WebAdmin
    FSM -- "WS /ws/v1/live" --> MiniApp
    Gin_API <--> WebAdmin
    Gin_API <--> MiniApp
```

---

## 📂 项目结构

```text
ai_control/
├── backend/                   # Go 核心后端服务 (Gin + GORM + MQTT + WebSocket)
│   ├── cmd/server/            # 服务启动入口 main.go
│   ├── config.yaml            # 配置文件 (数据库/Redis/MQTT/算法阈值)
│   └── internal/
│       ├── auth/              # JWT 鉴权与 Bcrypt 密码哈希
│       ├── config/            # 配置映射结构体
│       ├── database/          # GORM 数据库初始化与自适应降级 (PostgreSQL/SQLite)
│       ├── engine/            # 如厕时序状态机 (FSM) 与行为判定算法
│       ├── handler/           # Gin HTTP Handler 与 WebSocket Hub
│       ├── model/             # 实体模型 (User, Device, ToiletRecord, SysConfig)
│       ├── mqtt/              # Paho MQTT 客户端与上报消费逻辑
│       ├── router/            # RESTful API 路由定义
│       └── service/           # 业务逻辑编排 (DeviceService, ToiletService)
│
├── web-admin/                 # Web 管理控制台 (React 18 + Vite + TailwindCSS + Lucide Icons)
│   ├── src/                   # 实时马桶状态卡片、24h趋势热力分布、设备列表、阈值配置
│   └── package.json
│
├── miniapp/                   # 移动端 / 小程序 (Uni-app Vue3 + Vite + Pinia)
│   ├── src/pages/             # 首页状态、排便时间轴日记 (Poop Tracker)、统计图表
│   └── manifest.json
│
├── firmware/                  # 硬件端代码与接线指导
│   ├── toilet_sensor/         # ESP32-C3 Arduino C++ 传感器固件 (.ino)
│   └── schematics/            # 硬件接线与采购 BOM 指南 (WIRING_GUIDE.md)
│
├── simulator/                 # Go 传感器模拟器 (可一键模拟有人/无人与大/小便上报)
├── docs/                      # 需求设计 PRD 与系统架构文档
├── .agents/skills/            # Go 中台开发 AI Agent 专属技能 (go-mid-platform-dev)
├── docker-compose.yml         # 一键编排 EMQX / PostgreSQL / Redis
└── README.md                  # 本项目说明文档
```

---

## ⚡ 快速启动指南

### 1. 启动基础设施 (可选)
项目自带一键 Docker Compose 编排环境：
```bash
docker-compose up -d
```
> **提示**：若本地未安装 Docker，后端将自动降级使用内置 SQLite (`iot_hub.db`) 与内存缓存，无需额外配置即可启动！

### 2. 启动 Go 后端服务
```bash
cd backend
go run cmd/server/main.go
```
服务将在 `http://localhost:8080` 启动，包含：
- 健康检查：`GET http://localhost:8080/ping`
- 实时 WebSocket：`ws://localhost:8080/ws/v1/live`
- 业务 API 根路径：`http://localhost:8080/api/v1`

### 3. 启动 Web 管理前端
```bash
cd web-admin
npm install
npm run dev
```
打开浏览器访问 `http://localhost:5173`。

### 4. 运行传感器模拟器（进行联调测试）
在不连接实体硬件的情况下，可通过模拟器模拟传感器上报：
```bash
cd simulator
go run main.go
```
按控制台提示键入指令即可模拟“有人进入马桶区域”、“小便离开（持续 45 秒）”、“大便离开（持续 300 秒）”等事件。

---

## 📊 大小便分类算法

系统基于有效占用时间窗口 $T$ 自动分类：

| 行为分类 | 持续时间 ($T$) 阈值 | 行为说明 |
| :--- | :--- | :--- |
| **路过 / 误触 (GLANCE)** | $T < 15\text{s}$ | 洗手、取物或传感器波动，自动记录但不计入如厕行为 |
| **小便 / 排尿 (PEE)** | $15\text{s} \le T < 150\text{s}$ | 站立/坐式快速排尿，通常 30s~90s |
| **大便 / 排便 (POOP)** | $T \ge 150\text{s}$ | 正常排便，通常 3 分钟以上 |
| **超时告警 (TIMEOUT)** | $T \ge 30\text{min}$ | 疑似久坐晕厥或老人跌倒，触发系统安全告警 |

---

## 🤖 AI Coding & Agent 赋能

本项目配置了完整的 **AI Agent 规范与 Skill**（位于 [`.agents/skills/go-mid-platform-dev/`](.agents/skills/go-mid-platform-dev/SKILL.md)），支持让大模型（如 Antigravity、Claude、DeepSeek）：
1. 遵循标准中台架构（`Handler` ➔ `Service` ➔ `Repository` ➔ `Model`）进行安全代码迭代；
2. 检索项目中现有黄金范式（Golden Reference）以保持代码风格完全统一；
3. 执行代码修改后的自动化静态检查与编译自验闭环（`go fmt` / `go vet` / `go test` / `go build`）。

---

## 📄 开源许可证

本项目基于 [MIT License](LICENSE) 开源。
