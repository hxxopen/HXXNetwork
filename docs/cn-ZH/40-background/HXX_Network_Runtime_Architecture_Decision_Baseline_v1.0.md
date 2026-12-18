# HXX Network — Runtime Architecture Decision Baseline

**文档版本：** v1.0  
**设计范围：** HN-01.16.10 已确认的 Runtime Architecture 决策  
**状态：** 已确认内容基线  
**整理日期：** 2026-12-14

---

## 1. 文档目的与范围

本文档汇总 HXX Network「01.16.10 Application Platform & Cross-Platform Runtime Architecture」中截至本次整理已经由用户明确确认的设计决策，作为后续标准、SDK、Runtime 实现和工程拆分的依据。

本文档只将明确确认的决策写入“基线”章节。尚未确认的设计建议不视为正式决策，也不纳入冻结范围。

### 1.1 本文档覆盖范围

| 子章节 | 决策编号 | 状态 |
|---|---:|---|
| 01.16.10.2 Runtime Core 内部架构 | HN-406–421 | 已确认 |
| 01.16.10.3 Application Runtime | HN-422–438 | 已确认 |
| 01.16.10.4 Module Loader | HN-439–456 | 已确认 |
| 01.16.10.6 Provider Runtime | HN-477–496 | 已确认 |
| 01.16.10.10 Device / Edge / Cloud Runtime Coordination | HN-557–576 | 已确认 |

### 1.2 尚未纳入本次确认基线的章节

以下章节虽已形成设计建议，但截至本文档整理时尚未明确确认，因此不作为本文件中的正式架构决策：

- 01.16.10.1 Runtime 总体架构（HN-390–405）
- 01.16.10.5 Capability Execution Engine（HN-457–476）
- 01.16.10.7 Task Runtime（HN-497–516）
- 01.16.10.8 Resource Manager（HN-517–536）
- 01.16.10.9 Runtime Security（HN-537–556）

这些章节与已确认部分存在接口和职责关联。后续确认时，应检查并更新相关接口契约，但不得将尚未确认的建议追溯表述为已冻结决策。

---

## 2. Runtime Core 内部架构

**决策编号：HN-01.16-406 至 HN-01.16-421**  
**状态：已确认**

### 2.1 总体原则

1. Runtime Core 采用统一的逻辑模块架构。
2. 逻辑模块不强制对应独立进程、独立部署单元或微服务。
3. V1 优先采用进程内模块化实现，在保持清晰模块边界的同时控制实现复杂度。
4. 模块之间通过明确接口协作，禁止循环依赖和跨模块直接访问内部状态。
5. Runtime 的身份、授权、平台、执行和调用关联信息通过统一 Execution Context 显式传递。

### 2.2 Runtime Core 逻辑模块

Runtime Core 包含以下逻辑模块：

| 模块 | 主要职责 |
|---|---|
| Application Manager | 管理 Application 的注册、装载和生命周期 |
| Manifest Resolver | 解析 Manifest，处理声明、依赖和兼容性信息 |
| Module Loader | 管理模块依赖解析、加载、卸载及加载失败清理 |
| Lifecycle Manager | 管理 Runtime、Application 及相关对象的生命周期协调 |
| API Dispatcher | 接收并分发 SDK/API 请求，作为 SDK 进入 Runtime Core 的统一入口 |
| Capability Engine | 负责 Capability 调用编排，不直接实现具体业务能力 |
| Provider Manager | 负责 Provider 的发现、匹配和选择 |
| Task Engine | 管理可持续跟踪的长时间运行任务 |
| Security Manager | 执行身份、授权和安全策略相关检查 |
| Resource Manager | 管理资源计量、配额、限制和释放 |
| Event Manager | 统一管理事件分发及应用级事件隔离 |
| Messaging Adapter | 对接 HXX Network 通信标准 |
| Storage Adapter | 抽象存储访问，不强制统一底层数据库 |
| Runtime Diagnostics | 提供日志、指标、Trace 和错误诊断能力 |

### 2.3 调用与职责边界

- SDK API 请求通过 API Dispatcher 进入 Runtime Core。
- Capability Engine 负责调用流程编排，不承担具体 Capability 的业务实现。
- Provider Manager 负责 Provider 发现、匹配和选择；Provider 的实际运行由 Provider Runtime 管理。
- Task Engine 管理长时间运行任务。普通 Promise 或一次性 Operation 不应无条件提升为持久化 Task。
- Security Manager 负责安全策略和授权检查；敏感能力仍须在实际执行边界再次验证。
- Resource Manager 负责资源配额、限制、计量和回收；具体平台强制执行由 Platform Adapter 配合。
- Event Manager 负责统一事件机制，并执行应用隔离和事件访问权限控制。
- Messaging Adapter 复用 HXX Network 已定义的通信标准，不另行建设平行通信协议。
- Storage Adapter 提供存储抽象，但不要求所有平台使用同一种数据库或存储引擎。
- Runtime Diagnostics 提供可观测性，同时遵守隐私和数据最小化要求。

### 2.4 统一执行上下文与契约

Runtime 使用统一 Execution Context 显式携带执行所需的身份、授权、平台和调用关联信息，避免依赖隐式全局状态。

Runtime 模块间及 SDK 与 Runtime 间的公共契约应保持一致，至少覆盖：

- API 命名和参数约定；
- 返回值与异步调用约定；
- 数据结构和 Schema；
- 版本兼容约定；
- 错误模型和稳定错误码；
- 执行上下文及调用关联信息。

---

## 3. Application Runtime

**决策编号：HN-01.16-422 至 HN-01.16-438**  
**状态：已确认**

### 3.1 Application Runtime 模型

1. 一个 Runtime 可以承载多个 Application Runtime。
2. 每个 Application Runtime 是独立的逻辑执行环境，不要求必须运行在独立 OS 进程中。
3. 每个 Application Runtime 拥有独立的 Application Context 和 Execution ID。
4. Application Context 和 Execution ID 由可信 Runtime 创建和管理，Application 不得自行伪造或提升其可信属性。

### 3.2 应用隔离范围

每个 Application Runtime 至少具有以下独立作用域：

- 身份与授权上下文；
- 私有数据和存储空间；
- 模块加载与模块实例；
- Task 及其执行状态；
- 事件订阅和事件访问权限；
- 资源计量及配额；
- 执行上下文和生命周期状态。

默认情况下，一个 Application 不得直接访问另一个 Application 的内部状态、内存或私有数据。

应用之间需要协作时，应通过公开 API、Capability Invocation、Message 或 Event 等受控机制进行，不得绕过公开契约直接访问对方内部实现。

### 3.3 逻辑隔离与物理隔离

- 所有平台均须满足统一的逻辑隔离要求。
- 物理隔离方式由 Platform Adapter 根据平台能力和应用风险等级实现。
- 不可信或高风险 Application 应获得足够强度的隔离。
- 如果目标平台无法提供满足要求的隔离能力，Runtime 应限制该应用的能力或拒绝执行，不得仅以逻辑约定替代必要的安全边界。

### 3.4 资源与生命周期

- Application Runtime 的资源应独立计量，并支持相应配额和限制。
- Application、Module、Task 和 Runtime 分别具有各自的生命周期；对象间的生命周期协调不得混淆为同一个状态机。
- Runtime 可以支持应用暂停和恢复，但不承诺所有平台都能冻结并恢复完整进程内存。
- 应明确区分内存状态、持久化数据和执行状态。
- 恢复策略应考虑重新启动、状态恢复、执行恢复、人工处理和不恢复等不同场景；具体 Task 恢复策略由 Task Runtime 的统一契约进一步约束。

### 3.5 故障隔离

Application 发生故障时，优先隔离故障应用及其执行上下文，不应默认导致整个 Runtime 退出。

V1 先实现客户端 Runtime 的多应用基础能力和逻辑隔离；更强的物理隔离及分布式恢复能力分阶段增强。

---

## 4. Module Loader Architecture

**决策编号：HN-01.16-439 至 HN-01.16-456**  
**状态：已确认**

### 4.1 职责边界

Package、Manifest 和 Module Loader 分工明确：

- Package 定义可分发、可验证的模块交付单元。
- Manifest 声明模块身份、入口、依赖、兼容性和所需能力等信息。
- Package Trust / Verification 负责来源、完整性及可信性验证。
- Module Loader 消费验证结果，负责依赖解析、加载、初始化、卸载和失败清理，不重复实现信任验证体系。

### 4.2 模块分类与入口

- 模块区分 Shared Module、Platform Module 和 Execution Module。
- 模块入口区分 Entry Module 与 Optional Module。
- Entry Module 必须显式声明，不能依赖不确定的隐式入口推断。

### 4.3 依赖管理

1. 模块依赖必须显式声明。
2. 构建或安装阶段生成锁定的依赖清单。
3. V1 以静态依赖为主，受控动态加载为辅。
4. 动态加载目标必须预先声明并可验证。
5. 不允许通过任意 URL 加载未经声明和验证的远程可执行代码。
6. 依赖图由 Toolchain 在构建阶段验证；Runtime 负责执行加载和依赖生命周期管理。
7. Runtime 不承担运行时自动升级依赖的职责。

### 4.4 加载事务与失败处理

- 模块加载采用可回滚的逻辑事务。
- 加载过程失败时，应清理本次加载所创建的资源和部分初始化状态。
- 加载前应检查 Package 完整性、Runtime/平台兼容性及必要授权。
- 加载失败不得留下无法追踪的半初始化模块实例。

### 4.5 Registry、缓存与版本

- Module Registry 默认采用内存实现，不要求 V1 建设独立的分布式模块注册服务。
- Module Cache 采用内容寻址方式。
- 不同 Application 可以复用相同模块内容缓存，但模块执行实例和运行上下文必须相互独立。
- 模块产物不可变；更新通过发布新版本或新内容摘要完成。
- 模块卸载必须遵循引用关系和资源释放规则。

### 4.6 平台适配与 V1 范围

- 各平台使用统一 Module Loader 接口。
- 平台差异由 Platform Module Execution Adapter 封装。
- V1 不要求实现生产级 Hot Reload。
- 优先实现可靠的依赖解析、验证、加载、失败回滚和卸载流程。

---

## 5. Provider Runtime Architecture

**决策编号：HN-01.16-477 至 HN-01.16-496**  
**状态：已确认**

### 5.1 定位与对象模型

Provider Runtime 负责 Provider 实例的运行、生命周期和执行环境管理，不负责重新定义 Capability 标准，也不替代 Provider Registry 或 Security Manager。

Provider 相关对象分为三层：

1. **Provider Package**：Provider 的可分发交付单元。
2. **Provider Definition**：Provider 的声明、接口、版本、兼容性和配置定义。
3. **Provider Instance**：实际运行中的 Provider 实例，具有独立生命周期和执行状态。

### 5.2 生命周期

Provider Instance 的主要生命周期状态：

`Discovered → Validated → Loaded → Initializing → Ready`

运行期间可以进入：

- `Degraded`
- `Stopping`
- `Stopped`
- `Unloaded`

异常状态包括：

- `Failed`
- `Quarantined`

状态变化必须由 Provider Runtime 管理，不能由调用方直接修改内部状态。

### 5.3 执行环境

Provider Runtime 支持三种执行环境：

| 执行环境 | 说明 |
|---|---|
| In-Process | 与 Runtime 在同一进程内运行，适用于可信且风险可控的 Provider |
| Isolated Process | 在独立进程或隔离执行单元中运行，适用于需要更强故障或安全隔离的 Provider |
| Remote | 由远端 Runtime 或服务提供执行能力，通过 HXX Network 标准通信 |

不同信任等级采用差异化隔离。信任等级包括：

- `Trusted`
- `Verified`
- `Untrusted`

第三方或不可信 Provider 默认不得获得与可信内置 Provider 相同的执行权限和隔离待遇。

### 5.4 Provider Host Contract

Provider 通过统一 Provider Host Contract 与 Runtime 交互。

Contract 至少覆盖：

- Provider 描述与能力信息；
- 初始化及配置；
- 健康检查；
- 执行请求；
- 可选的取消操作；
- 生命周期和错误反馈。

Provider 不得直接访问 Runtime Core 的内部模块或内部状态。跨进程交互通过受控 IPC；远程交互复用 HXX Network 已定义的通信标准。

接口数据采用可验证的 Schema，并执行版本兼容检查。执行时使用可信 Execution Context。

### 5.5 语言与平台

- Provider 实现语言不限定为单一语言。
- V1 优先支持 TypeScript 和 Go 的基础接入。
- 不同平台通过对应的 Provider Host / Platform Adapter 提供一致的外部契约。
- 不因语言差异而放宽身份、授权、Schema 或执行边界验证。

### 5.6 并发与资源控制

- Provider Runtime 管理 Provider 并发、队列、超时和取消。
- Provider 的并发限制应可由 Manifest 声明。
- 实际资源配额与强制限制由 Runtime 的资源管理机制及平台适配层协同落实。
- 不允许 Provider 绕过 Runtime 直接无限制占用共享资源。

### 5.7 状态与数据隔离

以下状态应明确区分：

- Provider Runtime State；
- Provider Configuration；
- Provider Persistent Data；
- Provider Execution Context；
- Provider Task State。

每个 Provider 应具有独立的数据空间和访问边界。敏感凭证通过 Security Manager 管理，不应由 Provider 自行以明文配置或普通文件方式保存。

### 5.8 健康检查与故障隔离

健康状态包括：

- `Healthy`
- `Degraded`
- `Unhealthy`
- `Unavailable`
- `Quarantined`

Runtime 应能够识别 Provider 故障，实施基础故障隔离、健康状态更新和恢复控制。单个 Provider 的故障不应无条件扩散到其他 Provider 或整个 Runtime。

### 5.9 更新与卸载

- Provider 版本更新采用不可变版本策略。
- 更新时通过新版本实例或新版本产物完成切换。
- 应保留必要的旧版本，以支持失败回退。
- Provider 卸载与其业务持久化数据删除是两个独立操作；卸载不得默认删除业务数据。

### 5.10 V1 范围

V1 优先实现：

- 本地 Provider 基础运行；
- Provider 生命周期管理；
- 基础执行隔离；
- 并发、超时和取消控制；
- 健康状态与故障隔离；
- 不可变版本更新及基础回退。

跨节点 Provider 迁移等复杂能力不属于 V1 必须实现范围。

---

## 6. Device / Edge / Cloud Runtime Coordination

**决策编号：HN-01.16-557 至 HN-01.16-576**  
**状态：已确认**

### 6.1 设计定位

端边云协同不是构建一个跨所有节点共享状态的分布式操作系统。

Device、Edge 和 Cloud 节点各自运行独立 Runtime，通过 HXX Network 已有的身份、信任、Directory、Discovery、通信和 Gateway 能力协同。

各节点不共享内部内存、私有数据库或执行状态；跨节点协作必须通过明确的标准接口和受控请求完成。

### 6.2 节点类型

| 节点类型 | 主要定位 |
|---|---|
| Device Runtime | 用户设备上的应用、Agent、本地 AI 推理及设备能力执行 |
| Edge Runtime | 企业局域网、边缘服务器和私有部署环境，提供低延迟及区域数据处理能力 |
| Cloud Runtime | 弹性计算、远程 AI 推理、长时间任务及跨区域服务 |

三类节点可以具有不同的计算资源、网络条件和平台能力，但应遵循统一的 Runtime 逻辑契约和 HXX Network 协作标准。

### 6.3 独立运行与状态所有权

每个节点独立管理本节点的：

- Application Runtime；
- Task；
- Provider；
- Resource；
- 本地数据和持久化状态；
- 本地安全策略执行状态。

节点之间只交换完成协作所需的请求、结果、状态引用和必要元数据，不共享内部数据库事务或私有运行状态。

### 6.4 执行位置策略

统一执行位置策略 `ExecutionPlacementPolicy`：

| 策略 | 含义 |
|---|---|
| `device-only` | 仅允许在设备本地执行 |
| `edge-preferred` | 优先使用 Edge；不满足约束时按策略决定是否回退 |
| `cloud-preferred` | 优先使用 Cloud；不满足约束时按策略决定是否回退 |
| `automatic` | Runtime 根据约束和策略自动选择执行位置 |
| `explicit-location` | 调用方或管理策略明确指定目标位置 |

执行位置选择必须先满足安全、隐私和数据驻留等硬约束，再考虑性能、延迟、成本、功耗、网络状况和资源负载。

用户策略和组织策略优先于一般性能优化。任何自动选择都不得绕过明确的数据位置限制或授权边界。

### 6.5 Provider 发现与选择

- Provider 发现复用 HXX Network Directory、Discovery 和 Provider Registry。
- 不另行建设一套与 HXX Network 平行的 Provider 注册中心。
- Provider 选择采用两阶段方式：
  1. **硬约束过滤**：身份与信任、授权、数据驻留、隐私、安全等级、版本和平台兼容性。
  2. **候选排序**：在满足硬约束的候选项中，根据延迟、性能、可用性、成本和资源状况进行选择。

### 6.6 跨节点 Capability Invocation

跨节点调用复用统一 `CapabilityRequest` 契约，并扩展必要的跨节点关联字段，例如：

- `sourceNodeId`
- `targetNodeId`
- `audience`
- `deadline`
- `idempotencyKey`
- `correlationId`

目标 Runtime 必须独立验证请求来源、身份、授权、请求完整性、目标 Audience 和有效期。源节点已经完成的授权检查不能替代目标节点的独立验证。

跨节点调用应有明确的超时、幂等和结果核实机制，不能将网络传输成功等同于业务执行成功。

### 6.7 跨节点 Task 模型

采用 **Local Task + Remote Task Reference** 模型：

- 发起节点管理本地 Task。
- 目标节点创建并管理自己的 Remote Task。
- 每个节点拥有自己的 Task ID 和状态机。
- 本地任务可保存远端任务引用及关联标识。
- 节点之间可以表达任务关联和依赖，但不共享数据库事务。
- 不建设通用的跨节点分布式任务引擎作为基础前提。

跨节点任务的取消、重试和结果确认必须遵循目标节点的任务契约，并考虑外部副作用及结果未知状态。

### 6.8 数据传输策略

统一 `DataTransferPolicy` 控制跨节点数据传输，至少考虑：

- 数据分类；
- 允许的目标节点或区域；
- 允许的操作类型；
- 加密要求；
- 脱敏和数据最小化；
- 是否需要用户或组织确认；
- 数据保留期限；
- 传输量和其他传输限制。

数据传输模式区分：

- `local-data`：数据留在本地，只传递必要的控制信息或引用。
- `filtered-data`：经过筛选、脱敏或最小化处理后传输。
- `remote-data`：按策略允许将所需数据传输到远端执行节点。

具体传输方式必须服从身份、授权、安全和数据驻留策略。

### 6.9 网络中断与恢复

- 网络中断时，本地任务在本地资源和策略允许的情况下继续运行。
- 远程任务保留最后一次已确认的状态。
- 网络恢复后，发起节点应先向目标节点查询任务或操作状态，再决定是否重试。
- 禁止在无法确认原操作结果时无条件重放可能产生外部副作用的请求。
- 对结果未知的请求，应依靠幂等标识、状态查询和明确的恢复策略处理。

### 6.10 节点身份与信任边界

- 每个 Node 和 Runtime 均具有独立身份。
- 节点身份可信不代表该节点上运行的所有 Application、Agent 或 Provider 自动可信。
- 跨节点委托必须明确主体、目标、Audience、权限范围和有效期。
- 目标节点仍须执行本地身份、授权和策略验证。
- 信任关系不得因一次成功调用而无边界地扩张。

### 6.11 资源协同与能力兼容

资源协同可以考虑性能、网络、成本、功耗和节点负载，但安全、隐私、数据驻留和授权始终是硬约束。

节点通过 `NodeCapabilityProfile` 描述自身可支持的：

- Runtime 能力和版本；
- Standard 版本；
- Capability；
- Provider Contract；
- 操作系统和平台特征；
- 资源能力；
- 安全 Profile。

执行前应检查目标节点与请求所需能力之间的兼容性。能力声明不能代替实际授权和执行时验证。

### 6.12 V1 实施边界

V1 优先支持：

- Device Runtime；
- 设备本地执行；
- 基础远程 Capability 调用；
- 基础 Execution Placement Policy；
- Remote Task Reference；
- 跨节点身份、授权和数据传输策略的基础执行。

以下能力不作为 V1 必须实现内容：

- 通用分布式调度；
- 跨节点 Task 迁移；
- 自动故障接管；
- 复杂的全局资源调度系统。

后续如需扩展，应基于现有节点独立性、统一请求契约和任务引用模型演进，不应破坏节点状态所有权边界。

---

## 7. 跨章节一致性约束

以下约束是已确认章节之间必须共同遵守的架构边界：

1. **Runtime Core 不等于微服务系统。** 逻辑模块化是强制要求，独立进程和分布式部署不是默认要求。
2. **Application 隔离是默认行为。** 应用之间通过公开 API、Capability、Message 和 Event 协作。
3. **Package 验证与模块加载分离。** Loader 消费可信验证结果，不重复建设信任体系。
4. **Provider 通过 Host Contract 接入。** Provider 不得直接访问 Runtime Core 内部模块。
5. **执行环境按风险选择。** In-Process、Isolated Process 和 Remote 是不同执行形态，不代表不同的公共 API 契约。
6. **执行上下文必须显式传递。** 身份、授权和调用关联信息不能依赖不受控的隐式全局状态。
7. **跨节点不共享内部状态。** 每个节点独立拥有自己的 Application、Task、Provider、Resource 和持久化数据。
8. **跨节点调用必须由目标节点独立验证。** 源节点的检查不能代替目标节点的安全边界。
9. **数据位置与隐私策略优先。** 性能、成本或自动调度不能突破安全和数据驻留约束。
10. **V1 控制实现复杂度。** 先完成可验证、可运行的基础 Runtime 和受控协作，再分阶段增加复杂分布式能力。

---

## 8. 术语表

| 术语 | 含义 |
|---|---|
| Runtime Core | 跨平台 Runtime 的核心逻辑模块集合 |
| Platform Adapter | 封装操作系统、运行环境和平台差异的适配层 |
| Application Runtime | 单个 Application 的逻辑执行环境 |
| Execution Context | 由可信 Runtime 创建并在执行过程中传递的上下文 |
| Module Loader | 负责模块依赖解析、加载、卸载和失败清理的组件 |
| Provider | 对外提供一个或多个 Capability 实际执行能力的实现单元 |
| Provider Runtime | 管理 Provider 实例、执行环境和生命周期的运行时 |
| Capability Invocation | 对 Capability 发起的一次标准化调用 |
| Local Task | 由当前节点创建并管理的 Task |
| Remote Task Reference | 对远端节点 Task 的引用，不代表本地拥有远端 Task 状态 |
| Execution Placement Policy | 决定 Capability 或任务可在哪类节点执行的策略 |
| Data Transfer Policy | 控制跨节点数据传输范围和处理方式的策略 |
| Node Capability Profile | 节点所支持的 Runtime、Standard、Capability、平台和安全能力描述 |

---

## 9. 决策维护规则

1. 本文档中的决策编号是追踪架构决策的稳定标识。
2. 已确认决策的修改应通过明确的变更记录完成，不应静默覆盖原决策。
3. 新增实现细节不得违反本文档中的职责边界、信任边界和数据所有权约束。
4. 尚未确认章节后续定稿时，应补充其与本文件中已确认章节的接口关系。
5. 本文件是已确认决策的汇总基线，不替代后续按主题拆分的详细 Standard、SDK、API Contract 和 Implementation Specification。

---

**文档结束**
