# HXX Network 工程实施方案（评审稿）

**方案版本：** v0.2  
**日期：** 2026-12-16  
**状态：** v0.2 优化评审稿；项目负责人确认后执行  
**适用仓库：** `HXXNetwork`  
**目标语言/运行时：** Go；版本以 `src/go.mod` 的 `go` 指令为准  
**依据：** `docs/cn-ZH/10-governance/`、`docs/cn-ZH/20-profiles/`、Common Wire v1.0 工程包和当前 `src/` 骨架

## 1. 目标与范围

本方案将现有架构和协议基线转成可分阶段交付的工程计划，目标是先建立可运行、可观测、可验证的单节点基础，再依协议成熟度逐步实现网络发现、身份授权、Agent 选择、Task 执行和商业能力。

实施采用**模块化单体**：首期交付一个 `hxxnode` 程序，领域模块边界与协议边界对应，但不默认拆成微服务。独立进程仅在故障隔离、伸缩、安全边界、独立运营或团队所有权确有需要时引入。

本方案覆盖仓库工程规范、Common Wire、节点进程基础、协议实现门槛、领域实现顺序、数据与安全边界、持续集成和里程碑验收。它不批准尚未确定的协议提案，也不代表所有设计基线已具有生产互操作性。

## 2. 工程原则

1. **规范先于业务代码：** 每个外部可观察行为必须追溯到已确认的决策或明确标为实现配置的约定。关键协议字段/安全语义未定时，先补设计和 conformance 向量。
2. **单一规范来源：** 协议文本、Schema、向量放在 `docs/cn-ZH/`；代码和生成文件不得形成第二份手工维护规范。
3. **领域拥有数据：** 每个模块拥有自己的状态与迁移；跨模块通过接口/消息协作，不直接读写对方存储表。
4. **默认最小暴露：** 监听地址、公开字段、密钥、Agent 私有状态和支付数据按最小权限处理。
5. **动态操作复核：** 授权、生命周期、风险、在线/容量等随时间变化的条件在关键操作时重验。
6. **副作用明确可恢复：** 重试、幂等、Outbox/Inbox、对账和未知结果语义在造成外部副作用前设计完成。
7. **可观测且不泄密：** 日志、指标和 Trace 支持排障；密钥、令牌、私有消息正文和支付敏感字段不得进入普通日志。
8. **兼容性有证据：** 每个模块明确支持的协议版本、Schema 版本、传输绑定和 conformance 等级。

## 3. 目标仓库布局

目录说明按当前仓库结构整理；实施方案正文位于 `docs2/`，为内部执行计划，不是公开协议标准。

```text
HXXNetwork/
  README.md
  docs/
    README.md
    cn-ZH/
      10-governance/
      20-profiles/
      30-engineering/
      40-background/
    en/                         # 译稿尚未补齐时仅保留入口
  docs2/
    01-original-docs/           # 唯一历史来源，不作为规范入口
    HXX_Network_Engineering_Implementation_Plan_v0.2.md
  src/
    go.mod
    cmd/hxxnode/                # 唯一首期可执行入口
    internal/app/               # Composition Root / 生命周期
    internal/platform/          # config、HTTP、存储、日志、消息适配
    internal/modules/           # identity、node、discovery、asmp、task、trading、runtime
    pkg/commonwire/v1/          # 经稳定性审查后可复用的公共 Wire API
    api/openapi/                # 仅传输绑定；不替代领域 Profile
    build/
    deploy/
```

`docs2/` 中的历史材料仅用于决策追溯。确认本方案后，可另行决定是否把本方案转入公开治理目录；本方案当前不自动成为对外标准。

## 4. 目标逻辑架构与依赖方向

```text
Transport Binding (HTTP/QUIC/Local IPC)
                |
        API / Message Adapters
                |
   Application Composition Root
      /       |       |        \
 Identity   Discovery  ASMP     Task
    |          |        |        |
  Node ---- Common Wire / Auth / Audit ---- Runtime
                |
        Persistence / Event Bus
                |
 Trading / Payment / Risk / Settlement / Dispute
```

图示表达逻辑依赖，不规定分布式部署拓扑。建议依赖规则：

- `cmd/hxxnode` 只负责进程启动、信号和构造 `internal/app`。
- `internal/app` 负责配置、依赖注入和生命周期，不承载领域规则。
- `internal/modules/<domain>` 定义领域服务、端口、状态转换和事务边界。
- `internal/platform/*` 提供数据库、HTTP、密钥存储、消息、时钟等适配器；领域层依赖接口，不依赖具体驱动。
- `pkg/commonwire/v1` 只包含跨域公共协议类型、解码和通用结构验证；身份授权、业务状态和动态规则不可塞入 Common Wire。
- 跨模块事务默认使用本地事务加 Outbox/Inbox/幂等机制；不假设全网 ACID。
- HTTP/REST 是一种候选 Transport Binding；如无现成确认决策，不把 URI、HTTP 状态码或 JSON RPC 语义写成协议标准。

## 当前执行状态

项目负责人已授权先行实施阶段 1 中不依赖 Browser 应用 Profile 的 Common Wire 基础工作。当前 M1 状态为 **In Progress**：Go envelope/语义库、本地 Schema Registry 已建立；22 条基线案例现均在共享 test-suite 中声明输入、预期结果和执行层级，Go 测试及 Python Draft 2020-12 runner 均执行该案例目录。实现额外拒绝非法 UTF-8；严格解码与 Profile-aware 解码分开；Schema 只从内嵌注册表解析。修正 SemVer prerelease 前导零和 Response 禁止 idempotency_key 的 Schema 约束，并同步 Go 嵌入副本。Common Wire 密码学提案批准、独立 JCS 跨实现校验仍未关闭；JCS 28 个共享向量已由 Node/V8 与 Python `rfc8785` 双实现交叉通过；Ed25519 RFC 向量已由 `cryptography` 与 PyNaCl/libsodium 交叉通过。当前 OpenSSL 1.1.0h 不支持 Ed25519，runner 将其标记为可选跳过项。全局消息大小上限和通用数字范围未由 Common Wire v1.0 定义，继续由传输/Profile/I-JSON 具体边界承担，不擅自添加协议级限制。Browser 的 HN-01.16-043 至 HN-01.16-074 文档补齐不阻塞本阶段。

## 5. 分阶段实施

### 阶段 0：工程与决策基线

**目标：** 将仓库打造成可安全协作、可复现构建的工程。

**工作项：**

- 固定 Go 工具链版本及依赖升级策略；核对 `go.mod` 与实际采用依赖。
- 确认许可证、贡献指南、代码所有权和安全问题披露流程。
- 建立格式化、静态分析、依赖漏洞/许可证检查、构建和制品签名策略。
- 建立 ADR 模板；对未决协议问题登记决策 ID、负责人、选项、兼容影响和决定日期。
- 清理/修正 Common Wire 工程包 README、Schema 版本和校验清单的一致性；区分规范文件、批准规则和提案/评审报告。
- 设立标准状态字段：Draft、Public Review、Published、Deprecated；工程代码只实现标记明确的规则。

**退出条件：** 新开发者可以按说明复现格式化和构建；当前阶段及其直接依赖的阻塞项有决策记录；远期事项只登记，不阻塞启动；规范包内容和 SHA256SUMS 可校验。

### 阶段 1：Common Wire v1.0 实现内核

**目标：** 为后续所有模块提供稳定消息处理基础。

**模块：** `pkg/commonwire/v1`（若公共 API 尚不稳定，先放 `internal/commonwire/v1`，稳定后再公开）。

**工作项：**

- 编码/解码 Request、Response、Event 和 Profile 扩展字段。
- 按 Draft 2020-12 本地 Schema 做结构验证；严禁验证时访问网络解析 `$ref`。
- 对时间、SemVer、URI、关键扩展、摘要字节长度、响应因果关系等执行规范要求的语义验证。
- 明确未知字段、重复键、数字精度、UTF-8、大小限制和错误映射策略；如规范没有定义，先形成兼容性决策，不自行宣称为标准规则。
- 运行已有正/负向量；逐项执行共享 `conformance/test-suite.json` 中 22 个案例；每项须包含输入、预期结果和执行层级。CW-018 声明接收端能力夹具，CW-022 声明 Protocol Profile Schema 与 payload 夹具。密码学提案向量与已批准规范测试分开。
- 提供最小 API：`Decode`、`ValidateStructure`、`ValidateSemantics`；保持运行时授权验证在业务模块。

**退出条件：** 共享 suite 的 22 个案例均可由执行入口运行并通过；Python 结构校验使用离线 Draft 2020-12；提案专属密码学向量单独报告，不计入标准符合性；JCS 双实现交叉验证已完成；域分离和 Envelope 签名提案仍须独立批准，才可成为互操作要求；失败返回可定位错误，不泄露敏感正文。

### 阶段 2：hxxnode 进程、配置和运行基础

**目标：** 形成可启动、可关闭、可观测的单节点宿主。

**工作项：**

- 将 `cmd/hxxnode` 建成只含启动/信号处理的入口；依赖组装放在 `internal/app`。
- 配置支持文件/环境变量/命令行的优先级、默认值校验和脱敏输出；秘密从环境注入或后续 Secret Store 读取，不写入仓库。
- 提供 readiness/liveness、优雅停机、结构化日志、指标和 Trace 接口；健康接口不得泄露内部敏感信息。
- 抽象存储接口；首版仅选择一种本地开发适配器，生产数据库待容量/可用性需求和迁移方案评审后决定。
- 建立应用级 Execution Context（主体、授权上下文引用、平台、Correlation/Trace、Deadline/Cancellation），由可信宿主创建。
- 定义迁移、备份、恢复、配置兼容和数据目录策略。

**退出条件：** 空节点可启动、报告健康状态、处理终止信号并关闭资源；配置错误可在启动时清楚失败；无默认公网监听和内置凭据。

### 阶段 3：Node 接入与身份/授权边界

**目标：** 为节点可信互联和后续业务提供主体身份与授权校验接口。

**先决规范工作：** Node Handshake 消息、传输安全 Profile、Node Card 签名/轮换、Membership 状态传播；Identity 凭证编码、密钥绑定、撤销可见性、恢复边界；授权失败与不可达的统一语义。算法和签名输入不得从旧样例自行猜定。

**工作项：**

- 实现 Node 配置、Node 身份加载/轮换接口、握手状态机和兼容版本协商。
- 将身份记录、凭证验证、授权判定封装为领域服务；先支持本地可信根/开发夹具，生产信任根单独管理。
- 将每个敏感操作授权检查放在执行边界，不依赖入口层单次检查。
- 记录可审计的授权决策元数据；默认不记录凭证私密声明和密钥。

**退出条件：** 合法/过期/撤销/未知签发者/时钟边界/重放等向量通过；节点无法验证或无法获得权威状态时不被错误地视为有效。

### 阶段 4：Capability、Discovery 与 ASMP 选择

**目标：** 实现 Agent/Capability 发布、查询、候选评估和选择流程，不执行任务本身。

**先决规范工作：** Capability Manifest 的版本和字段；发布权限、私有/公开索引语义；索引陈旧与权威回查；查询一致性/分页；ASMP Wire-06 Schema 和签名/Proof；Policy 冲突、授权主体、自动接受/审批状态机向量。

**工作项：**

- 先做本地 Registry 抽象与可替换索引接口；DHT/Regional/Federated 多层索引分开实施，避免首版强依赖某一分布式技术。
- Discovery 只返回有时效的候选信息，不承诺资源预留、不授予执行授权。
- 实现 ASMP PolicySnapshot、SelectionRound、CandidatePool、Entry、Assessment、Invitation/Acceptance、Approval、Decision 的独立服务和状态转移。
- 在权威协调域实现 Invitation-Acceptance 唯一性、冻结池和 Decision Finalize 幂等/原子语义。
- Finalize 前运行时重验策略、授权、资格、审批、动态风险及可用性。

**退出条件：** 同一 Agent/Pool 唯一约束、并发 Acceptance、重复 Finalize、候选池冻结、审批 Digest 改变和运行时撤权等并发/异常向量通过。选择结果只输出 handoff，不创建 Task Assignment 或交易。

### 阶段 5：Task、Runtime 与 Communication

**目标：** 将已选 Agent 纳入可跟踪执行，可靠传递指令、状态和产物。

**先决规范工作：** Task Assignment 与 Execution Lease 的关系；Lease/Fencing Token API 和过期边界；Task/Execution/Result 状态权威；动态 DAG 冲突策略；Artifact 传输/保留；Communication 目的地令牌、端到端密码套件、密钥轮换、离线邮箱配额/保留、多实例投递/回执和消息大小限制。

**工作项：**

- Task/Task Group、Coordinator、Delegation、Execution、Result、Artifact、Budget 分别建模，不能合并成单一状态机。
- 首版执行器支持受控的本地/开发 Provider，Provider Host Contract 通过接口隔离；不执行任意远程代码。
- 提供事件 Outbox、幂等消费者、取消/超时与恢复策略。
- Communication 分层：寻址、加密信封、传输、离线存储、投递回执分别实现；无正式密码 Profile 前只允许开发环境适配器，不宣称兼容。
- Runtime 只实现已确认的 Runtime Core、Application/Module/Provider 和端边云决策范围；未确认的 Capability Engine、Task Runtime、Resource Manager、Runtime Security 先建立 ADR 与接口草案。

**退出条件：** 状态事件可恢复、重复/乱序消息不会重复执行副作用；取消与超时的最终状态明确；产物权限和生命周期可审计；执行权和参与接受凭证严格分开。

### 阶段 6：Trading、Payment、Risk、Settlement、Dispute

**目标：** 在金额守恒、账务边界和 Provider 未知结果已规格化后引入商业副作用。

**先决规范工作：** Ledger 科目和双重记账规则；货币精度/舍入/FX；资金所有权与监管边界；支付状态权威与 webhook 签名/重放；Exposure reservation 并发不变量；Settlement 金额守恒、最终性和差异调整；Dispute 冻结/退款义务；每个外部动作的幂等键和查询收敛方案。

**工作项：**

- 先实现纯计算与不可变账务事件，再接支付 Provider Sandbox，最后才考虑真实 Provider。
- 分开 Trade Agreement、Payment Attempt、Ledger Posting、Settlement Obligation、Settlement Execution、Reconciliation、Dispute、Refund 对象。
- 所有入账采用借贷平衡不变量；金额用整数最小货币单位或明确十进制规则，禁止浮点数表示资金。
- 风险预留和额度检查在权威账本域原子化；外部执行未知结果时转入查询/对账流程，不盲目重复发起。
- Provider Adapter 与业务交易状态分离；webhook 验签、事件去重、延迟/乱序处理独立实现。

**退出条件：** 账务借贷平衡、部分支付/结算金额守恒、重复 Webhook/请求、超时未知、回调乱序、退款上限和并发额度测试通过；审计记录可重建状态。

### 阶段 7：联邦部署与生产加固

**目标：** 从单节点实现升级到多节点互操作和生产运维。

范围按真实需求评估：多节点复制一致性、Federated Index、DHT、Relay/NAT、密钥托管/硬件模块、灾备、容量测试、升级兼容、滚动发布、SLO、告警、SBOM、镜像签名、漏洞响应和跨实现互操作测试。

**退出条件：** 明确部署威胁模型和信任根；灾备/恢复演练通过；多实现对同一发布 Profile 的一致性套件通过；运维手册和兼容支持窗口确定。

## 6. 推荐 Go 目录与模块接口

```text
src/
  go.mod
  cmd/hxxnode/main.go
  internal/app/{app,providers,shutdown}.go
  internal/platform/{config,logging,metrics,storage,messaging,httpserver}/
  internal/modules/
    commonwire/                # 若需要内部实现细节
    identity/{service,ports,model}/
    node/{service,ports,model}/
    discovery/{service,ports,model}/
    asmp/{service,ports,model}/
    task/{service,ports,model}/
    trading/{service,ports,model}/
    runtime/{service,ports,model}/
  pkg/commonwire/v1/            # 稳定后公开的 DTO / Codec API
  api/openapi/                  # 对应明确采用的 HTTP Binding
  migrations/                   # 版本化数据库迁移（选定 DB 后）
```

各模块优先定义如下接口类别，不预设具体数据库：

- `Service`：用例入口；
- `Repository`：本模块持久化；
- `Authorizer` / `IdentityResolver`：访问控制端口；
- `Clock` / `IDGenerator`：可测试的时间与标识生成；
- `Publisher` / `Inbox`：可靠事件交换；
- `Transport` / `Provider`：外部适配边界。

避免一开始堆叠通用 Repository 框架、Service Locator、泛化事件总线或过度抽象。接口由实际用例和测试需求驱动。

## 7. 数据、安全与可靠性基线

### 7.1 数据分类

- **公开目录数据：** 仅发布授权披露的 Agent/Capability/Node 信息。
- **业务私有数据：** Task 输入输出、Agent 私有状态、用户身份材料；按租户/主体授权隔离。
- **安全秘密：** 私钥、访问令牌、Provider Secret；不得进 Git、普通日志或未加密备份。
- **财务审计数据：** 不可静默覆盖，使用追加事件/冲正方式修正；按所在法域设定留存。

### 7.2 通用威胁控制

认证与授权分离；输入按 Schema 和业务规则校验；限制消息大小、频率、并发和资源消耗；密码算法由批准 Profile 决定；日志脱敏；敏感操作审计；默认安全监听；依赖定期更新与漏洞处置；备份加密且验证恢复。

### 7.3 一致性和容错

不承诺全局事务。对关键唯一性明确权威节点和线性化点；跨节点使用版本/Hash、幂等键、Outbox/Inbox、重试上限、DLQ/人工核查和对账。临时不可达与永久拒绝分开表示。

## 8. 工程质量与交付门槛

每个阶段新增实现应满足：

- 单元测试覆盖领域状态转换、金额/授权边界和错误路径；
- conformance 向量覆盖规范规定的正反例；安全敏感逻辑增加模糊测试/属性测试；
- `gofmt`、`go vet`、静态检查和依赖审查通过；
- 错误码稳定且不包含秘密；日志包含关联 ID，不包含不必要载荷；
- 公共 API/Schema 变更附兼容性说明和迁移方案；
- 构建产物可复现或至少记录 Go 版本、模块版本和 SBOM；
- 发布说明明确支持的 Profile 版本和尚未实现的能力。

自动化流水线建议顺序：格式/静态检查 → 单元测试 → Schema/向量 conformance → 构建 → 依赖/安全扫描 → SBOM/制品归档。主分支保护与签名要求由仓库托管平台配置。

## 9. 里程碑与交付顺序

| 里程碑 | 对应阶段 | 可评审交付 | 能力边界 |
|---|---:|---|---|
| M0 工程准备 | 0 | 决策登记、仓库约定、Common Wire 发布包校准 | 无业务功能 |
| M1 Wire SDK | 1 | Go Common Wire 包、向量运行器、离线 Schema Registry | 只做消息公共层 |
| M2 单节点宿主 | 2 | `hxxnode` 可启动、配置/健康/日志/优雅关闭 | 无网络业务互操作 |
| M3 安全节点 | 3 | Node/Identity/Auth 最小可互操作闭环 | 仅支持明确发布的 Security Profile |
| M4 发现与选择 | 4 | 本地 Capability Registry + ASMP Round 闭环 | 不执行 Task |
| M5 Task 执行 | 5 | 开发 Provider、Task 状态、结果/产物交付 | 不宣称生产通信加密，除非 Profile 发布 |
| M6 商业闭环 | 6 | Sandbox 交易、账本、结算、争议与对账 | 未过账务/法域评审不接真实资金 |
| M7 联邦生产 | 7 | 多节点互操作、灾备、生产安全与运维 | 依需求和部署评审分批 |

每个里程碑须产生：代码、架构/协议决策记录、测试/验证报告、运行/迁移说明、已知限制和下一阶段入口。

## 10. 需项目负责人确认的决策

请确认本方案整体及以下首期默认方向。确认后先启动 M0；M1、M2 分别在其第 12.3 节阻塞决策关闭后进入：

1. **首期目标：** 默认交付单一 Go `hxxnode` 可执行程序，采用模块化单体。
2. **首期传输：** 仅做本地/开发适配与健康探针；正式节点传输需等 Node/Communication Binding 确认。
3. **持久化：** 先定义接口，M2 选择一种开发存储；生产 DB 在容量/恢复需求明确后决定。
4. **Common Wire：** v1.0 作为首个实现目标，但加密提案与测试夹具不自动提升为规范规则。
5. **实现顺序：** 先 Common Wire + 节点宿主，再身份/授权与 Discovery/ASMP；Task 后续，真实资金流程最后。
6. **发布策略：** 代码/协议按模块发布；Public Review Draft 仅用于评审/实验，正式兼容声明只引用 Published 版本。

若某项需要不同选择，可在此文档直接批注或回复决策编号与修改方向。负责人确认后，将文档状态更新为 Approved Implementation Plan，M0 作为首个执行清单；M1/M2 不因整体方案确认而自动解除各自阻塞项。

## 11. 风险与控制

| 风险 | 影响 | 控制措施 |
|---|---|---|
| 把设计基线当成完整协议实现 | 不同实现行为不兼容，后续破坏性返工 | 先补规范、Schema、错误/重试规则和向量；标注实验接口 |
| 未批准密码学提案进入生产 | 签名/Hash 输入不兼容或不安全 | 提案单独批准，独立实现交叉验证，密钥生命周期评审 |
| 首期领域过多 | 核心链路未成，代码耦合与维护成本上升 | 以 M1/M2 建立基础，后续按里程碑进入 |
| 跨模块共享存储 | 权限绕过、迁移困难、模块不能独立演进 | 领域拥有数据，跨域通过服务 API/事件 |
| 外部支付超时后盲目重试 | 重复扣款/退款 | Provider 查询收敛、幂等键、对账和人工核查 |
| 分布式一致性假设过强 | 全网不可用或数据冲突 | 关键不变量局部线性化，其余最终收敛 |
| 过早拆微服务 | 运维负担超过业务收益 | 模块化单体起步，按运行证据拆分 |

## 12. 决策登记与阶段阻塞规则

### 12.1 决策条目字段

每项未决决策以独立 ADR/协议决策记录管理，至少包含：ID、标题、类型（工程/协议/安全/商业）、状态、决策负责人、需要结论的阶段、备选项、推荐项、兼容/迁移影响、验证方法、决定日期和关联文件。协议决策另需记录是否影响线格式、状态机、授权、隐私或资金副作用。

### 12.2 阶段阻塞规则

- 只阻塞当前里程碑及其直接依赖阶段的未决项；远期问题登记后继续推进前序独立工作。
- 若缺少决策会导致外部可观察的消息、状态、安全、授权或资金语义多种解释，相关互操作实现不得进入下一阶段。
- 工程内部实现选择可先采用可替换适配器，但必须标为实现细节，不能对外宣称为 HXX 规范要求。
- 每个里程碑评审明确列出已关闭、仍开放但不阻塞、阻塞下一阶段的决策。

### 12.3 首期阻塞决策

M1 启动前需关闭：Common Wire v1.0 的唯一规范正文和 Schema 对应关系；22 个目录案例的执行层定义；Go 公共包 API 是否先置于 `internal`；批准规则与提案测试的隔离方式。

M2 启动前需关闭：本地控制/健康接口是否启用 HTTP、默认监听与认证边界；配置来源优先级；开发存储适配器和数据目录/重置策略；健康、优雅停机的量化验收阈值。

M3 启动前需关闭：Node Transport/Security Profile、身份凭证编码与验证、撤销语义和密钥轮换规则。

后续阶段的阻塞项由 12.2 规则在阶段评审前关闭，不要求 M0 一次解决全网全部设计问题。

## 13. 量化验收模板

各里程碑开始时写出可复现的命令、输入、预期输出和阈值；不得只用“功能正常”作验收。首期建议基线：

| 项目 | 验收标准 |
|---|---|
| 格式/静态检查 | `gofmt -l` 无输出；`go vet ./...` 通过；选定静态分析工具及版本记录在 CI |
| 自动测试 | 对应阶段所有单元/集成/conformance 用例通过，失败不能用跳过代替 |
| 离线 Schema | 所有 `$ref` 本地解析；禁网验证运行通过 |
| 节点启动/关闭 | 配置合法时启动成功；非法配置返回非零并指出字段；SIGINT/SIGTERM 后在约定宽限时间内释放资源 |
| 默认暴露面 | 默认仅绑定回环地址；公网监听须显式配置并要求认证/TLS 方案通过安全评审 |
| 敏感数据 | 自动化日志检查和人工用例确认无私钥、Token、支付凭据、完整私有消息正文 |
| 账务不变量 | 每笔 Posting 借贷平衡；部分金额守恒；重复/乱序外部通知不产生重复过账 |
| 恢复能力 | 对持久化阶段进行备份恢复演练，数据校验结果与事件/账本重建结果一致 |
| 发布追溯 | 制品包含 Git commit、Go 版本、依赖锁定信息、SBOM、支持的 Profile 版本和限制 |

具体时限（如停机宽限、恢复时间、容量和延迟）在对应阶段由目标部署规模确定并登记，不预设无依据的全局 SLA。

## 14. 软件供应链和公开发布门槛

阶段 0 的交付需包括：仓库许可证、贡献流程、维护者/代码所有权、漏洞披露联系人或流程、Go 版本固定方式、依赖更新策略、许可证审查、SBOM 格式、构建信息注入方式和发布制品校验/签名方案。CI 至少运行格式化、`go vet`、测试、Schema/conformance、构建和依赖安全扫描。密钥和生产凭据不得出现在仓库历史；本地开发配置仅提交无秘密样例。

依赖升级需记录安全修复、API/许可证变化和兼容影响。发布包固定源码提交、工具链版本和测试报告；正式对外发布是否签名及信任根需在仓库治理设置中落实。

## 15. 标准成熟度与代码兼容声明

- **Published Profile：** 可进入互操作实现；代码必须通过该版本规定的 conformance 套件后才能声明符合。
- **Public Review / Design Baseline：** 可做实验实现，必须通过实验配置/功能开关隔离；不得把私有约定描述为跨实现标准，也不得对外声称符合该 Profile。
- 进入互操作阶段前，Profile 至少需冻结消息/对象 Schema、状态转换、错误、授权、安全、超时/重试/幂等/并发语义及可执行正反向量。
- 代码支持多个版本时，按 Profile 版本显式路由和验证；禁止静默降级或将新旧对象混用。

## 16. Runtime 职责边界

Runtime 是执行宿主和 Provider/Application 生命周期管理能力。Task 模块拥有 Task、Assignment、Execution、Result 的业务状态及协调规则；Runtime 接受受授权的执行请求并报告执行结果，不独立创建业务 Task，不替代 Task Protocol 的状态权威。Capability/Provider 执行、资源计量和安全能力中未确认的部分，在其决策完成前只定义窄接口，不实现猜测的策略。

## 17. 传输、存储和模块拆分约定

- **M2 本地接口：** 默认只监听回环地址，提供启动所需的最小本地管理/健康接口；不开放节点互联、不声称实现 Node/Communication Profile。启用 HTTP、端口、认证和 TLS 细节在 M2 阻塞决策中明确。
- **M2 开发存储：** 选择一个易于本地启动、可备份和可替换的适配器；确定数据目录、Schema Migration、重置命令和测试隔离。生产数据库选择由负载、HA、备份恢复和运维能力评审决定。
- **Go module：** 首期保持 `src/go.mod` 单 module；不同逻辑域通过 `internal/modules` 隔离。仅在独立发布/版本、部署权限或复用要求成立且依赖图稳定时拆 Go module；独立进程通过 `cmd/<name>` 增加入口。
- **平台适配：** 持久化、时钟、ID、密钥、消息投递通过窄接口注入。不要在尚无第二实现或测试价值时预先建通用抽象框架。

## 18. 真实资金接入额外门槛

连接真实支付 Provider 或产生真实资金移动前，必须另行通过：账务科目和过账规则评审；金额、精度、汇率、退款/冲正和部分结算不变量评审；外部状态权威、超时未知和对账收敛演练；Provider Sandbox 全流程验证；密钥保管和操作权限评审；按目标市场完成法务/合规适用性确认；限额、熔断、人工处置与事故回滚流程演练。未完成前只允许纯计算或 Sandbox，不允许真实资金凭据进入配置。

## 19. 方案变更记录

| 版本 | 日期 | 状态 | 说明 |
|---|---|---|---|
| v0.1 | 2026-12-16 | 已归档 | 首版实施计划 |
| v0.2 | 2026-12-16 | 已确认执行方向 | 补充阶段阻塞规则、Common Wire 基线、量化验收、供应链和安全/资金门槛 |
| v0.2-E1 | 2026-12-16 | M1 进行中 | 开始 Common Wire Go 基础实现；与待补 Browser Profile 无依赖 |
| v0.2-E2 | 2026-12-18 | M1 进行中 | 22 条共享 Conformance 案例补齐可执行输入、预期和层级；Go/Python runner 接入；Node/V8 与 Python `rfc8785` 的 JCS 双实现验证通过；Ed25519 RFC 向量由 `cryptography` 与 PyNaCl/libsodium 交叉通过；OpenSSL 1.1.0h 不支持 Ed25519，已设为可选跳过 |
