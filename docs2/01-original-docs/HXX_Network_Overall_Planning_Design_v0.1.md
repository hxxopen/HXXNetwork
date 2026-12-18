# HXX Network 总体规划设计
**文档版本：** v0.1  
**状态：** 总体规划基线（待分阶段细化）  
**项目名称：** HXX Network  
**文档语言：** 中文  
**最后更新：** 2026-12-08

---

## 1. 文档目的

本文档确立 HXX Network 的总体定位、系统组成、职责边界、核心架构、关键设计原则和后续设计路线，作为后续详细设计的统一入口。

HXX Network 整合此前独立推进的以下设计：

- HXX Agent Network：开放式 Agent 网络基础设施与通信体系。
- HXX Agent Browser：面向用户的应用运行与交互环境。
- HXX Agent Gateway：面向应用和 Agent 的业务服务层。

整合的目标不是把三个系统做成一个大型单体程序，而是在统一项目与标准体系下，形成职责清晰、可独立部署、可独立运营、可互联协作的开放生态。

本文档是总体规划，不替代既有已经确认的协议和技术决策，也不意味着所有新增建议均已冻结。后续详细设计必须区分“已确认决策”“继承设计”“建议方案”和“待确认事项”。

## 2. 项目定位

### 2.1 总体定义

**HXX Network 是面向 AI 时代的开放式智能体网络与应用生态系统（Open Agent Network & Application Ecosystem）。**

它不仅提供 Agent 之间的通信能力，也提供应用运行、业务服务、身份信任、注册发现、跨域互联和开放标准，使应用、Agent、Capability、Gateway、Node 能够在不同组织、不同网络和不同运行环境中协同工作。

HXX Network 的目标是建立一个开放生态：

1. 应用可以由不同开发者开发，并在兼容的 Browser 中运行。
2. Agent 可以独立存在，并被多个应用或 Gateway 使用。
3. Gateway 可以由不同组织独立运营，为应用提供业务服务。
4. Node 可以由个人、企业、区域组织或公共运营者部署。
5. 网络通过开放标准实现节点互联、服务注册、发现、验证和通信。
6. 参与者不必依赖单一官方服务商，可以选择不同的 Browser、Gateway、Runtime 和 Network 节点。

### 2.2 不是什么

HXX Network 不应被定义为：

- 单一 AI 聊天应用；
- 单一 Agent 执行平台；
- 单一云端业务后台；
- 由一个中心服务器代理所有业务流量的封闭网络；
- 仅仅是一个 Agent 通信协议；
- 强制所有应用、Agent 和数据都运行在官方云端的 SaaS 系统。

### 2.3 核心价值

- **开放互联：** 不同运营者的节点、Gateway、Agent 和应用可以互操作。
- **标准统一：** 通过开放标准降低应用和服务之间的适配成本。
- **多方自治：** 参与者可以独立部署、运营和管理自己的服务。
- **可信协作：** 通过身份、授权、验证、审计和信誉机制建立协作基础。
- **弹性可靠：** 通过多节点连接、目录复制、故障检测和切换提高网络可用性。
- **运行自由：** 支持本地、云端、企业私有和第三方运行环境。
- **生态扩展：** 支持垂直目录、专业服务、商业交易和第三方扩展。

## 3. 总体组成

HXX Network 由三个核心系统和一个独立标准体系组成。

### 3.1 HXX Agent Browser

**定位：客户端应用运行环境。**

负责应用的加载、运行、渲染、交互以及用户侧的权限和任务体验。

主要职责：

- Application Loader：应用发现、获取、加载和版本管理。
- Application Runtime：应用生命周期和运行管理。
- Declarative UI Runtime：标准声明式 UI 的解释和渲染。
- Web UI Runtime：支持 HTML、CSS、JavaScript 应用界面。
- Runtime API：向应用提供标准化宿主能力。
- Agent Runtime Client：连接和使用 Agent 服务。
- Task Runtime Client：发起、跟踪和管理任务。
- Capability Runtime Client：发现和调用能力服务。
- Permission Manager：用户授权、权限检查和权限提示。
- Session Manager：用户会话和应用会话管理。
- Data Renderer：结构化数据和内容呈现。
- Artifact Viewer：文件、报告及其他任务产物展示。
- Security Sandbox：应用隔离和运行安全控制。

Browser 是用户侧统一入口，但不意味着所有任务都必须在 Browser 本地执行，也不意味着所有请求都必须经过官方 Gateway。

### 3.2 HXX Agent Gateway

**定位：Agent 应用业务服务层。**

Gateway 面向 Browser、应用、Agent 和外部服务提供业务 API 与业务流程能力。它类似传统 Web 系统中的业务后端与 API 服务层，但增加 Agent、Task、Capability 等领域能力。

主要职责：

- Application API：为应用提供业务接口。
- User & Account：账户、组织和用户业务管理。
- Session Management：业务会话管理。
- Application Service：应用相关业务逻辑。
- Task Service：任务创建、执行状态管理和结果交付。
- Agent Management：Agent 接入、配置和生命周期管理。
- Agent Routing / Selection：Agent 选择与路由。
- Agent Coordination：多 Agent 协作编排。
- Capability Service：能力接入、调用和组合。
- Model Provider：模型服务接入与配置。
- Data & Artifact：业务数据及任务产物管理。
- Result Delivery：结果回传和通知。
- Billing & Commerce：可选的计费、交易和商业服务。

Gateway 是业务服务的组织者和调度者，不应被视为所有 Agent 或 Capability 的唯一执行者。Agent Runtime 和 Capability Provider 可以由 Gateway 运营者、第三方、企业或用户本地独立运行。

Gateway 不负责全球网络治理、信任根管理或核心节点发现；这些能力由 HXX Network Infrastructure 提供。

### 3.3 HXX Network Infrastructure

**定位：开放网络基础设施。**

该部分继承并演进原 HXX Agent Network，是 HXX Network 的网络基础。

主要职责：

- 网络治理和协议版本管理；
- Node 身份、准入和信任；
- Gateway、Agent、Capability 和 Node 注册；
- Directory 目录索引、查询和联邦；
- 分布式发现和节点互联；
- 标准通信与消息传输；
- 跨区域路由；
- 节点健康检测和故障处理；
- 多节点冗余、数据复制和故障切换；
- 网络安全、撤销和治理事件传播；
- 审计、信誉及交易基础设施。

Network Infrastructure 不应成为所有业务请求的强制中心代理。它提供寻址、发现、信任和互联能力；业务内容和任务数据原则上由通信双方直接交换，只有在网络条件、安全策略或隐私要求下才使用 Relay 等中继能力。

### 3.4 HXX Agent Standards

**定位：独立、开放、可演进的标准体系。**

标准体系不属于 Browser、Gateway 或 Network 的某一个实现。三个系统都应遵循相关标准，同时允许不同厂商实现兼容产品。

建议按以下模块组织：

1. Application Specification
2. UI & Interaction Specification
3. Agent Specification
4. Capability Specification
5. Task Specification
6. Data & Semantic Specification
7. Runtime API Specification
8. Communication & Collaboration
9. Security & Trust
10. Conformance & Governance

标准负责定义对象模型、数据格式、接口行为、交互约束、安全要求和兼容性规则。具体实现可以不同，但应通过一致性测试验证互操作能力。

## 4. 系统边界与协作关系

### 4.1 逻辑关系

```text
                 HXX Agent Standards
        （统一对象模型、接口、协议与兼容规范）
                           |
       +-------------------+-------------------+
       |                   |                   |
 HXX Agent Browser  HXX Agent Gateway  HXX Network Infrastructure
       |                   |                   |
       +------ 应用/API ---+                   |
                           +---- 注册/发现/信任+
                                               |
                                    Network Nodes
                               Governance / Core / Access
```

以上表示逻辑职责关系，不代表必须采用单一部署拓扑。

### 4.2 典型交互

- Browser → Gateway：应用 API、任务请求、业务数据和结果交付。
- Gateway → Network：注册、发现、身份验证、寻址和跨域通信。
- Network ↔ Network：节点互联、目录联邦、状态同步和消息传输。
- Gateway → Agent Runtime / Capability Provider：任务分发、工具调用和结果收集。
- Browser → Local Agent：在用户授权和运行条件允许时，可以直接使用本地 Agent。
- Browser → Network：在适当场景下，可直接发现公开应用、Agent 或服务。
- Private Gateway / Private Network：企业可在私有环境中完成业务处理、注册发现和通信。

### 4.3 边界原则

1. Browser 是客户端运行环境，不承担全球网络治理。
2. Gateway 是业务服务层，不等同于 Network，也不是全球注册中心。
3. Network 是开放网络基础设施，不实现每个应用的具体业务逻辑。
4. Standards 是独立规范，不与某个单一产品实现绑定。
5. Agent Runtime 和 Capability Provider 可以独立于 Gateway 部署。
6. 三个核心系统可独立部署、独立运营和独立升级。
7. 可以根据部署场景组合部署，但物理组合不能模糊逻辑职责边界。

## 5. HXX Network Infrastructure 网络架构

原 HXX Agent Network 已形成的三层拓扑继续保留，作为 Network Infrastructure 的内部结构。

### 5.1 Governance Layer（治理层）

负责网络规则、信任根和治理决策。

主要职责：

- 网络治理规则和协议标准版本治理；
- 核心节点准入、退出及资格管理；
- 信任根和安全策略管理；
- 扩展及相关注册规则管理；
- 治理决议的形成、签署和发布；
- 安全事件和治理记录管理。

治理层只同步网络运行所必需的规则、决议、信任根和核心节点注册等信息，不要求同步全网所有 Agent 明细、业务消息、交易内容或私有数据。

治理数据的复制、签署和确认机制应根据治理规则设计，不能简单等同于普通目录索引的最终一致性。

### 5.2 Core Network Layer（核心网络层）

负责网络主干、跨区域发现、目录索引和节点协作。

主要职责：

- Gateway、Agent、Capability 和 Node 的注册发现；
- Directory 索引与副本同步；
- DHT、Federated Discovery、Bootstrap 和 Peer Discovery；
- 节点健康检查和状态传播；
- 动态路由和跨区域互联；
- 故障隔离、冗余和故障切换；
- 必要目录数据和网络元数据的多节点复制。

核心节点不是唯一中央服务器。多个 Core Node 通过协作构成网络主干，支持节点动态加入和退出。

可区分 Public Core Node、Trusted Core Node 等运营或信任属性。节点类别、节点角色和节点能力应分开建模，避免把不同维度混为一个字段。是否允许单个节点同时承担 Core 与 Access 等多种角色，留待节点模型详细设计。

### 5.3 Access Network Layer（接入网络层）

负责各类参与者接入网络，以及本地网络服务。

可能的节点形态：

- 个人节点；
- 企业节点；
- 区域节点；
- 私有网络节点；
- 标准接入节点；
- 具备多种职责的混合部署节点。

主要职责：

- Agent 和 Gateway 接入；
- 本地服务发现和消息转发；
- 连接一个或多个 Core Node；
- 管理本地服务、私有数据和执行环境；
- 在上游 Core Node 故障时切换到其他可用 Core Node。

## 6. Directory、注册与发现体系

### 6.1 设计目标

Directory 是 HXX Network 的核心基础能力之一，承担类似域名服务、服务注册中心和开放服务目录的综合角色。

它不仅保存名称和网络地址，还应支持结构化检索、签名声明、状态查询、验证信息和跨目录联邦。

Directory 融入 Core Network Layer，不作为新增网络层。

### 6.2 目录类型

建议至少包括：

| 目录 | 主要内容 |
|---|---|
| Node Directory | 网络节点及其可用服务信息 |
| Gateway Registry / Directory | Gateway 注册信息、服务范围和接入信息 |
| Agent Registry / Directory | Agent 身份、公开描述、服务端点和能力声明 |
| Capability Directory | 可独立发现和调用的能力索引 |
| Trust Registry | 身份凭证、验证状态和撤销信息 |
| Specialized Directory | 行业、地区或专业领域的垂直目录 |

Directory Federation 负责不同目录之间的互联、查询和必要的数据同步。

Directory Provider 是否作为独立注册对象，以及其治理与可信度模型，属于后续详细设计事项。

### 6.3 注册对象关系

必须区分 Gateway 注册和 Agent 注册：

- 一个 Gateway 可以提供多个 Agent 服务。
- 一个 Agent 可以独立注册，不必绑定到某个 Gateway。
- 一个 Agent 可以通过多个 Gateway 对外提供服务。
- 一个 Application 可以调用多个 Agent。
- 一个 Agent 可以服务多个 Application。
- Capability 可以独立存在，不必由 AI Agent 提供。
- 一个 Capability 可以被多个 Agent 或应用复用。

注册关系应支持多对多，不得强行设计为一对一。

### 6.4 权威记录与发现索引

必须区分：

- **权威注册记录：** 由主体或其授权注册机构管理，包含签名、版本、状态和必要的证明。
- **发现索引副本：** 由多个 Core Node 缓存、复制和同步，用于提高查询效率和可用性。

缓存索引不能替代实时身份、授权或撤销状态检查。目录查询结果应携带足够的来源、版本和验证信息，以便调用方判断是否可信和是否需要重新验证。

### 6.5 目录公开范围

目录只公开发现和互操作所必需的信息，不应默认公开：

- Agent 内部提示词；
- 模型权重；
- 私有记忆；
- 用户私有数据；
- 未授权的内部工具配置；
- 其他不适合公开的运行时机密。

### 6.6 目录生态

未来可以存在：

- 官方公共 Directory；
- 金融、开发、翻译等垂直目录；
- 企业私有 Directory；
- 区域或行业导航服务；
- 第三方 Directory Provider。

网络应提供开放的目录互操作机制，而不是要求所有目录都由单一官方运营者维护。

## 7. 身份、信任与验证

### 7.1 身份对象

至少区分以下身份实体：

- Owner：资产或主体的所有者；
- Organization：组织实体；
- Node：网络节点；
- Agent：逻辑 Agent 身份；
- Agent Instance：Agent 的具体运行实例。

身份 ID 应具有全球唯一性，并尽量与物理位置、单一 Gateway 或单一 Node 解耦。

### 7.2 身份关系原则

- Agent 身份不绑定唯一 Home Node。
- 一个组织可以拥有多个 Gateway 和多个 Agent。
- 一个 Agent 可以通过多个 Gateway 被访问。
- Owner 授权迁移不应被误解为身份变化。
- Operator 不等于 Owner。
- 长期身份密钥与运行时密钥分离。
- 支持授权、撤销、轮换和迁移。

### 7.3 验证类型

必须分开处理：

1. **Identity Verification：** 身份是否真实、凭证是否有效。
2. **Legitimacy Verification：** 注册或运营是否符合相应规则。
3. **Capability Verification：** 能力声明是否经过验证，以及验证范围。
4. **Reputation & Performance：** 实际服务表现、可靠性和信誉。

不能仅给 Agent 一个永久的“认证通过”标签。验证记录应有签发者、时间、范围、版本、有效期和撤销信息等可审计属性。

历史验证记录与当前接受策略分离。算法或策略更新不应任意改写历史证明；安全事件应通过独立事件、验证记录和重新背书处理。

## 8. 通信与互操作

### 8.1 通信目标

HXX Network 应提供标准化通信方式，使不同实现的 Browser、Gateway、Node、Agent 和 Capability Provider 能够互相发现并交换信息。

通信设计需要覆盖：

- 节点发现和连接建立；
- 身份认证与授权；
- 消息封装和传输；
- 请求、响应和异步事件；
- 流式数据；
- 任务状态与结果传递；
- 错误处理、重试和超时；
- 连接恢复和故障切换；
- 版本协商与兼容性。

### 8.2 连接策略

建议遵循：

1. 条件允许时优先建立通信双方之间的直接连接。
2. 直连不可用时，可使用经过授权的 Relay。
3. 网络条件允许时，Relay 路径可以升级为直连。
4. 不要求所有流量都经过 Core Node。
5. Relay 的访问权限、可见数据、保留策略和审计要求必须明确。

### 8.3 外部协议适配

MCP、A2A 等外部协议可作为生态接入和互操作对象，但不能替代 HXX Network 的完整标准体系。

应明确区分：

- HXX 内部网络通信和底层协议；
- Agent、Capability、Task 的语义和交互标准；
- 与外部协议的适配层。

ASMP 继续承担既有通信/协作底层协议职责。更高层标准定义应用和 Agent 如何使用这些能力，以及如何适配外部协议，避免重复定义。

## 9. 高可用、冗余与故障切换

### 9.1 基本目标

网络不能依赖单个 Core Node。若某个核心节点 A 故障，附近或已连接的 B、C 等节点应能继续提供其具备的数据和服务能力。

### 9.2 设计原则

- Access Node 应支持连接多个相互独立的 Core Node。
- Bootstrap 入口不应成为单点依赖。
- 结合 DHT、Federated Index 和 Peer Discovery 寻找替代节点。
- 通过多来源健康观察降低单点误判。
- Core Node 之间复制必要的 Directory 索引和网络元数据。
- 节点恢复后能够重新同步并恢复正常参与。
- 路由策略支持主路径优先和故障切换。

### 9.3 节点状态

建议至少区分：

- `ACTIVE`
- `DEGRADED`
- `OFFLINE`
- `REVOKED`

节点暂时不可达不等于其身份被撤销。网络健康状态和身份/信任状态必须分开判断。

### 9.4 不同数据的一致性要求

不能对所有数据采用同一种一致性策略：

| 数据类型 | 设计方向 |
|---|---|
| 公共目录发现索引 | 多副本、可接受受控的最终一致性 |
| 身份凭证与撤销状态 | 更严格的有效性检查 |
| 治理决议 | 遵循治理层签署和确认规则 |
| Gateway 业务数据 | 由 Gateway 自身的数据和恢复机制负责 |
| Agent 任务状态 | 由任务执行方持久化并负责恢复 |
| 私有数据 | 按数据所有者的授权和隐私策略管理 |

故障切换不应被描述为所有业务请求都能无感恢复，也不能承诺所有数据实时一致。切换能力取决于数据复制、任务执行语义和服务自身的恢复设计。

## 10. 横向基础能力

以下能力横跨 Browser、Gateway 和 Network，但应保持职责边界：

### 10.1 Identity & Trust
统一身份、凭证、授权、信任链和撤销机制。

### 10.2 Security & Risk
安全策略、权限隔离、风险识别、滥用防护和安全事件响应。

### 10.3 Trading & Settlement
为服务交易、计费、结算和商业协作提供可扩展基础。具体商业规则由应用或业务服务实现。

### 10.4 Audit & Reputation
支持操作审计、服务记录、信誉评价和可验证的历史证据。

这些横向能力不意味着所有业务都必须由 HXX 官方集中运营。应允许不同组织按标准独立提供相应服务。

## 11. 应用、Agent 与 Capability 的生态关系

HXX Network 采用解耦的多对多模型：

- Application 不一定拥有自己的 Agent，可以调用外部 Agent。
- 一个 Application 可以调用多个 Agent。
- 一个 Agent 可以服务多个 Application。
- Agent 可以独立存在于网络中。
- Capability 可以由独立 Provider 提供，并被多个 Agent 或应用复用。
- Gateway 可以管理和调度多个 Agent，但不拥有这些 Agent 的全部身份或执行权。
- Browser 负责用户侧体验和授权，不强制承载所有执行逻辑。

这套关系是开放生态的基础，详细对象模型和引用关系由后续 Standards 设计确定。

## 12. 部署与运营模式

### 12.1 独立部署

三个核心系统应支持独立部署：

- Browser：桌面端或其他受支持客户端环境。
- Gateway：云端、企业私有环境或第三方服务环境。
- Network Node：公共网络、区域网络、企业网络或个人节点。

### 12.2 组合部署

在资源有限或简化运维的场景中，允许同一运营者组合部署 Gateway 与部分 Network Node 能力，或将多个组件部署在同一基础设施中。

组合部署必须保持清晰的逻辑接口、权限边界、生命周期和升级边界，不能因此把 Gateway 与 Network 混成同一职责模块。

### 12.3 私有化部署

企业可以部署私有 Gateway、私有 Access Node 和私有 Directory，并按策略选择：

- 完全私有运行；
- 与公共 Network 有限互联；
- 只同步允许公开的目录信息；
- 对外部 Agent 或 Capability 进行受控访问。

## 13. 商业生态与第三方参与

HXX Network 应允许多方参与，而不是把所有商业服务集中到平台自身：

- Browser 开发者；
- Gateway 运营者；
- Core Node 运营者；
- Access Node 运营者；
- Agent 开发者和运营者；
- Capability Provider；
- Directory Provider；
- 应用开发者；
- 行业服务商和交易服务商。

HXXAIShop 等业务产品可以作为生态中的独立应用或服务提供者参与网络，不属于 Network Infrastructure 的内置组成部分。

商业身份、服务身份和网络节点身份应保持清晰区分。Agent 可以作为工具或服务渠道，但不能替代实际资产或商户所有者的身份认证。

## 14. 已有设计继承与决策状态

### 14.1 明确继承的设计

以下内容来自此前 HXX Agent Network 及 ASMP 设计，应在整合过程中保留：

- Governance / Core Network / Access Network 三层网络拓扑；
- Core Node 与标准接入节点的基本架构；
- 分布式发现、节点互联和必要数据复制；
- 多 Core Node 连接、故障隔离和切换方向；
- 身份对象分层及 Agent 身份与单一节点解耦；
- Identity、Trust、Security、Audit、Reputation 等横向能力；
- ASMP 已确认的标识、规范和密码学约束；
- 历史证明与当前验证策略分离的原则。

### 14.2 ASMP 已确认约束

以下为已确认的协议决策，后续设计不得擅自改变：

- ASMP 标识：`hxx.asmp.v1`
- JSON Schema：2020-12
- Canonicalization：RFC 8785 JCS + UTF-8
- 不额外执行 Unicode NFC/NFD 归一化
- Hash：SHA-256
- Hash 编码：Base64URL，无填充
- Ed25519 Suite ID：`HXX-ASMP-ED25519-SHA256-V1`
- 已发布的 Algorithm ID / Suite ID 永不重新解释
- 历史验证与当前接受策略分离
- 算法弃用不自动使历史对象失效
- 安全事件通过独立事件、验证记录和重新背书处理，不覆盖历史 Proof
- 证明、验证和策略分离

### 14.3 尚不能视为冻结的事项

以下属于总体建议或待详细设计事项，除非后续明确决策，不应当作已经冻结的规范：

- 所有节点类别、角色和能力的完整枚举；
- Directory Provider 是否作为独立注册对象；
- Directory 权威记录的具体治理与授权模型；
- DHT、Federated Discovery 和目录索引的具体组合及参数；
- 具体传输协议组合和连接协商细节；
- Relay 的具体协议、部署和计费模式；
- Gateway 内部模块的最终拆分；
- Browser Runtime 的最终技术实现；
- 一致性、复制、恢复和故障切换的详细算法；
- 交易、结算和信誉系统的具体业务模型；
- 具体数据库、中间件和部署技术选型。

技术方向可以在后续详细设计中评估。此前讨论过 Go、libp2p、Kademlia DHT、HTTP/3、HTTP/2 和 QUIC 等方向，但除非在对应技术决策中正式确认，不应一概视为最终锁定。

## 15. 设计约束与工程原则

1. **先定义边界，再定义实现：** 不因某种技术方便而混淆 Browser、Gateway 和 Network 的职责。
2. **标准与实现分离：** 标准应允许多个独立实现。
3. **开放而非强制中心化：** 核心网络提供发现和互联，不成为所有业务流量的必经代理。
4. **身份与位置分离：** Agent 身份不能绑定单一 Gateway 或 Node。
5. **权威数据与缓存分离：** Directory 索引不能取代权威注册和撤销检查。
6. **证明与策略分离：** 历史 Proof 不应被新策略覆盖或改写。
7. **可靠性诚实表达：** 区分可用性、数据一致性和任务可恢复性，不承诺无法保证的无感切换。
8. **隐私最小化：** 只传播网络运行和服务发现所必需的数据。
9. **渐进式实现：** 先建立可互操作的最小闭环，再扩展高级能力。
10. **兼容性可验证：** 通过规范、测试套件和一致性验证，而不是仅依赖文档声明。
11. **可独立演进：** Browser、Gateway、Network 和 Standards 分别维护版本与升级策略。
12. **避免过度设计：** 详细设计应服务于可实现的产品目标，优先形成可运行、可测试、可部署的 V1。

## 16. 后续详细设计路线

建议按以下顺序推进，逐步形成完整的 HXX Network 设计基线。

### Network-01：总体架构与系统边界
- 项目目标、范围和非目标；
- 三个核心系统与标准体系的职责边界；
- 核心实体和关系；
- 系统交互模型；
- 部署边界和信任边界；
- V1 范围与阶段规划。

### Network-02：原 HXX Agent Network 设计迁移
- Governance Layer 详细设计；
- Core Network Layer 详细设计；
- Access Network Layer 详细设计；
- 节点身份、类别、角色和能力模型；
- 节点生命周期；
- 节点互联、冗余和故障切换；
- 既有 ASMP 规范的归属和引用关系。

### Network-03：Directory 与注册发现体系
- 注册对象和注册关系；
- 权威注册记录；
- 发现索引与副本；
- 查询模型和过滤机制；
- Directory Federation；
- 验证、撤销和缓存一致性；
- 公共、垂直和私有目录。

### Network-04：HXX Agent Gateway 业务服务架构
- Gateway 边界和模块；
- Application API；
- 用户、组织和会话；
- Agent、Capability 和 Task 服务；
- 路由、编排和结果交付；
- Provider 接入；
- 数据、产物和可选商业能力。

### Network-05：HXX Agent Browser 运行环境
- 应用包和加载机制；
- Application Runtime；
- Declarative UI Runtime；
- Web UI Runtime；
- Runtime API；
- 权限和沙箱；
- Agent、Task、Capability 客户端；
- 数据与产物呈现。

### Network-06：统一接口与互操作
- Browser—Gateway API；
- Gateway—Network API；
- Node 间通信；
- Agent 与 Capability 调用；
- 事件、消息和任务模型；
- 外部协议适配；
- 版本协商与一致性测试。

### Network-07：部署、治理与商业生态
- 公共网络部署；
- 企业私有部署；
- 节点运营和治理；
- 安全与合规；
- 交易、结算和信誉；
- 第三方生态接入；
- 版本治理和长期演进。

## 17. 当前阶段建议

当前阶段首先完成 Network-01 和 Network-02：

1. 先将总体架构、系统边界和核心实体关系正式冻结为设计基线。
2. 再把原 HXX Agent Network 已完成的治理、节点、通信、身份和安全设计迁移到新项目结构中。
3. 迁移时以既有已确认决策为准，不重新讨论已经确定的事项。
4. 对尚未明确的新增设计单独列出决策项，避免把提案误当成既定规范。
5. 在 Network-01/02 闭环后，再进入 Directory、Gateway 和 Browser 的详细设计。

## 18. 术语表

| 术语 | 含义 |
|---|---|
| HXX Network | 开放式智能体网络与应用生态系统总项目 |
| HXX Agent Browser | 客户端应用运行与交互环境 |
| HXX Agent Gateway | Agent 应用业务服务层 |
| Network Infrastructure | 继承原 HXX Agent Network 的开放网络基础设施 |
| HXX Agent Standards | 独立开放标准体系 |
| Governance Layer | 网络治理层 |
| Core Network Layer | 核心网络层 |
| Access Network Layer | 接入网络层 |
| Core Node | 承担核心网络职责的节点 |
| Access Node | 接入网络的节点 |
| Directory | 注册、索引、发现和导航体系 |
| Gateway | 面向应用提供业务服务的网关系统 |
| Agent | 具有独立身份和服务能力的智能体 |
| Agent Instance | Agent 的具体运行实例 |
| Capability | 可被发现和调用的能力 |
| Agent Runtime | Agent 的实际执行环境 |
| Relay | 在直连不可用或不适合时提供的中继能力 |
| ASMP | HXX 已定义的 Agent 网络通信/协作协议 |

---

**文档说明：** 本文档确立 HXX Network 的总体规划和设计组织结构。后续详细设计应持续维护决策状态、版本和变更记录，并确保不破坏已经确认的 ASMP 与原 HXX Agent Network 设计成果。
