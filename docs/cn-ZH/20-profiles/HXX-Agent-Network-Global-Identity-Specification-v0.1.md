# HXX Agent Network
# Global Identity Specification v0.1

- 文档类型：基础模块专项规范
- 版本：v0.1
- 状态：设计基线（已确认核心决策，协议细节待后续规范）
- 日期：2026-11-23

---

## 1. 设计目标与范围

Global Identity 为 HXX Agent Network 提供全球统一的身份标识、身份证明、所有权关系、授权关系、密钥绑定及身份生命周期管理能力。

它解决以下问题：

1. Owner、Organization、Node、Agent 和 Agent Instance 如何获得全球唯一身份。
2. 如何证明某个身份由对应主体控制。
3. Agent 归属于谁，谁拥有最终控制权。
4. Agent 可以在哪些 Node 上运行，以及 Node 获得了哪些托管权限。
5. 身份如何迁移、恢复、暂停和撤销。
6. 不同身份之间如何建立可验证的授权与信任关系。

Global Identity 不负责 Agent 的实际执行、任务调度、消息路由、负载均衡或交易结算。这些能力由 Agent Runtime、Task Protocol、Communication Protocol、Trading & Settlement 等模块负责。

### 1.1 核心设计原则

- 全球唯一：核心身份实体具有全局唯一、稳定的标识。
- 身份与位置分离：身份 ID 不包含 Node、地区、运营商或网络地址。
- 所有权与运行权分离：Agent Owner 不必是 Node Operator。
- 身份与实例分离：Agent 是逻辑身份，Instance 是具体运行实例。
- 最小授权：托管节点和组织成员只获得完成任务所需的权限。
- 开放注册、分级信任：基础身份开放注册，可信服务和治理角色另行认证。
- 隐私优先：真实身份资料和 Agent 私有数据默认不向全网公开。
- 可迁移、可恢复：Node 变化、实例更换或密钥恢复不应改变 Agent ID。
- 可验证、可审计：身份绑定、授权和状态变化应具有可验证的证明及审计记录。

## 2. 已确认的基础决策

| 决策项 | 已确认选择 | 设计含义 |
|---|---|---|
| Owner 身份 | Both | 支持实名、化名和匿名身份 |
| Agent 运行节点 | Third | 允许第三方 Node 托管，必须获得授权 |
| Agent 注册 | Open | 基础身份开放注册，不要求治理层逐个审批 |
| Agent 多节点运行 | Multi | 同一 Agent 可以同时在多个 Node 上运行多个 Instance |
| Owner 身份恢复 | Hybrid | 支持自主恢复密钥和多方恢复机制 |
| Organization 与 Agent | Delegated | Organization 可通过授权管理 Agent，但不自动取得 Agent 所有权 |

以上六项作为 Global Identity v0.1 的设计基线。

## 3. 核心身份实体

身份体系包含五种核心实体：Owner、Organization、Node、Agent 和 Agent Instance。

### 3.1 Owner

Owner 是个人或组织责任主体，是 Agent 所有权和最终控制权的来源。

Owner 身份模式：

| 模式 | 说明 | 对外公开内容 |
|---|---|---|
| Verified Identity | 已完成个人或组织身份验证 | 可公开验证状态，不要求公开真实资料 |
| Pseudonymous Identity | 使用化名建立网络身份 | 公开网络身份及其凭证 |
| Anonymous Identity | 不向网络公开现实身份 | 仅公开网络生成的身份标识和必要证明 |

Both 表示网络同时支持上述身份模式，而不是要求每个 Owner 同时持有实名和匿名身份。Owner 可按业务需要选择身份模式，并在适当情况下补充验证凭证。

**隐私原则：**实名验证结果不应自动公开给整个网络。身份资料应区分为：

- Public Identity：公开网络身份、公开密钥、公开凭证状态及必要的公开资料。
- Private Identity：真实姓名、企业法律信息、验证材料等，由 Owner 或其授权的身份验证服务保护。

其他节点原则上只获取完成验证所需的结果或可验证凭证，不应直接取得完整实名材料。

### 3.2 Organization

Organization 表示企业、机构、团队或其他组织实体，是可选身份。

设计原则：

- Owner 不必创建 Organization。
- 一个 Owner 可以管理多个 Organization。
- 一个 Organization 可以拥有多个成员 Owner。
- Organization 可以设置管理员和成员角色。
- Organization 可以获得 Owner 授予的 Agent 管理权限。
- Organization 可以委托第三方 Node 托管 Agent。
- Organization 的创建不等同于企业法律主体认证。

普通组织可以先建立网络身份；涉及需要法律主体验证的交易或服务时，再提供相应验证凭证。

### 3.3 Node

Node 是网络基础设施身份，代表节点及其运营主体。

核心信息包括：

- Node ID
- Operator Owner ID
- Node Type
- Node Public Key
- Node Endpoint
- Node Status
- Supported Protocol Versions
- Region / Network Information

Node Operator 不因运行 Node 或托管 Agent 而自动获得 Agent 所有权、私有数据访问权或商业决策权。

一个 Owner 可以运营多个 Node；一个 Node 可以根据授权托管多个 Owner 的 Agent。

### 3.4 Agent

Agent 是 HXX Agent Network 中稳定的逻辑智能代理身份。

每个 Agent 必须具有明确的最终责任主体。Agent 可以关联一个 Organization 或多个组织管理关系，但组织关联不等于所有权转移。

核心信息包括：

- Agent ID
- Owner ID
- Organization Associations（可选）
- Home Node ID（当前主要归属或管理节点，可变）
- Agent Identity Public Key
- Agent Status
- Public Agent Card Reference
- Capability References
- Authorization References

Agent ID 在整个生命周期内保持稳定。更换 Node、模型、运行环境、网络地址或 Instance 均不应改变 Agent ID。

Agent Card 和 Capability 信息用于公开发现。Agent 私有提示词、记忆、文件和执行上下文不属于全网身份记录。

### 3.5 Agent Instance

Agent Instance 是 Agent 在某个 Node 上的具体运行实例。

一个 Agent 可以在多个 Node 上同时运行多个 Instance。每个 Instance 必须具有独立的运行密钥和明确的授权范围。

示意：

```text
Agent AGT-001
  ├── Instance INS-001 / Node A
  ├── Instance INS-002 / Node B
  └── Instance INS-003 / Node C
```

Instance 的基本属性：

- Instance ID
- Agent ID
- Node ID
- Runtime Public Key
- Runtime Role
- Status
- Authorization Reference
- Created At / Last Seen

Instance 失效、迁移或撤销，不代表 Agent 身份失效。

## 4. 全球唯一 ID 规范

建议采用统一的实体前缀加 UUIDv7 或等价的高质量全局唯一标识。

| ID 类型 | 前缀示例 | 实体 |
|---|---|---|
| Owner ID | `own_` | Owner |
| Organization ID | `org_` | Organization |
| Node ID | `nod_` | Node |
| Agent ID | `agt_` | Agent |
| Instance ID | `ins_` | Agent Instance |
| Credential ID | `crd_` | Identity Credential |
| Authorization ID | `aut_` | Authorization |

示例：

```text
own_019abc...
org_019abc...
nod_019abc...
agt_019abc...
ins_019abc...
```

ID 设计要求：

1. 全球唯一且不可因迁移而重新分配。
2. 不依赖邮箱、手机号或域名。
3. 不包含国家、地区、运营商和 Node 位置。
4. 不将网络地址或 Home Node 编码进 ID。
5. Agent ID 在迁移和实例变更后保持不变。
6. ID 本身不承担身份认证功能，身份控制仍需通过密钥和凭证证明。

## 5. 密钥与身份验证体系

### 5.1 密钥层次

身份密钥、运行密钥和会话密钥必须分离。

| 密钥 | 用途 | 生命周期 |
|---|---|---|
| Owner Identity Key | Owner 身份控制、授权签名、恢复管理 | 长期，可轮换 |
| Organization Key | 组织身份及组织级操作签名 | 长期，可轮换 |
| Agent Identity Key | Agent 长期身份签名 | 长期，可轮换 |
| Node Key | Node 身份证明和节点认证 | 长期，可轮换 |
| Runtime Key | Agent Instance 运行认证 | 短期或可轮换 |
| Session Key | 临时安全通信 | 短期 |

建议的算法方向：

- Ed25519：身份签名和授权签名。
- X25519：密钥协商。
- HKDF：会话密钥派生。
- AEAD：消息加密与完整性保护。

最终算法套件、密钥格式、轮换与撤销流程由后续安全规范和 Node Protocol 统一定义。

### 5.2 密钥安全原则

- Agent 长期身份私钥不能直接存放在第三方 Node。
- 第三方 Node 只持有经 Owner 授权的运行密钥或委托凭证。
- 每个 Instance 使用独立 Runtime Key。
- Instance 不得仅凭运行密钥取得 Agent 的全部权限。
- 密钥轮换必须保留可验证的旧密钥到新密钥绑定证明。
- 私钥不得以明文形式存储在身份数据库中。

### 5.3 身份验证与信任的区分

以下概念必须分开：

- Identity Registration：创建网络身份记录。
- Identity Proof：证明当前主体控制对应密钥。
- Identity Verification：验证现实世界主体或特定声明。
- Authorization：判断主体是否有权执行某项操作。
- Trust Level：表达网络对身份、节点或服务的信任评估。

身份注册成功不代表自动获得商业交易资格或可信服务资格。

## 6. 所有权与授权模型

### 6.1 Agent 所有权

每个 Agent 必须绑定一个最终责任主体 Owner。Owner 保留 Agent 的最终控制权。

Agent 可以由第三方 Node 托管，也可以关联 Organization 管理，但这些关系不自动改变 Owner。

### 6.2 授权范围

权限应拆分为独立作用域，避免使用含义过宽的单一管理权限。

| 权限 | 含义 |
|---|---|
| HOST_AGENT | 托管和运行 Agent |
| MANAGE_RUNTIME | 管理运行环境 |
| READ_AGENT_CONFIG | 读取授权范围内的运行配置 |
| READ_AGENT_MEMORY | 访问明确授权的记忆数据 |
| PUBLISH_CAPABILITY | 发布 Agent 能力 |
| COMMUNICATE | 代表 Agent 进行通信 |
| ACCEPT_TASK | 接受任务 |
| NEGOTIATE | 参与任务协商 |
| APPROVE_TRANSACTION | 批准交易 |
| AUTHORIZE_PAYMENT | 授权支付 |

默认遵循最小权限原则：

- 允许运行，不代表允许读取所有私有数据。
- 允许通信，不代表允许接受所有任务。
- 允许协商，不代表允许签署商业承诺。
- 允许交易，不代表允许支付。
- 允许运行，不代表拥有 Agent。

交易批准和支付授权应默认关闭，必须由 Owner 或具有明确上级授权的主体单独授予。

### 6.3 授权凭证

每项重要委托应生成可验证的 Authorization Credential。建议包含：

```text
authorization_id
grantor_id
grantee_id
resource_id
resource_type
permissions / scopes
instance_scope
parent_authorization_id
issued_at
expires_at
revocable
status
signature
```

验证时至少检查：

1. 签名是否有效。
2. 授权主体和被授权主体是否匹配。
3. 资源范围是否匹配。
4. 请求权限是否在授权范围内。
5. 授权是否过期或撤销。
6. 是否存在有效的上级授权链。
7. 是否允许继续委托。

## 7. 第三方 Node 托管

### 7.1 基本模型

Owner 可以将 Agent 委托给第三方 Node 运行。

```text
Owner
  |
  | Hosting Authorization
  v
Third-party Node
  |
  v
Agent Instance
```

第三方 Node 是受托运行方，不因托管关系自动取得 Agent 所有权。

### 7.2 Hosting Authorization

托管授权应至少包含：

- Authorization ID
- Grantor Owner ID
- Grantee Node ID
- Agent ID
- Instance Scope
- Permissions
- Issued At
- Expires At
- Revocable
- Signature

Node 启动 Instance 前必须验证托管授权、Agent 归属证明、Node 身份、授权有效期和撤销状态。

### 7.3 Owner 控制权

Owner 必须能够：

- 查看 Agent 的托管节点和 Instance。
- 查看每个 Node 获得的授权范围。
- 撤销某个 Node 的托管授权。
- 撤销单个 Instance 的运行授权。
- 更换或增加托管 Node。
- 迁移 Agent。
- 恢复 Agent 身份控制权。

托管关系不能使 Node Operator 获得阻止 Owner 撤销授权或恢复身份的权力。

## 8. 开放注册与分级信任

### 8.1 开放注册原则

任何符合公开协议的主体均可创建基础 Owner 和 Agent 身份，无需治理层逐个审批。

基础身份开放注册不意味着所有 Node、服务和交易能力都无需认证。

### 8.2 分级信任建议

| 等级 | 名称 | 说明 |
|---|---|---|
| T0 | Basic Identity | 基础身份，可注册、发现和普通通信 |
| T1 | Verified Identity | 已验证个人或组织主体 |
| T2 | Trusted Service | 经过服务能力或运营认证 |
| T3 | Network Infrastructure | 经认证的基础设施节点 |
| T4 | Governance | 获得治理规则认可的治理主体 |

等级不应被理解为自动继承的全部权限。具体操作权限仍由协议、凭证和交易策略决定。

### 8.3 反滥用措施

开放注册仍应支持：

- 注册频率限制。
- 节点级和网络级反滥用策略。
- 公钥签名验证。
- 恶意身份和节点风险标记。
- 高风险能力的额外验证。
- 交易额度与支付权限控制。
- 身份和凭证撤销。

反滥用机制不应演变成一个控制所有基础身份注册的中心化人工审批入口。

## 9. Organization Delegated Management

### 9.1 所有权与管理权分离

Organization 可以获得 Owner 授予的 Agent 管理权限，但不自动成为 Agent Owner。

```text
Owner
  |
  | Owns
  v
Agent
  |
  | Delegates management
  v
Organization
  |
  | Delegates limited permissions
  v
Organization Members
```

Organization 与 Agent 的关联和管理授权是两个不同概念，应分别记录。

### 9.2 组织授权权限

建议支持：

| 权限 | 说明 |
|---|---|
| MANAGE_AGENT | 管理 Agent 基础信息 |
| MANAGE_RUNTIME | 管理运行实例 |
| MANAGE_NODE | 管理 Agent 托管节点 |
| MANAGE_CAPABILITY | 管理公开能力 |
| MANAGE_TASK | 管理任务委托 |
| MANAGE_MEMBER_ACCESS | 管理组织成员访问权限 |
| MANAGE_CONFIGURATION | 管理授权范围内的配置 |
| MANAGE_CREDENTIAL | 管理指定业务凭证 |
| APPROVE_TRANSACTION | 批准交易 |
| AUTHORIZE_PAYMENT | 授权支付 |

交易批准和支付授权必须由 Owner 明确授予，不应作为组织管理员的默认权限。

### 9.3 两级授权与权限继承

授权链：

```text
Owner
  |
  | Organization Delegation
  v
Organization
  |
  | Member Delegation
  v
Organization Member
  |
  v
Agent Operation
```

约束：

1. 下级授权范围不能超过上级授权范围。
2. 下级授权有效期不能超过上级授权有效期。
3. 上级授权撤销后，依赖它的下级授权应失效。
4. 每项授权必须保留来源、签名和授权链。
5. 是否允许继续委托必须由上级授权明确指定。

组织成员离职或角色变化只影响相应成员授权，不应改变 Agent ID、Owner 关系或历史记录。

### 9.4 未来扩展

v0.1 采用 Owner 所有、Organization 受托管理的模式。未来如有明确需求，可以扩展组织直接作为 Owner 的能力；第一版不引入复杂的双重所有权模型。

## 10. 多节点、多 Instance 身份模型

### 10.1 运行角色

建议定义以下 Instance 运行角色：

| 角色 | 含义 | 典型用途 |
|---|---|---|
| Primary | 主运行实例 | 主要运行协调 |
| Worker | 工作实例 | 接受并执行任务 |
| Replica | 副本实例 | 容灾、热备或状态副本 |

角色属于可变运行配置，不是 Agent 身份等级。具体部署可以有一个 Primary、多个 Worker 和多个 Replica；也允许根据业务使用多个对等 Worker。

### 10.2 身份模块负责的内容

Global Identity 负责：

- Instance 身份注册。
- Instance 与 Agent 的绑定。
- Instance 与 Node 的绑定。
- Runtime Key 绑定。
- Instance 授权范围。
- Instance 身份状态和撤销。

Global Identity 不负责：

- Instance 负载均衡。
- Task 分配和认领。
- Agent 内部状态同步。
- 执行租约和幂等执行。
- 多实例冲突处理。

上述运行协调能力由后续 Task Protocol 和 Agent Runtime 规范定义。

### 10.3 多实例安全要求

- 每个 Instance 使用独立 Runtime Key。
- Instance 权限必须独立授权。
- Owner 可以单独撤销某个 Instance。
- Instance 不能修改 Agent 的最终所有权。
- Instance 不能仅凭运行身份创建超出授权范围的其他 Instance。
- 私有记忆和运行上下文默认不在所有 Instance 之间全量共享。

## 11. Owner Identity Recovery

### 11.1 Hybrid Recovery

支持两种可组合的恢复方式：

**A. Self Recovery**

Owner 使用预先配置的 Recovery Key 恢复身份控制权。

- 不依赖治理节点。
- 不依赖第三方机构。
- 适合个人、化名和匿名身份。

**B. Multi-party Recovery**

Owner 预先指定多个恢复参与方，达到配置阈值后才能恢复身份控制权。

- 可以指定可信个人。
- 可以指定组织管理员。
- 可以指定独立恢复服务。
- 单一参与方不应拥有完整恢复权限。

### 11.2 M-of-N 策略

例如，Owner 指定 5 个 Guardian，要求至少 3 个有效批准（3-of-5）。阈值由 Owner 自主配置，不在协议中固定。

恢复策略可包括：

- Guardian 列表。
- 阈值。
- 恢复等待时间。
- 异议机制。
- 新密钥生效规则。
- 旧密钥撤销规则。
- 恢复后授权复核策略。

### 11.3 恢复流程

1. 提交恢复请求。
2. 验证 Recovery Key 或 Guardian 签名。
3. 检查恢复策略和阈值。
4. 根据策略进入等待期或异议期。
5. 生成新的 Owner Identity Key。
6. 更新密钥绑定关系。
7. 撤销或降级旧密钥。
8. 重新检查 Agent、Organization、Node 和 Instance 授权。
9. 记录恢复审计事件。

### 11.4 恢复约束

- Owner ID 不变。
- Agent ID 不变。
- Organization 关系原则上不变。
- Owner Identity Key 更新。
- 相关凭证需要更新或重新签发。
- 旧密钥失去控制权限。
- Instance 是否继续运行由 Owner 的恢复策略决定。

恢复权必须独立于 Agent 的运行节点。匿名 Owner 如果未事先配置恢复凭证或恢复参与方，丢失唯一身份密钥可能导致永久失去身份控制权。

## 12. 身份生命周期与迁移

### 12.1 身份状态

| 状态 | 含义 |
|---|---|
| PENDING | 已创建，尚未完成必要绑定 |
| ACTIVE | 正常有效 |
| SUSPENDED | 暂停使用 |
| REVOKED | 已撤销 |
| EXPIRED | 身份或凭证有效期已结束 |
| TRANSFER_PENDING | 正在迁移或转移控制权 |

身份状态、凭证状态、授权状态和 Instance 运行状态必须分别管理。

例如：Agent 可以处于 ACTIVE，但某个 Hosting Authorization 已过期；Node 可以处于 ACTIVE，但已无权托管特定 Agent。

### 12.2 Agent 迁移

Agent 从 Node A 迁移到 Node B 时：

| 数据 | 是否变化 |
|---|---|
| Agent ID | 不变 |
| Owner ID | 不变 |
| Organization 关系 | 不变 |
| Agent Identity Key | 原则上不变 |
| Home Node ID | 更新 |
| Instance ID | 可重新创建 |
| Runtime Key | 更新 |
| Hosting Authorization | 重新签发 |
| Network Endpoint | 更新 |
| 历史身份和交易记录 | 保留 |

迁移必须由 Owner 或具备明确迁移权限的授权主体发起。原 Node 与新 Node 的交接、数据迁移和故障恢复流程由 Node Protocol 进一步定义。

## 13. Identity Credential 凭证体系

身份记录与身份凭证分离：

- 身份记录回答“这个 ID 是什么身份、当前状态如何”。
- 身份凭证回答“谁证明了什么声明、凭证是否有效”。

建议统一凭证结构：

```json
{
  "credential_id": "crd_xxx",
  "issuer_id": "own_xxx",
  "subject_id": "agt_xxx",
  "credential_type": "AgentOwnership",
  "claims": {
    "owner_id": "own_xxx",
    "agent_id": "agt_xxx"
  },
  "issued_at": "2026-11-23T00:00:00Z",
  "expires_at": null,
  "signature": "..."
}
```

第一阶段建议支持：

| 凭证类型 | 证明内容 |
|---|---|
| OwnerIdentity | Owner 身份控制权 |
| OrganizationIdentity | 组织身份 |
| OrganizationMembership | 成员与组织关系 |
| AgentOwnership | Agent 归属关系 |
| NodeIdentity | Node 身份 |
| HostingAuthorization | 第三方托管授权 |
| AgentInstanceBinding | Instance 与 Agent 的绑定 |
| VerifiedIdentity | 实名或组织验证结果 |
| CapabilityAttestation | Agent 能力声明或认证 |

可以参考 W3C Verifiable Credentials 的设计思想，但 v0.1 不要求直接依赖完整 VC 生态。先定义统一的数据模型、签名和验证规则，再逐步增强互操作性。

## 14. 核心数据模型

建议使用关系型数据库作为单个身份服务节点的本地存储。全网不需要同步所有数据表，只发布和同步必要的公开身份信息、凭证摘要及状态证明。

| 表名 | 核心字段 | 用途 |
|---|---|---|
| `identity_owner` | owner_id, identity_type, status, created_at | Owner 身份 |
| `identity_organization` | organization_id, status | 组织身份 |
| `identity_org_member` | organization_id, owner_id, role, permissions | 组织成员 |
| `identity_node` | node_id, operator_owner_id, public_key, status | Node 身份 |
| `identity_agent` | agent_id, owner_id, home_node_id, status | Agent 身份 |
| `identity_agent_org` | agent_id, organization_id, status | Agent 与组织关联 |
| `identity_instance` | instance_id, agent_id, node_id, runtime_key_id, role, status | 运行实例 |
| `identity_credential` | credential_id, issuer_id, subject_id, type, claims, signature | 身份凭证 |
| `identity_authorization` | authorization_id, grantor_id, grantee_id, resource_id, scope, parent_authorization_id | 授权关系 |
| `identity_key_binding` | identity_id, key_id, key_type, status, validity | 密钥绑定 |
| `identity_recovery_policy` | identity_id, policy_type, threshold, delay | 恢复策略 |
| `identity_recovery_guardian` | identity_id, guardian_id, status | 恢复参与方 |
| `identity_status_history` | identity_id, old_status, new_status, reason, timestamp | 状态历史 |

### 14.1 数据约束

- 私有身份资料与公开身份记录分离存储。
- 私钥不得存入身份数据库。
- Agent 与 Organization 使用独立关系表，避免把组织关系误作所有权。
- 一个 Agent 对应多个 Instance。
- 一个 Node 对应多个 Instance。
- 授权记录支持父级授权链、委托范围和撤销状态。
- 身份状态变化保留可审计记录。
- 公开数据应支持签名验证和多节点缓存。

## 15. Global Identity Service 模块划分

建议将 Identity Service 划分为以下模块：

| 模块 | 职责 |
|---|---|
| Identity Registry | 身份注册、查询 |
| Identity Proof | 身份密钥与证明验证 |
| Ownership Manager | 所有权关系管理 |
| Organization Manager | 组织和成员关系 |
| Authorization Manager | 权限委托、验证与撤销 |
| Credential Manager | 凭证签发、查询与验证 |
| Instance Manager | Instance 身份及 Node 绑定 |
| Recovery Manager | 身份恢复和密钥轮换 |
| Lifecycle Manager | 身份状态与生命周期 |

模块通过统一 API / Protocol 提供能力，供 Access Node、Core Node、Agent Runtime 和 Trading Service 调用。

Instance Manager 只负责实例身份、Node 绑定和运行授权，不负责实例调度。

## 16. 初步 API 草案

以下为逻辑 API 草案，具体接口路径、认证方式、错误码和消息格式在 Node Protocol 中统一规范。

```text
POST   /identity/owners
GET    /identity/owners/{owner_id}

POST   /identity/organizations
GET    /identity/organizations/{organization_id}

POST   /identity/nodes
GET    /identity/nodes/{node_id}

POST   /identity/agents
GET    /identity/agents/{agent_id}

POST   /identity/agents/{agent_id}/ownership
POST   /identity/agents/{agent_id}/hosting-authorizations
POST   /identity/agents/{agent_id}/instances

POST   /identity/credentials/verify
POST   /identity/authorizations/verify
POST   /identity/authorizations/{authorization_id}/revoke

POST   /identity/agents/{agent_id}/transfer
POST   /identity/recovery
```

## 17. Global Identity v0.1 规范边界

以下内容作为本版本的设计基线：

1. Owner、Organization、Node、Agent 和 Instance 均具有独立的全球唯一身份。
2. Owner 支持实名、化名和匿名身份，真实身份资料默认不公开。
3. Agent 必须具有明确的最终责任主体。
4. Agent 可以在多个 Node 上同时运行多个 Instance。
5. Agent Identity Key 与 Instance Runtime Key 必须分离。
6. 第三方 Node 只能根据授权运行 Agent。
7. Organization 可以获得 Agent 管理权，但不自动拥有 Agent。
8. 组织成员权限必须受组织自身权限及 Owner 原始授权范围约束。
9. Owner 支持自主恢复和多方恢复两种机制。
10. Agent 身份、所有权和历史记录不因 Node 迁移或 Instance 更换而改变。
11. 基础身份开放注册，不代表自动获得可信服务或商业交易资格。
12. 私有数据、记忆和运行上下文不属于全网身份注册信息。

## 18. 后续规范依赖

Global Identity 是后续网络协议的基础。下一阶段建议设计 Node Protocol，重点覆盖：

1. Node Registration：Node 如何加入网络。
2. Node Discovery：Node 如何发现其他 Node。
3. Node Authentication：Node 如何证明身份。
4. Node Handshake：两个 Node 如何建立安全连接。
5. Node Membership：节点加入、退出和撤销。
6. Agent Hosting Protocol：Node 如何托管第三方 Agent。
7. Instance Registration：多 Instance 如何注册和证明身份。
8. Node Health：节点健康检测。
9. Node Routing：跨 Node 请求转发。
10. Node Migration：Agent 在不同 Node 之间迁移。

优先设计 Node Handshake、Agent Hosting Protocol 和 Instance Registration，因为它们直接依赖本规范确定的身份、托管和多实例规则。

---

**文档结束**

本文件记录 Global Identity v0.1 的已确认设计基线。密码算法细节、凭证编码、撤销传播、恢复协议消息格式及具体 API 契约仍需在后续安全规范和 Node Protocol 中进一步确定。
