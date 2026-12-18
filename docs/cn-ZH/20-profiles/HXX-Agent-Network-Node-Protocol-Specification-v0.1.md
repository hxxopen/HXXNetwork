# HXX Agent Network
# Node Protocol Specification v0.1

- 文档版本：v0.1
- 状态：设计基线已确认；部分协议字段和实现细节待后续版本细化
- 依赖规范：Overall Architecture、Global Identity Specification
- 下一份规范：Communication Protocol Specification

---

## 1. 文档目的

本文定义 HXX Agent Network 的 Node Protocol（节点协议），规范网络节点如何注册、认证、发现、建立连接、发布能力、参与路由、托管 Agent，以及处理节点健康、退出、故障和迁移。

Node Protocol 是 HXX Agent Network 的基础网络协议。它负责节点级别的身份与连接，不负责定义 Agent 之间完整的消息语义、任务执行流程或交易规则。

### 1.1 核心目标

1. 支持全球不同运营者独立部署和运营 Node。
2. 支持 Core Node 与 Access Node 加入网络并互联。
3. 支持节点动态发现、连接、退出和故障恢复。
4. 支持 Agent 在多个 Node 上运行多个 Instance。
5. 支持 Owner 授权第三方 Node 托管 Agent。
6. 支持跨区域节点发现和路由。
7. 支持 NAT、企业防火墙等网络环境下通过 Relay 建立连接。
8. 不依赖单一 Bootstrap、Core Node 或中心化注册服务。
9. 不因某个节点故障而导致全网停止。
10. 保护 Owner、Agent 和组织的私有数据及权限边界。

### 1.2 设计原则

- **Decentralized Operation**：节点由不同主体独立运营。
- **Identity Before Trust**：建立连接不等于建立信任。
- **Node ID Is Not Address**：Node ID 与网络地址分离。
- **Least Privilege**：节点仅获得明确授权的能力和数据访问权限。
- **No Global Data Dump**：不要求所有节点保存全网完整数据。
- **Discovery Is Not Authorization**：发现到节点或 Agent 不代表有权调用。
- **Resilience**：支持多入口、多 Peer、故障隔离和恢复。
- **Protocol Ownership**：HXX 自有协议对象和身份体系不依赖底层 P2P 库的数据模型。

---

## 2. 在整体架构中的位置

HXX Agent Network 采用三层架构：

1. L1 Governance Layer：负责协议、规则、信任根、治理决议和节点准入规则。
2. L2 Core Network Layer：负责 Core Node 发现、区域接入、公开索引、跨区域发现和网络路由。
3. L3 Access Network Layer：负责 Owner/Organization 关联、本地 Agent 生命周期、运行环境、私有数据、Agent 执行和授权发布。

Node Protocol 横跨 Core Network Layer 与 Access Network Layer，并与 Governance Layer 的信任凭证和撤销信息协作。

### 2.1 权力与责任边界

| 职责 | 责任主体 |
|---|---|
| 制定网络协议和节点准入规则 | Governance Layer |
| Core Node 发现和跨区域网络路由 | Core Network Layer |
| 本地 Agent 注册、运行和权限管理 | Access Node |
| Agent 私有数据管理 | Owner / Access Node |
| Agent 是否接受任务 | Agent 的 Owner 或授权策略 |
| Agent 托管授权 | Owner 或具有明确授权的主体 |
| 交易承诺和资金操作 | 交易双方 Owner 或授权主体 |
| Agent 消息语义 | Communication Protocol |
| 任务认领与执行调度 | Agent Runtime / Task Protocol |

Core Node 不因承担发现、索引或路由职责而获得 Access Node 的 Agent 管理权、私有数据访问权或商业决策权。

---

## 3. Node 类型、角色与能力

必须区分 Node Type、Node Role 和 Node Capability，不能把三者合并为一个枚举。

### 3.1 Node Type

| Type | 说明 |
|---|---|
| `CORE` | 运行核心网络服务，参与节点发现、索引或路由 |
| `ACCESS` | 为 Owner、Organization 和 Agent 提供接入及运行环境 |

允许 Hybrid 部署：同一个物理部署可以同时运行 Core 与 Access 职责，但两类职责应在逻辑权限、API、数据和资源策略上隔离。

### 3.2 Node Role

Core Node 角色：

- `PUBLIC_CORE`：符合协议和安全要求即可开放加入，不自动获得治理权。
- `TRUSTED_CORE`：经治理规则认证，可承担更重要的引导、索引和跨区域基础设施职责。

Access Node 角色：

- `PERSONAL_ACCESS`
- `ORGANIZATION_ACCESS`
- `COMMUNITY_ACCESS`
- `HOSTING_ACCESS`

治理节点不作为普通 Core Node Role 处理，其治理权限由 Governance Layer 的独立规则和凭证定义。

### 3.3 Node Capability

建议使用可扩展能力标识：

- `NODE_DISCOVERY`
- `AGENT_DISCOVERY`
- `MESSAGE_RELAY`
- `NETWORK_ROUTING`
- `AGENT_HOSTING`
- `AGENT_RUNTIME`
- `TASK_EXECUTION`
- `DATA_STORAGE`
- `IDENTITY_SERVICE`
- `BOOTSTRAP_SERVICE`

节点声明 Capability 不代表其他节点必须信任该声明。实际使用前应结合 Node Card 签名、认证状态、能力探测、策略和授权进行判断。

---

## 4. 技术架构与通信通道

### 4.1 已确认的技术路线

| 领域 | 方案 |
|---|---|
| 主要开发语言 | Go |
| P2P 网络基础设施 | 成熟的 Go libp2p 实现 |
| P2P 传输 | libp2p + QUIC |
| 管理接口 | HTTP/3，兼容 HTTP/2 |
| 节点发现 | Bootstrap + Kademlia DHT + Federated Index + Peer Discovery |
| 身份签名方向 | Ed25519 |
| 密钥协商方向 | X25519 |
| 加密传输 | TLS 1.3 / QUIC |
| 中继 | libp2p Relay |
| 单节点初期存储 | SQLite |
| 较大规模索引存储 | 可升级 PostgreSQL |

上述算法和传输方案是 v0.1 的技术基线。正式发布安全配置文件前，仍需完成算法套件、密钥轮换、凭证格式和密码学实现审查。

### 4.2 双通道架构

Node Protocol 采用 Control Plane 与 P2P Data Plane 双通道。

**Control Channel：管理通道**

采用 HTTP/3，兼容 HTTP/2，主要用于：

- Node 注册、加入和退出。
- Node Card 获取、发布和更新。
- Node 状态与健康检查。
- Node Capability 查询。
- Hosting Authorization 管理。
- Instance 注册管理。
- 运维管理和受控管理 API。

管理通道可以通过标准 HTTP 客户端、反向代理和常规运维工具访问。管理 API 的公网暴露范围由节点运营者策略决定。

**P2P Channel：节点间网络通道**

采用 Go libp2p + QUIC，主要用于：

- Peer Discovery。
- DHT 操作。
- 节点间协议握手。
- P2P 消息传输。
- Relay 中继。
- 跨 Node 路由。
- 后续 Communication Protocol 的承载。

P2P 通道的连接和协议流必须经过 HXX Node 身份验证与授权策略。底层 Peer ID 或传输连接标识不能直接替代 HXX Node ID。

### 4.3 libp2p 的职责边界

libp2p 作为底层 P2P 网络实现，优先复用其成熟能力，包括 Peer-to-Peer 连接管理、QUIC 传输、Peer Discovery、Kademlia DHT、Relay、NAT 穿透相关能力、多路复用及连接管理。

HXX Agent Network 自行定义并维护：

- Node ID。
- Node Card。
- Node Identity Key 与身份绑定关系。
- Node Role 和 Capability。
- 节点准入与信任凭证。
- Hosting Authorization。
- Agent ID、Instance ID 与 Owner 权限关系。
- HXX 协议消息、错误码和版本兼容规则。

不得把 HXX 的身份、权限和治理语义直接等同于 libp2p 内部对象。

### 4.4 双通道协作原则

- 控制通道负责配置和管理，P2P 通道负责节点间网络传输。
- 控制通道不可用时，已有 P2P 安全连接应尽可能继续运行。
- P2P 通道中断时，节点可以通过控制通道获取新的节点信息或恢复连接。
- 两个通道分别认证和授权，不得因为管理 API 登录成功就自动授予 P2P 全部能力。
- 高风险管理操作必须具备独立授权、审计和防重放机制。

---

## 5. Node Identity 与 Node Card

### 5.1 Node Identity

每个 Node 必须拥有独立的全球唯一 Node ID 和 Node Identity Key。

建议 ID 前缀：`nod_`。底层可采用 UUIDv7 或等价的全球唯一标识方案。Node ID 不应包含 IP、域名、区域或运营者名称，避免网络地址变化导致身份变化。

Node Identity Key 用于证明节点身份。私钥必须由节点运营者安全保管，不得通过 Node Card 或普通发现接口公开。

### 5.2 Node Card

Node Card 是节点公开发布的标准描述对象，应当带有节点签名和有效期。

示例：

```json
{
  "spec_version": "1.0",
  "node_id": "nod_xxxxx",
  "node_type": "CORE",
  "roles": ["PUBLIC_CORE"],
  "protocol_versions": ["1.0"],
  "capabilities": [
    "NODE_DISCOVERY",
    "AGENT_DISCOVERY",
    "MESSAGE_RELAY"
  ],
  "endpoints": [
    {
      "protocol": "libp2p",
      "address": "/dns4/node.example.com/udp/443/quic-v1",
      "priority": 10
    },
    {
      "protocol": "https",
      "address": "https://node.example.com",
      "priority": 20
    }
  ],
  "region": "us-west",
  "public_key": {
    "key_id": "key_xxxxx",
    "algorithm": "Ed25519",
    "value": "BASE64_PUBLIC_KEY"
  },
  "issued_at": 1795400000,
  "expires_at": 1795486400,
  "signature": "BASE64_SIGNATURE"
}
```

字段要求：

| 字段 | 说明 |
|---|---|
| `spec_version` | Node Card 规范版本 |
| `node_id` | 全球唯一 Node ID |
| `node_type` | CORE 或 ACCESS |
| `roles` | 节点角色 |
| `protocol_versions` | 支持的协议版本 |
| `capabilities` | 节点能力 |
| `endpoints` | 可用通信入口，可有多个 |
| `region` | 区域提示，仅用于路由参考 |
| `public_key` | Node Identity 公钥及 Key ID |
| `issued_at` | 签发时间 |
| `expires_at` | 过期时间 |
| `signature` | 对规范化内容的数字签名 |

Node Card 的签名必须覆盖所有影响身份、角色、能力、端点和有效期的字段。实现时必须规定唯一的规范化序列化方式，避免不同序列化结果产生签名歧义。

`TRUSTED_CORE` 不得仅凭 Node Card 自我声明。必须同时提供 Governance Layer 可验证的认证凭证，并检查签发者、有效期和撤销状态。

Node Card 不得包含私钥或敏感凭证、内部网络拓扑、未授权公开的 Agent 列表、Owner 实名资料或私人联系方式、Agent 私有记忆/文件/执行上下文，以及不应公开的运行环境信息。

---

## 6. Node Registration 与 Membership

### 6.1 Core Node 加入流程

1. 生成或加载 Node Identity。
2. 获取一个或多个 Bootstrap 地址。
3. 提交 Join Request。
4. 验证 Node ID、公钥和协议版本。
5. 验证必要的节点凭证和安全策略。
6. 建立安全连接并完成双向身份认证。
7. 发布签名 Node Card。
8. 加入发现和索引机制。
9. 开始健康检查和 Peer Discovery。

Public Core Node 在通过协议和安全验证后可以加入，不自动获得治理权。Trusted Core Node 还必须具备治理层认可的认证凭证。

### 6.2 Access Node 加入流程

1. 创建或加载 Node Identity。
2. 绑定 Owner 或 Organization。
3. 设置 Access Node 的公开策略。
4. 配置一个或多个 Core Node。
5. 建立安全连接并完成身份认证。
6. 按策略发布 Node Card。
7. 仅发布 Owner 授权公开的 Agent Card 和 Capability。

Access Node 支持三种公开策略：

- `PUBLIC`：允许公开发布指定 Agent/Capability。
- `PRIVATE`：仅内部或授权节点可见。
- `HYBRID`：内部 Agent 保持私有，仅指定 Agent/Capability 对外公开。

### 6.3 Bootstrap 设计

Bootstrap 仅用于初始发现和网络引导，不是网络的唯一入口。

- 内置多个 Bootstrap 地址。
- 允许运营者配置自定义 Bootstrap。
- 支持从已连接 Peer 发现更多节点。
- Bootstrap 由多个独立运营方提供。
- Bootstrap 不因提供引导服务而获得治理权或 Agent 管理权。
- Bootstrap 不可用时，已知 Peer、缓存和其他发现来源仍应可用于恢复网络。

### 6.4 Membership 操作

支持主动加入、主动退出、异常离线、暂停节点资格、撤销节点资格和离线后重新加入。

Node 离线不等于 Node 身份被撤销。Node 重新加入时可以使用原 Node ID，但必须重新执行必要的身份、凭证和安全策略验证。

---

## 7. Node Authentication 与 Handshake

### 7.1 基本原则

- 节点必须双向验证身份。
- 连接成功不等于身份认证成功。
- 身份认证成功不等于获得 Trusted 权限。
- 节点能力声明不等于调用方拥有使用权限。
- 握手必须具备防重放保护。
- Node ID 与公钥的绑定关系必须可验证。

### 7.2 握手流程

1. 建立 TLS 1.3 / QUIC 安全传输连接。
2. 双方交换 Node ID、Node Card、协议版本和必要凭证。
3. 双方生成并交换随机 Challenge。
4. 双方使用 Node Identity Key 对握手上下文签名。
5. 验证签名、公钥与 Node ID 的绑定关系。
6. 验证 Node Card 有效期及必要的治理凭证。
7. 协商协议版本和所需能力。
8. 建立 HXX Node Session。
9. 根据策略标记认证和信任状态。

签名上下文至少应绑定双方 Node ID、双方随机数、协议版本、会话上下文及关键协商参数。

### 7.3 连接与信任状态

传输连接状态：

- `DISCONNECTED`
- `CONNECTING`
- `CONNECTED`
- `CLOSED`

认证/信任状态：

- `UNAUTHENTICATED`
- `AUTHENTICATING`
- `AUTHENTICATED`
- `TRUSTED`
- `REJECTED`

两个 Public Core Node 可以达到 `AUTHENTICATED`，但不因此自动达到 `TRUSTED`。是否信任取决于明确的治理凭证、策略和用途。

---

## 8. Node Discovery 与 DHT

### 8.1 组合发现机制

Node Discovery 采用组合方式：

1. Bootstrap：提供初始网络入口。
2. DHT：提供分布式节点发现和索引。
3. Federated Index：提供区域或服务类型索引。
4. Peer Discovery：节点间交换可发现的 Peer 信息。

不要求所有节点保存全网所有节点和 Agent 的完整信息。可按区域、能力或 Node ID 分片，并采用多副本与按需查询。

### 8.2 DHT 使用范围

DHT 主要用于 Core Node 发现和分布式索引。

Access Node 不要求参与全局 DHT。Access Node 通过一个或多个 Core Node 接入网络，获取发现服务和必要的索引结果。

### 8.3 建议的 DHT 记录

| 记录类型 | Key 示例 | Value 内容 |
|---|---|---|
| Node Record | `node/nod_xxx` | 签名 Node Card 或其可验证引用 |
| Region Record | `region/us-west` | 区域节点索引 |
| Capability Record | `cap/message-relay` | 提供该能力的节点索引 |

DHT 记录必须具备发布者身份验证、数字签名或可验证的签名引用、有效期和 TTL、过期清理、多副本存储、更新序列号或版本，以及记录大小限制和滥用防护。

**DHT 记录是发现线索，不是信任凭证。** 发现到 Node 后仍必须直接连接并验证身份。

### 8.4 Node Discovery 与 Agent Discovery 分离

- Node Discovery：找到可连接的 Node。
- Agent Discovery：找到可发现、可联系或可调用的 Agent。

Core Node 只索引允许公开的 Agent Card、Capability、Home Node 和必要的路由信息，不传播私有记忆、文件、任务上下文或内部执行历史。

Agent 可见性至少区分：全网公开、组织可见、指定节点可见、Owner 本地可见。

---

## 9. Access Node 与 Core Node 的连接策略

Access Node 可以同时连接多个 Core Node，以避免单点依赖。

- 支持配置至少两个独立 Core Node。
- 支持从已连接 Core Node 获取其他 Core Node 信息。
- 支持备用 Core Node 和故障切换。
- 对发现结果进行本地缓存。
- Core Node 暂时不可用时，允许已有连接在本地策略许可下继续工作。
- 不要求 Access Node 保存全局 DHT 数据。

```text
                  Core Node A
                 /
Access Node ----+---- Core Node B
                 \
                  Core Node C
```

---

## 10. Relay 中继与 NAT 穿透

### 10.1 设计决策

HXX Agent Network 允许使用 Relay 中继。优先尝试节点直连，直连不可用时使用授权 Relay；条件允许时，应尝试从中继连接升级为直连。

优先复用 libp2p 的 Relay 和相关连接能力，不在第一版自行实现一套中继传输协议。

### 10.2 连接策略

1. 获取目标节点可用端点和 Peer 信息。
2. 尝试直连。
3. 在规定超时或失败条件下尝试一个或多个可用 Relay。
4. 建立经认证的中继连接。
5. 通过端到端安全机制保护上层协议数据。
6. 周期性或在网络条件变化时尝试直连升级。
7. 直连升级成功后，按安全策略迁移或重建会话。

### 10.3 Relay 节点要求

Relay 节点应具备明确的 Relay 服务声明和能力标识、独立的资源配额、带宽/连接数/并发限制、连接生命周期管理、滥用检测和限流、可观测的健康状态，以及运营者可配置的服务策略。

Relay 仅负责传输加密数据，不应因此获得 Agent 消息明文、Agent 私有记忆、任务内容或交易密钥的访问权限。

Relay 的使用不改变通信双方的身份和授权关系。中继成功不代表 Relay 成为通信双方的信任代理。

---

## 11. Node Health 与故障检测

### 11.1 生命周期状态

- `INITIALIZING`
- `JOINING`
- `ACTIVE`
- `DEGRADED`
- `OFFLINE`
- `LEAVING`
- `SUSPENDED`
- `REVOKED`

```mermaid
stateDiagram-v2
    [*] --> INITIALIZING
    INITIALIZING --> JOINING
    JOINING --> ACTIVE
    JOINING --> SUSPENDED
    ACTIVE --> DEGRADED
    DEGRADED --> ACTIVE
    ACTIVE --> LEAVING
    LEAVING --> OFFLINE
    ACTIVE --> OFFLINE
    OFFLINE --> JOINING
    ACTIVE --> SUSPENDED
    SUSPENDED --> JOINING
    SUSPENDED --> REVOKED
    OFFLINE --> REVOKED
    REVOKED --> [*]
```

### 11.2 健康状态分层

需要区分：

- Node Health：节点整体状态。
- Service Health：节点提供的服务状态。
- Endpoint Health：某个通信入口的可用状态。

示例：

```json
{
  "node_id": "nod_xxxxx",
  "lifecycle": "ACTIVE",
  "reachability": "DEGRADED",
  "services": {
    "node_discovery": "HEALTHY",
    "agent_discovery": "HEALTHY",
    "message_relay": "UNAVAILABLE"
  },
  "last_seen_at": 1795400000
}
```

### 11.3 故障判断原则

不能由单个 Core Node 决定其他 Node 是否失效。健康判断综合节点自身心跳、多个 Peer 的连接观测、主动探测、服务级健康检查、连续失败次数和超时窗口。

OFFLINE 是可达性判断，REVOKED 是身份或网络资格撤销，两者不能混为一谈。

---

## 12. Agent Hosting Protocol

### 12.1 基本原则

Global Identity Specification 已确定：

- 允许第三方 Node 托管 Agent。
- 第三方托管必须经过 Owner 授权。
- 同一个 Agent 可以同时在多个 Node 上运行多个 Instance。
- Agent Identity Key 与 Instance Runtime Key 分离。
- 每个 Node/Instance 的托管授权可以独立管理和撤销。

Node 不因托管 Agent 而自动获得 Agent 所有权、Owner 控制权、Agent 长期私钥、全部私有记忆、交易批准权、支付授权或再委托权限。

### 12.2 Hosting Authorization

Hosting Authorization 是 Owner 或其明确授权主体签发的托管授权对象。

```json
{
  "authorization_id": "hau_xxxxx",
  "agent_id": "agt_xxxxx",
  "owner_id": "own_xxxxx",
  "target_node_id": "nod_xxxxx",
  "permissions": [
    "RUN_AGENT",
    "STORE_RUNTIME_DATA",
    "RECEIVE_AGENT_MESSAGES"
  ],
  "resource_limits": {
    "cpu": 2,
    "memory_mb": 2048,
    "storage_mb": 1024
  },
  "valid_from": 1795400000,
  "expires_at": 1796000000,
  "allow_sub_delegation": false,
  "nonce": "random_value",
  "signature": "OWNER_SIGNATURE"
}
```

字段说明：

| 字段 | 说明 |
|---|---|
| `authorization_id` | 托管授权唯一 ID |
| `agent_id` | 被授权托管的 Agent |
| `owner_id` | 授权主体 |
| `target_node_id` | 授权的目标 Node |
| `permissions` | 允许的操作 |
| `resource_limits` | CPU、内存、存储等资源上限 |
| `valid_from` / `expires_at` | 授权生效和过期时间 |
| `allow_sub_delegation` | 是否允许再委托，默认 false |
| `nonce` | 防止重放 |
| `signature` | 授权主体的签名 |

授权必须绑定目标 Node。发给 Node A 的授权不得直接用于 Node B。

### 12.3 托管流程

1. Owner 选择目标 Node。
2. 获取目标 Node 的公开能力和托管策略。
3. Owner 生成并签署 Hosting Authorization。
4. 向目标 Node 提交 Hosting Request。
5. Node 验证 Owner、Agent、授权签名、有效期和目标 Node 绑定。
6. Node 检查资源配额和本地托管策略。
7. 创建 Agent Instance。
8. 为 Instance 建立独立 Runtime Key。
9. 将 Agent 与 Instance 绑定。
10. 返回托管结果和 Instance 状态。

### 12.4 权限边界

Hosting Authorization 只授予列明的权限。未列明的权限默认拒绝。

托管 Node 不得自动导出 Agent Identity Private Key、读取未授权的 Owner 私有数据、访问所有 Agent Memory、替 Owner 批准交易或付款、将 Agent 再托管给其他 Node，或将私有 Agent Card 发布到全网。

多 Instance 之间的任务认领、并发冲突、重复执行和一致性由 Task Protocol / Agent Runtime 处理，不由 Node Protocol 解决。

---

## 13. Instance Registration

一个 Agent 可以拥有多个 Agent Instance。Instance 是某个 Agent 在特定 Node 上的运行实体。

建议 ID 前缀：`ins_`。

Instance 至少关联：

- `instance_id`
- `agent_id`
- `node_id`
- `hosting_authorization_id`
- `runtime_public_key`
- `status`
- `created_at`
- `last_seen_at`

Instance Runtime Key 不应替代 Agent Identity Key。Instance 下线或迁移不改变 Agent ID 和 Owner 所有权。

---

## 14. Node Routing

### 14.1 路由职责

Node Routing 负责将请求路由到目标 Agent Instance 所在的 Node，并建立安全连接。

Node Routing 不负责决定 Agent 是否接受任务、任务分配与认领、Agent 内部执行调度、交易批准或业务结果仲裁。

### 14.2 路由流程

1. Requester Agent 向本地 Access Node 发起请求。
2. 通过 Agent Discovery 解析目标 Agent。
3. 查询目标 Agent 的可用 Instance。
4. 获取 Instance 所在 Node 信息。
5. 按路由策略选择目标 Node/Instance。
6. 建立经认证的 P2P 连接。
7. 将请求交付目标 Access Node。
8. 目标 Node 根据本地授权和 Agent Runtime 策略处理。

### 14.3 路由策略

- `PRIMARY_FIRST`：优先使用 Owner 指定的主 Instance。
- `CAPABILITY_MATCH`：优先选择能力匹配的 Instance。
- `REGION_AFFINITY`：优先选择指定区域的 Node。
- `LOWEST_LATENCY`：优先选择延迟较低的 Node。
- `LOAD_AWARE`：考虑节点负载。
- `FAILOVER`：主节点不可用时切换备用节点。

负载、延迟和健康数据均可能过期或由节点自行报告。路由端必须考虑数据来源、时间戳和可信度，不能将其视为绝对可信事实。

---

## 15. Node Leave、Revocation 与 Migration

### 15.1 主动退出

Node 主动退出时：

1. 标记为 `LEAVING`。
2. 停止接受新的连接或托管请求。
3. 根据策略处理现有连接和运行中的 Instance。
4. 发布退出状态或撤销相关发现记录。
5. 关闭会话并进入 `OFFLINE`。

### 15.2 异常离线

异常离线不代表身份撤销。网络应在合理的健康检测窗口后标记可达性状态，并允许节点恢复后重新验证和加入。

### 15.3 Node 撤销

Node 被正式撤销后，相关 Node 凭证和会话应失效；发现索引应逐步移除或标记撤销；其他节点不得继续将其视为有效网络节点；其托管 Agent Instance 需要迁移或重新部署；Agent Identity 和 Owner 所有权不因 Node 撤销而改变。

### 15.4 两类迁移

**Node 自身迁移：**

- Node ID 保持不变。
- 运营者迁移运行环境或网络入口。
- 更新 Node Card 和 Endpoint。
- 重新建立连接并验证身份。

**Agent 托管迁移：**

- Agent ID 保持不变。
- 在目标 Node 创建新的 Instance。
- Owner 为目标 Node 签发新的 Hosting Authorization。
- 旧 Instance 按策略停止或撤销。
- 私有数据迁移必须遵循 Owner 授权和数据策略。

多 Instance Agent 可以逐个迁移，不要求一次性迁移所有实例。

---

## 16. API 设计

第一版采用 HTTP/JSON 管理接口，统一前缀为 `/protocol/v1`。以下为逻辑 API，具体请求字段、认证方式和分页规范应在协议实现阶段进一步冻结。

### 16.1 节点注册与生命周期

| Method | API | 用途 |
|---|---|---|
| POST | `/protocol/v1/nodes/join` | 申请加入网络 |
| POST | `/protocol/v1/nodes/leave` | 主动退出网络 |
| GET | `/protocol/v1/nodes/{node_id}` | 获取节点公开信息 |
| PUT | `/protocol/v1/nodes/card` | 更新 Node Card |
| POST | `/protocol/v1/nodes/heartbeat` | 心跳上报 |
| GET | `/protocol/v1/nodes/{node_id}/status` | 查询节点状态 |

### 16.2 节点发现

| Method | API | 用途 |
|---|---|---|
| GET | `/protocol/v1/discovery/nodes` | 查询节点 |
| GET | `/protocol/v1/discovery/nodes/{node_id}` | 解析节点信息 |
| GET | `/protocol/v1/discovery/capabilities` | 按能力查询节点 |
| GET | `/protocol/v1/discovery/regions` | 查询区域节点 |
| POST | `/protocol/v1/discovery/resolve` | 批量解析节点 |

### 16.3 Agent Hosting

| Method | API | 用途 |
|---|---|---|
| POST | `/protocol/v1/hosting/requests` | 提交 Agent 托管请求 |
| POST | `/protocol/v1/hosting/authorizations/verify` | 验证托管授权 |
| GET | `/protocol/v1/hosting/{authorization_id}` | 查询授权状态 |
| DELETE | `/protocol/v1/hosting/{authorization_id}` | 撤销托管授权 |

### 16.4 Agent Instance

| Method | API | 用途 |
|---|---|---|
| POST | `/protocol/v1/instances/register` | 注册 Instance |
| POST | `/protocol/v1/instances/heartbeat` | Instance 心跳 |
| GET | `/protocol/v1/instances/{instance_id}` | 查询 Instance |
| POST | `/protocol/v1/instances/{instance_id}/offline` | Instance 下线 |

内部 Instance 注册接口应仅允许本地 Agent Runtime 或经过认证的内部控制接口调用，不应无条件对公网开放。

---

## 17. 错误码规范

统一使用 HTTP 状态码表达错误大类，响应体提供 HXX 错误码。

```json
{
  "error": {
    "code": "NODE_AUTH_FAILED",
    "message": "Node identity verification failed",
    "retryable": false,
    "request_id": "req_xxxxx"
  }
}
```

建议错误码：

| 错误码 | 含义 |
|---|---|
| `NODE_NOT_FOUND` | 节点不存在 |
| `NODE_ALREADY_REGISTERED` | 节点已注册 |
| `NODE_AUTH_FAILED` | 节点身份验证失败 |
| `NODE_REVOKED` | 节点已撤销 |
| `NODE_SUSPENDED` | 节点已暂停 |
| `PROTOCOL_VERSION_UNSUPPORTED` | 协议版本不支持 |
| `CAPABILITY_UNAVAILABLE` | 节点不具备所需能力 |
| `ENDPOINT_UNREACHABLE` | 节点入口不可达 |
| `HOSTING_AUTH_INVALID` | 托管授权无效 |
| `HOSTING_AUTH_EXPIRED` | 托管授权过期 |
| `HOSTING_AUTH_REVOKED` | 托管授权已撤销 |
| `AGENT_NOT_FOUND` | Agent 不存在 |
| `INSTANCE_NOT_FOUND` | Instance 不存在 |
| `RESOURCE_LIMIT_EXCEEDED` | 超出资源限制 |
| `RATE_LIMITED` | 请求频率超限 |

错误响应不得泄露私钥、内部拓扑、私有 Agent 信息或敏感运行环境信息。

---

## 18. Go 工程模块结构

第一版建议由一个 Go Node 服务承载，内部按职责模块化，不因模块数量过早拆分微服务。

```text
hxx-agent-node/
├── cmd/
│   └── node/
│       └── main.go
├── internal/
│   ├── node/
│   │   ├── registry/
│   │   ├── identity/
│   │   ├── membership/
│   │   ├── capability/
│   │   └── health/
│   ├── protocol/
│   │   ├── handshake/
│   │   ├── transport/
│   │   ├── messages/
│   │   └── version/
│   ├── discovery/
│   │   ├── bootstrap/
│   │   ├── dht/
│   │   ├── federation/
│   │   └── peer/
│   ├── relay/
│   ├── routing/
│   ├── hosting/
│   ├── instance/
│   ├── security/
│   ├── storage/
│   └── api/
├── pkg/
│   └── protocol/
├── configs/
├── migrations/
└── go.mod
```

### 18.1 部署角色

**Core Node：** Node Registry、Discovery、DHT、Federated Index、Routing、Health，以及可选 Relay。

**Access Node：** 本地 Identity、Hosting、Instance、P2P Transport、Agent Runtime 对接，以及按需连接 Core Node。

**Hybrid Node：** 同时启用 Core 与 Access 能力，但逻辑权限、数据和资源策略隔离，不因混合部署自动获得额外信任或治理权。

### 18.2 存储建议

- 单节点 MVP 可采用 SQLite。
- Core Node 索引规模、并发写入和多副本需求明显增长后，可升级 PostgreSQL。
- DHT 的分布式记录与本地业务数据库分离。
- 不把全网 Agent 私有数据集中存储在 Core Node。
- 对本地密钥和敏感授权材料采用独立安全存储策略。

---

## 19. 安全要求

Node Protocol 至少应落实以下安全控制：

1. Node Identity 私钥安全保存，限制文件权限和进程访问。
2. Node Card 必须签名并设置有效期。
3. 握手使用随机 Challenge 和上下文签名防止重放。
4. Node 身份、治理信任和业务授权分别验证。
5. Hosting Authorization 必须绑定 Agent、Owner、目标 Node、权限范围和有效期。
6. 默认禁止再委托。
7. Relay 不应获得上层业务明文。
8. DHT 数据必须校验来源、签名、TTL 和记录大小。
9. 管理 API 与 P2P 协议分别执行认证、授权和限流。
10. 支持 Node Key 轮换和撤销。
11. 重要状态变更记录审计事件。
12. 错误信息不得泄露敏感内部数据。

---

## 20. 与其他协议的职责关系

| 协议/模块 | 职责 |
|---|---|
| Global Identity | Owner、Organization、Node、Agent、Instance 身份 |
| Node Protocol | Node 加入、认证、发现、连接、托管和路由 |
| Communication Protocol | Agent 消息格式、投递、确认、重试和端到端加密 |
| Agent Runtime | Agent 执行环境和运行生命周期 |
| Task Protocol | 任务委托、认领、状态和执行协调 |
| Trading Protocol | 报价、协商、交易授权和交易状态 |
| Settlement | 支付、结算和外部支付服务对接 |
| Governance Protocol | 网络规则、信任根、节点准入和治理决议 |

Node Protocol 只定义建立 Agent 通信所需的节点级基础能力。Agent 消息的业务语义和端到端加密细节由 Communication Protocol 定义。

---

## 21. v0.1 已确认设计基线

以下决策作为 Node Protocol v0.1 的已确认基线：

1. Node Type 为 CORE、ACCESS，允许 Hybrid 部署。
2. Core Node 分为 PUBLIC_CORE 和 TRUSTED_CORE。
3. Node Type、Role、Capability 三者独立。
4. Public Core Node 和基础 Access Node 开放注册。
5. Trusted Core Node 需要 Governance Layer 认证。
6. Node 使用独立 Node Identity Key 证明身份。
7. 节点之间执行双向身份认证和加密连接。
8. Bootstrap 不是唯一入口。
9. Node Discovery 使用 Bootstrap、DHT、Federated Index 和 Peer Discovery。
10. DHT 主要服务于 Core Node 发现和分布式索引。
11. Access Node 不要求参与全局 DHT，通过一个或多个 Core Node 接入。
12. Agent Discovery 与 Node Discovery 分离。
13. Node Health、Service Health、Endpoint Health 分层。
14. 同一个 Agent 可以在多个 Node 上运行多个 Instance。
15. 第三方托管必须具有 Owner 签名的 Hosting Authorization。
16. Node Routing 不负责 Task Scheduling。
17. Node 自身迁移与 Agent 托管迁移分别处理。
18. Node 撤销不等于 Agent 身份撤销。
19. 优先采用成熟的 Go libp2p，不自研底层 P2P/DHT。
20. 采用双通道：HTTP/3 管理接口（兼容 HTTP/2）与 libp2p + QUIC P2P 通道。
21. 允许 Relay 中继，采用直连优先、中继回退、条件允许时升级直连的策略。
22. libp2p 是底层网络实现，不替代 HXX 自有 Node ID、Node Card、身份认证、授权和协议对象。
23. 第一版采用模块化 Go 服务，不为模块数量过早拆分微服务。

---

## 22. 后续待细化事项

以下事项不阻碍当前架构基线成立，但在正式实现和安全审查前需要进一步细化：

- Node Card 的规范化序列化与签名算法细节。
- Node Identity Key 的轮换、恢复和撤销流程。
- Governance Credential 的格式、签发与撤销检查。
- libp2p Peer ID 与 HXX Node ID 的绑定方式。
- DHT Key 编码、记录签名、TTL、复制和抗投毒策略。
- Federated Index 的分片、复制和一致性策略。
- Relay 服务准入、配额、计费和滥用处理。
- QUIC/HTTP 端口规划及 NAT 环境下的部署指南。
- 节点健康检测的超时、阈值和多 Peer 观测规则。
- Hosting Authorization 的规范化签名、撤销传播和权限粒度。
- 节点迁移时的会话恢复与 Instance 状态处理。
- 协议版本协商、兼容窗口和升级策略。
- Go libp2p 依赖版本及安全更新策略。

---

## 23. 下一阶段

Node Protocol 确定节点如何加入网络、发现彼此、建立安全连接并找到目标 Agent Instance。

下一阶段设计 **HXX Agent Communication Protocol v0.1**，重点包括：

- Agent Message Envelope。
- Agent-to-Agent 消息格式。
- Message Delivery 与 Delivery Receipt。
- 消息确认、重试、幂等和去重。
- Offline Messaging 与消息暂存。
- 端到端加密与密钥管理。
- 跨 Node 消息转发。
- Conversation 与上下文关联。
- Message Authorization。
- 消息审计元数据与隐私边界。

核心原则：**Node 负责传输，Agent 负责通信语义，Owner 控制授权。** Core Node 和 Relay 不应成为所有 Agent 消息的中心化明文存储设施。
