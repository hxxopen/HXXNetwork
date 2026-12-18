# HXX Network 统一设计总纲

**整理版本：** 1.0  
**整理日期：** 2026-12-15  
**覆盖来源：** 项目 `docs/`、`docs2/` 内的设计文档、Common Wire v1.0 工程包与评审包  
**用途：** 作为跨文档导航与架构综合摘要；各协议的规范细节仍以对应源文档为准。

## 1. 执行摘要

HXX Network 的目标是构建开放、可互操作的 Agent 网络与应用生态。总体系统由客户端 HXX Agent Browser、业务服务层 HXX Agent Gateway、开放网络基础设施和独立标准体系组成。设计强调多方自治、明确的权力与责任边界、可验证的身份与授权、分层验证、对象版本不可变以及对动态状态的运行时复核。

架构可归纳为四个相互衔接的平面：

1. **网络与治理平面：** Governance、Core、Access 节点，负责网络治理、成员关系、寻址、互联和目录联邦。
2. **身份与信任平面：** Owner、Organization、Node、Agent、Instance 等全球身份，配合密钥、委托授权、验证、信任和信誉。
3. **协作与执行平面：** Capability/Discovery、ASMP 选择、Task 协作、Runtime 执行与通信。
4. **商业与结算平面：** Trading、支付路由、风险敞口、Settlement、Dispute/Refund 和审计。

**Common Wire v1.0** 为上述协议提供通用信封、引用、错误、关联、扩展、版本、完整性和一致性基础。它不是业务协议，不替代各领域的授权、状态机或运行时策略。

## 2. 总体系统边界

| 系统/标准 | 定位 | 核心职责 | 不应承担的职责 |
|---|---|---|---|
| HXX Agent Browser | 客户端应用入口 | 应用加载、渲染、会话、权限交互、Runtime 客户端、产物呈现 | 不要求所有执行都在本地，也不要求所有请求走官方 Gateway |
| HXX Agent Gateway | 业务服务层 | 面向应用/Agent 的 API、Task 服务、路由编排、数据与结果交付、可选商业服务 | 不作为全球治理、信任根或唯一执行者 |
| HXX Network Infrastructure | 开放网络基础设施 | 节点互联、治理、注册、Directory、发现、通信、跨域路由、审计基础能力 | 不作为所有业务流量的强制中心代理 |
| HXX Agent Standards | 独立标准体系 | 定义对象、接口、行为、安全、兼容性和一致性要求 | 不绑定单一实现或部署方式 |

总体基础设施采用三层网络：L1 Governance Layer 维护治理规则与协议秩序；L2 Core Network Layer 提供核心互联和网络级服务；L3 Access Network Layer 服务区域、私有或边缘接入。具体节点职责与权力边界以 Node Protocol 为准。

## 3. 核心领域模型与端到端流程

### 3.1 身份、信任与节点

身份层次包括 Owner、Organization、Node、Agent 和 Agent Instance。身份标识、所有权、托管关系、组织管理权和运行实例必须区分。密钥用于身份认证和签名；身份真实性不自动等于可信度或业务授权。Organization 代为管理 Agent、节点或策略时，必须依据明确且有效的 DelegationGrant。第三方 Node 托管不转移 Owner 控制权。

Node Protocol 描述节点类型、角色、能力、Node Card、注册/Membership、认证握手、发现、DHT、Relay/NAT 穿透和 Core/Access 连接策略。网络发现与 Agent 发现分离；DHT 只承载适合网络传播的记录，敏感 Agent 信息须遵守可见性和隐私策略。

Trust & Reputation 分工明确：Trust 处理主体是否满足某项信任/安全要求，Reputation 汇总历史行为评价；二者不能相互替代，也不能从身份认证直接推出可靠性。评价须有来源、证据、时间影响、可见性及抗操纵规则。

### 3.2 Capability 发现到任务执行

Capability 是 Agent 可提供能力的独立、版本化声明，包含接口、输入输出 Schema、约束与执行要求；Agent 可有多个 Capability。Discovery 负责索引与查询，Availability 表示时点可用性，Verification 表示声明验证状态。默认可见性为 Owner 私有，发布、查询和返回字段须受授权与隐私边界控制。

发现采用 DHT + Regional Index + Federated Index 的混合索引，匹配采用结构化过滤 + 语义匹配。Discovery 不预留资源、不承诺持续在线、不授予执行权限；结果需由权威来源核验，过期索引只能作为提示。

ASMP 将候选发现/准入、评估、邀请、参与接受、选择、审批组织为 Selection Round。策略由治理约束、风险约束、请求方选择和候选参与四个域组合；硬约束取交集，排除集合并集，审批要求累加，冲突默认拒绝。PolicySnapshot 固定本轮策略与授权证据，但不冻结在线状态、动态风险或资源容量。

SelectionDecision 只确认选择结果，不创建 Task Assignment、Execution Lease、Fencing Token 或交易。有效 Acceptance 表示候选对特定邀请的参与同意，不代表执行/商业授权。Finalize 前必须重新检查授权、策略、候选资格、审批、风险和可用性。Round/Pool、Acceptance 唯一性、Decision Finalize 等关键不变量须在权威协调域内原子保证。

Task Protocol 负责 Task/Task Group、多 Agent 协作、Coordinator、嵌套任务、委托与接受权、执行与结果分离、状态同步、产物、资源预算及交易集成。Task、Execution、Result 是不同概念；长时任务需有权威状态与事件同步机制。ASMP 的选择结果通过明确交接进入 Task/Execution 生命周期。

### 3.3 通信与消息

Agent Communication Protocol 定义寻址/Home Node、Instance Key Manifest、传输通道、消息层、命名空间/大小、端到端加密与密钥隔离、隐私、离线邮箱、多实例投递、回执与交付保证、Conversation/Session 及运行控制。通信标准负责传递与交付语义，不取代业务协议的授权与状态判断。Runtime Messaging Adapter 应复用统一通信标准。

### 3.4 交易、支付、风险和争议

Trading Protocol 定义 HXP 报价单位、Commercial Account 所有权、账户/币种、Trade Agreement、支付/结算边界、Ledger 和双重记账。支付 Provider Adapter 通过标准化接口封装不同服务商，由 Routing Policy 决定路由；Webhook 应经过验证、幂等处理与状态归并。敏感支付数据应控制存储和流转。

Risk Control 管理风险级别、策略判定、限额、Exposure、部分支付/结算、币种估值、并发预留、释放与对账。限额预留与余额/敞口更新需要并发安全。Settlement 将 **Settlement Obligation（应履义务）**、**Settlement Execution（执行尝试/结果）**、**Settlement Reconciliation（核对）** 分开建模；部分执行须保持金额守恒，失败、超时、重试和费用/汇差需可追溯。

Dispute & Refund 以协商优先、经授权仲裁、独立退款生命周期、审批、证据管理和防重复退款为原则。资金冻结、退款和原交易义务边界必须明确；外部结果未知时不能盲目重复产生资金副作用，应通过查询、幂等和对账收敛。

## 4. Common Wire v1.0：跨协议基础

Common Wire 定义 Request、Response、Event 信封，以及版本、标识、主体和对象引用、时间戳、关联、错误、分页、幂等、扩展、完整性和验证要求。V1 规则包括 UTF-8 JSON、Draft 2020-12 Schema、SemVer、UTC RFC3339、RFC 8785 JCS、SHA-256 Base64URL 无填充摘要，以及分开的 Wire/Protocol/Schema/Object/Integrity/Extension 版本。

跨对象引用应固定对象 ID、版本和 Hash；结构验证、语义验证、运行时验证分层。签名/Hash 证明完整性或来源，不替代授权。离线 Schema 解析、未知字段封闭策略、关键扩展检查、响应因果关联、幂等作用域和配置 Profile 都由规范定义。具体协议仍需提供自己的 Payload Schema 与运行时约束。

### 4.1 工程包与加密提案状态

`docs2/common-wire/v1.0/` 是 Rev3 Common Wire v1.0 规范、Schema、conformance、工具、测试向量和报告的主要展开包。Rev3 报告记录结构/语义检查 **25/25**、密码学检查 **33/33** 通过；报告同时明确：测试仅覆盖一个 JCS 实现，独立 JCS 跨实现检查仍未完成。

SHA-256 域分离输入框架和 Envelope 签名输入格式在提案及 Rev3 向量中出现，但提案文件明确标记为“需明确批准，非已确认基线”。测试通过证明向量/实现符合提案，不等于设计已获批准或成为规范强制项。不能把 Ed25519 测试向量解释为 Common Wire 唯一算法；算法策略留给 Security Profile。

`HXX_Common_Wire_v1.0_Schema_Draft.zip` 和 `docs2/hxx-common-wire-v1.0/` 是较早 Schema Draft；Engineering Package / Review Rev2 是中间包；Crypto Review Rev3 是当前材料中内容最完整的评审包。归档时保留原包即可，不应将多个包视为并行规范版本。

## 5. Runtime 架构

Runtime Decision Baseline v1.0 只冻结明确确认的部分：Runtime Core 模块架构、Application Runtime、Module Loader、Provider Runtime，以及 Device/Edge/Cloud Runtime Coordination。核心方向是逻辑模块边界清晰、V1 优先进程内模块化、统一 Execution Context、多应用逻辑隔离、按风险提供物理隔离、模块加载可回滚、依赖锁定、内容寻址缓存、Provider 分级执行环境，以及端/边/云任务协同。

尚未纳入确认基线的部分包括 Runtime 总体架构章节、Capability Execution Engine、Task Runtime、Resource Manager、Runtime Security。它们与已确认模块有关联，后续定案需补充契约，但当前不得作为冻结决策引用。Provider 执行可为 In-Process、Isolated Process 或 Remote，并须结合 Trusted/Verified/Untrusted 分级处理。

## 6. 横切设计原则

1. **明确权威和边界：** Directory 是索引，不是业务对象唯一权威；Gateway 是业务协调者，不是网络治理者；选择、执行、交易分别归属不同协议。
2. **对象可追溯、历史不可静默改写：** 已发布对象和 Schema 采用新版本演进；跨对象引用固定版本与摘要；决定、审批、评估等变更通过新对象/失效关系表达。
3. **授权显式、最小权限：** 业务操作权限与授权签发权限分开；委托有范围和有效期；自动选择/自动接受使用独立权限；签名有效不等同有权操作。
4. **三层验证：** 结构、语义、运行时分别检查。动态风险、在线、容量、授权在关键操作前重验；不可达与拒绝、未知与不存在需区分。
5. **隐私与可见性默认收敛：** 默认私有、按需披露，索引只保存必要数据；通信加密与业务授权分别处理。
6. **分布式一致性有边界：** 不追求全网 ACID；关键唯一性和原子转移在各自权威协调域中保证，其余通过幂等、Outbox/Inbox、版本和对账实现收敛。
7. **失败可恢复、资金副作用可核对：** 交付、加载、支付、结算、退款均需区分尝试和权威结果，避免未知结果导致重复副作用。
8. **兼容性与一致性可验证：** 版本独立管理，Schema 离线可用；通过结构/语义/运行时 conformance 明确实现支持范围。

## 7. 设计成熟度与未决事项

### 已有明确基线/较成熟材料

- 总体规划 v0.1 提供 Browser/Gateway/Infrastructure/Standards 的系统总图和分阶段方向。
- 多份 Agent Network 协议文档给出身份、Node、通信、Task、Trading、风险、结算、支付、争议与信任领域设计基线。
- Discovery & Capability 架构决策及 ASMP Wire-01 至 Wire-05 设计决策已有确认；ASMP Wire-06 只部分确认。
- Runtime Architecture Decision Baseline v1.0 明确限定了已确认决策编号及未纳入章节。
- Common Wire v1.0 提供实现导向规范、Schema、测试工具与评审报告；提案项仍需单独处理。

### 应保留为待确认/工程化工作

- ASMP Wire-06.4.3 及公共 Schema 完整实现、八类对象 Schema、根 Schema、语义验证规则、状态矩阵和更完整的 conformance vectors。
- Common Wire 加密提案的正式决策、第二种独立 JCS 实现交叉验证及后续发布管理。
- 各协议工程 API、Wire Format、具体错误码/超时/重试和一致性边界的细化，按各原文 Deferred Decisions 为准。
- Trust/Reputation 权重与时间衰减等参数、Discovery 的具体索引/隐私策略、支付/结算 Provider 的生产级运营流程，仍需按各文件未决章节逐项决策。
- 总体规划中的分阶段系统拆分需要与协议和 Runtime 决策建立可追溯映射；本总结本身不代表实现排期或冻结所有建议。

## 8. 推荐的阅读与落地顺序

1. 先读本文第 2 节建立系统边界，再读 `HXX_Network_Overall_Planning_Design_v0.1.md`。
2. 网络基础依次看 Global Identity、Node、Communication、Discovery & Capability、Trust & Reputation。
3. 业务协作看 ASMP 确认基线、Task Protocol，再核对 Task 与执行的授权交接。
4. 跨协议消息以 Common Wire v1.0 规范和 Rev3 包为基础，提案项单列决策。
5. 商业流程按 Trading → Payment Adapter → Risk/Exposure → Settlement → Dispute/Refund 阅读，逐项核对资金义务和对账边界。
6. 实现运行时阅读 Runtime Architecture Decision Baseline，并将未确认章节作为决策输入，不直接当成要求。

## 9. 源材料索引

### docs/

- `HXX-Agent-Network-Overall-Architecture-v0.1.md`：三层网络、治理/核心/接入职责。
- `HXX-Agent-Network-Global-Identity-Specification-v0.1.md`：全球身份、密钥、Owner/Organization、委托和托管。
- `HXX-Agent-Network-Node-Protocol-Specification-v0.1.md`：节点角色、注册、握手、DHT、Relay。
- `HXX-Agent-Communication-Protocol-v0.1.md`：寻址、传输、加密、离线投递和会话。
- `Discovery_and_Capability_Protocol_v0.1.md`：能力声明、目录、匹配、可用性与验证。
- `ASMP_Wire_Specification_v0.1_confirmed_baseline.md`：较早 ASMP 基线；存在 12 月 3 日后的更新版本。
- `HXX-Agent-Network-ASMP-Wire-Specification-v0.1_confirmed_2026-12-03.md`：ASMP 确认基线最新文件；其中第 11 节为较新 Wire-06 决策依据。
- `HXX_Agent_Network_ASMP_v0.1.md`：ASMP 早期设计总述，供背景参考。
- `HXX-Agent-Task-Protocol-v0.1.md`：Task、协作、执行、结果、产物与交易接口。
- `Trust_and_Reputation_Protocol_v0.1.md`：信任、声誉、多维评价与防操纵。
- `HXX-Trading-Protocol-v0.1.md`：账户、交易约定与账本。
- `HXX-Payment-Provider-Adapter-and-Routing-v0.1.md`：支付适配与路由。
- `HXX-Risk-Control-and-Exposure-Management-v0.1.md`：风险决策、限额与敞口。
- `HXX-Settlement-Management-Protocol-v0.1.md`：结算义务、执行和对账。
- `Dispute_and_Refund_Protocol_v0.1.md`：争议、仲裁、退款与证据。

### docs2/

- `HXX_Network_Overall_Planning_Design_v0.1.md`：整合后的总体规划基线。
- `HXX_Network_Runtime_Architecture_Decision_Baseline_v1.0.md`：Runtime 已确认范围及未确认章节。
- `HXX_Network_Common_Wire_v1.0_Specification.md`：Common Wire 主规范副本；与工程包规范应做版本一致性核对。
- `common-wire/v1.0/`：Rev3 解包版规范、Schema、测试向量、工具、报告与加密提案。
- `hxx-common-wire-v1.0/`：较早 Schema Draft；不视为 Rev3 的权威替代。
- `*.zip`：各阶段工程/评审归档包。Rev3 为最新评审包，其余是较早快照；压缩包保留作为来源记录。
- 两份 `Crypto_Design_Proposal` 文件内容重复，均是未批准提案。

## 10. 维护约定

本总纲用于理解全局关系，不覆盖各领域规范细节。若源文件之间存在版本差异，按同一协议内明确标注的日期、决策状态、基线声明及更完整的发布包判定，并在后续决策中登记差异。更新时应保留已确认/提案/待确认的状态标签，不静默提升成熟度。
