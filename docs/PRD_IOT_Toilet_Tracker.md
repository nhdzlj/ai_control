# 家庭可扩展物联网平台（IoT-Hub）与如厕健康监测系统
## 需求与系统架构设计文档 (PRD & System Architecture)

---

## 1. 项目背景与目标

本项目旨在构建一个**高内聚、低耦合、支持未来无限扩展的家庭私有物联网（IoT）云边端一体化平台**。
首期落地的应用场景为 **「智能卫生间/如厕健康助手」**：
- 通过低功耗红外/人体存在传感器采集卫生间马桶区域的人体占用状态；
- 基于精准的状态机时序与持续时间算法，自动识别并记录每天的上厕所时间、频次，并智能区分**大便（排便）**与**小便（排尿）**；
- 支持硬件端 **USB插电与锂电池充电双供电自动无缝切换**；
- 平台架构采用通用的**物模型（TSL）**驱动设计，支持后续平滑接入温湿度、门窗磁、智能插座、水浸传感、空气质量检测仪等各种家庭DIY或商业硬件设备。

---

## 2. 硬件选型与物料采购清单 (BOM)

为了保证传感器的**低功耗、长续航、高灵敏度、不误判**以及**双模供电（Type-C插电 + 锂电池）**，硬件系统推荐如下选型与方案设计：

### 2.1 核心选型方案评估

| 组件类型 | 候选型号 | 推荐选型 | 选型理由 |
| :--- | :--- | :--- | :--- |
| **主控芯片/开发板** | ESP8266 / ESP32-WROOM / ESP32-C3 | **ESP32-C3 SuperMini 或 ESP32-S3** | 采用 RISC-V 架构，功耗极低，自带 Wi-Fi 4 + BLE 5.0，体积仅指甲盖大小（SuperMini），支持休眠唤醒与电量检测 ADC。 |
| **人体检测传感器** | 传统 PIR 红外 (HC-SR501 / AM312) vs 毫米波雷达 (LD2410C) | **推荐：AM312微型PIR + HLK-LD2410C 毫米波雷达（双模互补）** | • **传统 PIR**：仅检测运动，人静止（如玩手机、看书）容易丢失信号；<br>• **毫米波雷达**：支持人体微动与呼吸静止检测，但功耗略高 (~80mA)；<br>• **最优方案**：平时 PIR 处于微安级极低功耗监听，触发后唤醒主控并开启雷达精准跟踪，离开无人后休眠，兼顾续航与绝对精准度。如果追求极简单模，可直接使用 **HLK-LD2410C**。 |
| **电源与充放电管理** | TP4056 独立充放电 / IP5306 一体化芯片 | **TP4056 带保护板 Type-C 模块 + AMS1117-3.3V LDO / ME6211** 或 **IP5306** | 支持边充边放（双供电智能切换），支持过充过放短路保护。插上 Type-C 时由外部供电并给锂电池充电；拔掉后电池无缝接管供电。 |
| **电池** | 18650 锂电池 / 聚合物锂电池 | **3.7V 1000~2000mAh 聚合物锂电池** | 体积扁平轻便，方便塞入 3D 打印或简易外壳中；如空间充裕可用 18650 (2600mAh+)。 |

### 2.2 详细采购清单 (BOM 表)

| 序号 | 配件名称 | 规格型号建议 | 数量 | 预估单价 (RMB) | 采购用途与建议 |
| :---: | :--- | :--- | :---: | :---: | :--- |
| 1 | **ESP32-C3 开发板** | ESP32-C3 SuperMini 或 NodeMCU-ESP32-C3 (Type-C口) | 1~2块 | ¥9~12 | 主控，负责 Wi-Fi 联网、传感器信号采集、数据上报。建议多买一块备用调测。 |
| 2 | **人体存在传感器** | 海凌科 HLK-LD2410C 毫米波雷达模块 (蓝牙调参版) | 1个 | ¥15~18 | 24GHz 毫米波，支持人体静止/微动检测，手机 App 可视化调测感应距离与灵敏度。 |
| 3 | **微型红外PIR传感器** | AM312 微型红外热释电传感器 | 1个 | ¥3~5 | 超低功耗人体移动触发器（用于低功耗唤醒）。 |
| 4 | **锂电池充放电模块** | TP4056 Type-C 带双重保护板 5V 1A | 1~2个 | ¥1.5~2 | 锂电池充电管理，输入 Type-C 5V，输出端带过充/过放/过流保护。 |
| 5 | **可充锂电池** | 3.7V 聚合物锂电池 (带保护板，1000~2000mAh，PH2.0接口) | 1块 | ¥12~18 | 断电续航与移动安装使用。 |
| 6 | **低压差降压模块(LDO)** | ME6211C33M5G 或 XC6206 (3.3V, 低静态电流 < 10uA) | 2个 | ¥0.8 | 将电池 3.7V~4.2V 稳定降压至 3.3V 供 MCU 与传感器使用。 |
| 7 | **电量采样分压电阻** | 100kΩ 与 100kΩ (或 1MΩ/1MΩ) 1%高精度电阻 | 若干 | ¥0.1 | 用于 ESP32 ADC 读取电池电压计算电量百分比。 |
| 8 | **外壳 & 结构件** | 3D 打印外壳 / 通用塑料防水项目盒 (带挂钩或无痕胶) | 1个 | ¥5~15 | 保护内部元器件并支持壁挂贴在马桶上方或侧面。 |
| 9 | **辅料与工具** | 面包板、杜邦线、电烙铁/焊锡丝、Type-C 数据线 | 1套 | 自备/按需 | 硬件原型接线与烧录调试。 |

---

## 3. 大小便时序识别逻辑与算法设计

### 3.1 识别原理与状态机设计

由于传感器安装在马桶检测区域（人体落座/站立占用）：
- **状态流转**采用**带防抖机制的有限状态机 (Finite State Machine, FSM)**；
- **排便类型判断**基于**有效持续占用时间窗口（Duration）**，并支持用户在管理后台自定义调整阈值。

```mermaid
stateDiagram-v2
    [*] --> IDLE : 默认空闲无占用
    IDLE --> DETECTED : 传感器触发（有人信号）
    DETECTED --> IDLE : 持续时间 < 3秒（误触/路过抖动，丢弃）
    DETECTED --> OCCUPIED : 持续时间 >= 3秒（进入确认占用状态）
    OCCUPIED --> OCCUPIED : 持续检测有人（持续计时，上报心跳）
    OCCUPIED --> LEAVING_CONFIRM : 传感器变为无人信号
    LEAVING_CONFIRM --> OCCUPIED : 5秒内再次检测到人（小动作或短暂脱离，防抖恢复）
    LEAVING_CONFIRM --> COMPLETED : 持续无人超过 5秒（确认离开）
    COMPLETED --> CLASSIFY : 计算有效占用总时长 = 结束时间 - 开始时间 - 5秒
    CLASSIFY --> IDLE : 生成如厕事件上报并入库
```

### 3.2 大小便分类规则与阈值配置

系统预设四级行为分类（可在后台配置中心自由微调）：

| 行为分类 | 有效持续时长 ($T$) 范围 | 说明与逻辑依据 |
| :--- | :--- | :--- |
| **路过/误触 (GLANCE)** | $T < 15\text{s}$ | 进卫生间洗手、取物或传感器波动，自动记录但不计入如厕行为。 |
| **小便 / 排尿 (PEE)** | $15\text{s} \le T < 150\text{s}$ (即 15秒 ~ 2.5分钟) | 男性站立小便或女性快速小便时长，通常在 30s~90s 之间。 |
| **大便 / 排便 (POOP)** | $T \ge 150\text{s}$ (即 $\ge 2.5\text{分钟}$) | 正常排便落座及清理时长，通常在 3分钟~15分钟。 |
| **异常超时告警 (TIMEOUT)**| $T \ge 30\text{min}$ (可配置) | 疑似老人摔倒、晕厥或重度久坐沉迷，触发系统安全告警推送。 |

> **扩展说明**：后续可在小程序端提供“**一键修正**”功能（如将某次误判为大便的记录修正为小便），系统将基于用户修正历史自动调整该家庭的个性化阈值。

---

## 4. 家庭物联网平台（IoT-Hub）总体架构设计

为了保证系统未来能够无限扩充接入**温湿度计、智能门锁、智能插座、环境监测**等任意传感器，平台采用**物联网工业级三层解耦架构**：

```mermaid
graph TB
    subgraph 硬件设备层 (Hardware & Edge)
        D1[如厕监测传感器 (ESP32)]
        D2[智能温湿度传感器 (扩展)]
        D3[门窗磁/人体雷达 (扩展)]
    end

    subgraph 通信与消息总线 (Connectivity & Message Broker)
        MQTT[MQTT Broker (EMQX / Mosquitto)]
        HTTP_IN[HTTP / WebSocket Gateway]
    end

    subgraph 后端服务层 (Golang Backend Service)
        GW[设备网关接入服务<br>MQTT Consumer]
        TSL[物模型解析与规则引擎<br>TSL & Rule Engine]
        TOILET_SRV[如厕健康分析领域服务<br>Toilet Analytics Service]
        DEV_SRV[设备生命周期与配置管理<br>Device Management]
        USER_SRV[用户/权限/告警推送服务<br>User & Notification]
        API_GATEWAY[RESTful API & WebSocket Push]
    end

    subgraph 缓存与存储层 (Storage & Cache)
        PG[(PostgreSQL<br>设备/元数据/如厕历史/物模型)]
        REDIS[(Redis<br>在线状态/实时状态/Token缓存)]
    end

    subgraph 前端应用层 (Clients)
        ADMIN[Web 管理平台<br>(React + Vite + Tailwind + AntD)]
        APP[移动端 / 微信小程序<br>(Uni-app Vue3 + Pinia)]
    end

    D1 -- MQTT/TLS --> MQTT
    D2 -- MQTT/TLS --> MQTT
    D3 -- MQTT/TLS --> MQTT
    MQTT --> GW
    GW --> TSL
    TSL --> TOILET_SRV
    TSL --> DEV_SRV
    TOILET_SRV --> PG
    DEV_SRV --> PG
    GW --> REDIS
    TOILET_SRV --> REDIS
    API_GATEWAY --> ADMIN
    API_GATEWAY --> APP
    API_GATEWAY --> TOILET_SRV
    API_GATEWAY --> DEV_SRV
    API_GATEWAY --> USER_SRV
```

### 4.1 核心分层职责说明

1. **物模型体系（TSL - Thing Specification Language）**：
   - 统一抽象所有家庭设备：**属性（Property）**（如电量、实时有人/无人）、**事件（Event）**（如如厕完成事件、超时告警事件）、**服务（Service）**（如远程重启、阈值下发）。
2. **设备接入层（Golang MQTT Consumer）**：
   - 采用高性能协程池订阅 MQTT 消息（Topic 结构：`iot/{product_key}/{device_id}/up` 与 `iot/{product_key}/{device_id}/down`）；
   - 维持设备心跳、在线/离线状态更新至 Redis；
3. **规则引擎与业务服务层（Golang Core）**：
   - 数据解析、防抖判断、时序分析、大小便智能识别；
   - 统计计算（日/周/月上厕所频次、时段热力图、单次平均时长走势分析）；
4. **统一 API 网关与实时推送**：
   - RESTful API 供 React 管理端和小程序查询数据；
   - WebSocket 实时推送卫生间实时占用状态（“马桶使用中 / 空闲”）。

---

## 5. 数据库表结构设计 (PostgreSQL)

```sql
-- 1. 设备注册与物模型表
CREATE TABLE iot_devices (
    id VARCHAR(64) PRIMARY KEY,              -- 设备唯一编码 (如 toilet_sensor_01)
    product_key VARCHAR(32) NOT NULL,        -- 产品品类 (如 toilet_sensor / env_sensor)
    name VARCHAR(64) NOT NULL,               -- 设备名称 (如 主卧卫生间马桶传感器)
    secret VARCHAR(64) NOT NULL,             -- 设备接入密钥
    is_online BOOLEAN DEFAULT false,         -- 是否在线
    power_type VARCHAR(16) DEFAULT 'dual',   -- 供电方式: battery, usb, dual
    battery_level INT DEFAULT 100,           -- 当前电量 (0~100)
    firmware_version VARCHAR(32),            -- 固件版本号
    location VARCHAR(64),                    -- 安装物理位置 (如 主卫/次卫)
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 2. 设备上报原始属性与事件日志表 (时序扩展)
CREATE TABLE iot_device_logs (
    id BIGSERIAL PRIMARY KEY,
    device_id VARCHAR(64) REFERENCES iot_devices(id),
    log_type VARCHAR(16) NOT NULL,           -- property(属性), event(事件), status(上下线)
    payload JSONB NOT NULL,                  -- 原始 JSON 数据
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_device_logs_time ON iot_device_logs (device_id, created_at DESC);

-- 3. 如厕事件记录表 (核心业务数据)
CREATE TABLE toilet_records (
    id BIGSERIAL PRIMARY KEY,
    device_id VARCHAR(64) REFERENCES iot_devices(id),
    start_time TIMESTAMP WITH TIME ZONE NOT NULL,  -- 开始占用时间
    end_time TIMESTAMP WITH TIME ZONE NOT NULL,    -- 离开时间
    duration_seconds INT NOT NULL,                 -- 有效持续时长(秒)
    toilet_type VARCHAR(16) NOT NULL,              -- pee (小便), poop (大便), glance (路过/误触)
    is_manual_corrected BOOLEAN DEFAULT false,     -- 是否被人为手动修正过
    raw_toilet_type VARCHAR(16),                   -- 初始算法识别类型
    user_remark TEXT,                              -- 用户备注 (如 便秘/腹泻/正常)
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_toilet_records_user_time ON toilet_records (device_id, start_time DESC);

-- 4. 平台配置与阈值表 (支持动态调整算法参数)
CREATE TABLE sys_configs (
    key VARCHAR(64) PRIMARY KEY,
    value JSONB NOT NULL,
    description TEXT,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```

---

## 6. 通信协议规范与 API 接口规划

### 6.1 MQTT 消息协议规范 (设备端 <-> 后端)

#### (1) 设备心跳与属性上报 (`iot/toilet_sensor/{device_id}/up/property`)
```json
{
  "msg_id": "uuid-123456",
  "timestamp": 1724500000,
  "params": {
    "presence": true,         // 当前马桶区域是否有人 (true/false)
    "power_source": "usb",    // 当前供电状态: "battery" 或 "usb"
    "battery_pct": 98,        // 电池电量百分比
    "rssi": -65               // Wi-Fi 信号强度
  }
}
```

#### (2) 如厕结束事件上报 (`iot/toilet_sensor/{device_id}/up/event`)
```json
{
  "msg_id": "uuid-123457",
  "event": "toilet_session_complete",
  "timestamp": 1724500300,
  "data": {
    "start_time": 1724500120,
    "end_time": 1724500300,
    "duration_seconds": 180
  }
}
```

### 6.2 后端 RESTful API 规划 (Golang Gin/Fiber)

| 模块 | 方法 | 路径 | 描述 |
| :--- | :---: | :--- | :--- |
| **实时状态** | `GET` | `/api/v1/toilet/realtime` | 获取当前卫生间占用状态、今日小便/大便次数及电量 |
| **如厕历史** | `GET` | `/api/v1/toilet/records` | 分页查询如厕历史流水（支持按日期、类型筛选） |
| **记录修正** | `PUT` | `/api/v1/toilet/records/:id` | 手动修改某次记录的分类（小便/大便）或添加备注 |
| **健康统计** | `GET` | `/api/v1/toilet/statistics` | 获取统计报表（今日/周/月的大/小便分布、平均时长、时段热力图） |
| **设备管理** | `GET/POST/PUT` | `/api/v1/devices` | IoT 平台设备列表、增删改查、物模型与配置下发 |
| **系统配置** | `GET/PUT` | `/api/v1/config/toilet-threshold` | 查询与修改大小便判定阈值（如大小便时长分割线） |
| **实时推送** | `WS` | `/ws/v1/live` | WebSocket 实时推送设备状态变更与占用通知 |

---

## 7. 前端与小程序功能界面规划

### 7.1 Web 后台管理端 (React + Vite + Tailwind + AntD / ECharts)
1. **IoT 设备总览与拓扑控制台**：显示所有接入设备在线率、电量、心跳、网络信号强度；
2. **如厕健康多维数据看板**：
   - 实时马桶状态卡片（空闲 / 使用中，呼吸光圈动效，占用倒计时）；
   - 大小便占比环形图、24小时排便习惯热力分布图；
   - 周/月肠道健康趋势分析（排便规律性指数）；
3. **流水明细与修正管理**：历史流水表格，支持批量导出、筛选与快速标记修正；
4. **物模型与规则配置中心**：可视化调整大小便时间判断阈值、超时告警通知规则。

### 7.2 移动端小程序 (Uni-app Vue3 + Pinia)
1. **首页卡片**：
   - 顶部动态卡片展示马桶当前占用状态（绿色“空闲” / 橙色“有人占用中 · 03分20秒”）；
   - 今日概览：今日小便 $N$ 次，大便 $M$ 次，最近一次如厕时间；
2. **日历与时间轴视图**：类似排便日记（Poop Tracker），时间轴清晰列出每次上厕所的起始时间、时长与类型；
3. **健康报告页**：生成周报/月报，分析肠道消化规律与饮水排尿规律；
4. **设备设置页**：低电量通知、固件 OTA 升级入口、家庭成员共享。

---

## 8. 分阶段落地实施路线图 (Roadmap)

- **Phase 1 (硬件验证与原型打通)**：
  - 硬件采购组装，ESP32-C3 编写 Arduino / ESP-IDF 固件，实现 PIR / 毫米波雷达采集与 Wi-Fi MQTT 上报；
  - 调测 USB 插电与锂电池双供电自动切换；
- **Phase 2 (后端服务与核心算法)**：
  - 搭建 Golang 后端、PostgreSQL 与 Redis，集成 MQTT Broker；
  - 实现状态机防抖、大小便时序判定逻辑、数据持久化与 RESTful API / WebSocket；
- **Phase 3 (Web 管理端开发)**：
  - 基于 React + Vite 开发现代化响应式管理仪表盘；
- **Phase 4 (Uni-app 移动端小程序开发)**：
  - 基于 Uni-app Vue3 实现手机端如厕日记、实时状态与健康分析看板；
- **Phase 5 (平台物模型扩展)**：
  - 抽象泛化 IoT 物模型，接入家庭其他温湿度/环境传感器。
