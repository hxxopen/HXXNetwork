# HXX Agent Network --- ASMP Wire Specification v0.1（已确认基线）

**状态：** Wire-01 至 Wire-05 已完成设计确认；Wire-06.1 至 Wire-06.4.2 已完成设计确认；Wire-06.4.3 尚待设计\
**整理日期：** 2026-12-03\
**协议标识：** `hxx.asmp.v1`

> 本文档只固化截至整理日期已确认的设计基线。尚未完成的 JSON Schema
> 不在本文中伪装成最终实现规范。

## 1. 范围与总体原则

ASMP（Agent Selection & Matching Protocol）定义 Task
场景中的候选发现、准入、评估、邀请、参与接受、最终选择和审批凭证。

ASMP 不负责创建 Task Assignment、Execution Lease、Fencing Token
或商业交易。这些属于 Task、Authorization、Trading 等其他协议。

## 2. Wire-01 Protocol Identity & Versioning

已确认：

-   协议标识：`hxx.asmp.v1`。
-   规范文档版本：`0.1.0`。
-   公共头部字段：`protocol`、`object_type`、`schema_version`、`object_id`、`created_at`。
-   JSON 使用 UTF-8。
-   Hash/签名输入采用 RFC 8785 JSON Canonicalization Scheme（JCS）。
-   对象内容 Hash 使用 SHA-256，并以 Base64URL 表达。
-   Schema Version 与 Object Version 分离。
-   历史对象按其原始 Schema Version 验证，不得静默改变历史语义。

## 3. Wire-02（公共对象与完整性原则）

所有 ASMP
对象必须具有明确协议身份、对象类型和对象标识。需要跨对象引用时，统一使用：

``` json
{
  "object_id": "example_id",
  "object_version": 1,
  "object_hash": "BASE64URL_SHA256_HASH"
}
```

跨对象引用必须验证对象类型、存在性、版本、Hash、业务归属、生命周期和引用权限。签名与
Hash 解决完整性/来源验证问题，不代替授权验证。

## 4. Wire-03 Policy & PolicySnapshot

### 4.1 四类 SelectionPolicy

统一使用 `selection_policy` 对象，通过 `policy_domain` 与 `policy_scope`
区分：

-   `GOVERNANCE_CONSTRAINT`
-   `RISK_CONSTRAINT`
-   `REQUESTER_SELECTION`
-   `CANDIDATE_PARTICIPATION`

四类 Policy 分域组合，不允许跨域覆盖。

### 4.2 Scope 与 Issuer

已确认 Scope 组合：

  Policy Domain             Scope
  ------------------------- -----------------------------------------------
  GOVERNANCE_CONSTRAINT     NETWORK
  RISK_CONSTRAINT           NETWORK / OWNER / ORGANIZATION / AGENT / TASK
  REQUESTER_SELECTION       OWNER / ORGANIZATION / TASK
  CANDIDATE_PARTICIPATION   OWNER / ORGANIZATION / AGENT

Issuer 与 Domain 对应；委托发布必须引用有效 DelegationGrant。Envelope
Signer 与业务 Issuer 分离。

### 4.3 Rules 模块

-   Governance
    Constraint：`identity_constraints`、`trust_constraints`、`security_constraints`、`capability_constraints`、`execution_constraints`、`approval_constraints`。
-   Risk
    Constraint：`risk_level_constraints`、`exposure_constraints`、`commercial_constraints`、`behavior_constraints`、`selection_constraints`、`approval_constraints`。
-   Requester
    Selection：`selection`、`eligibility`、`evaluation`、`invitation`、`candidate_pool`、`approval`。
-   Candidate
    Participation：`participation`、`task_constraints`、`commercial_constraints`、`availability_constraints`、`invitation_handling`、`authorization_constraints`。

### 4.4 Policy Composition

-   Requester：Owner → Organization → Task。
-   Candidate：Owner → Organization → Agent。
-   硬约束取交集；排除列表并集；允许列表交集；风险/安全下限取更严格值；最大限制取更小值。
-   偏好可逐层细化。
-   评分权重采用最高优先级的完整有效配置。
-   审批要求累积，不允许低层策略消除上层审批要求。
-   不兼容时 `DENY/CONFLICT`，不得使用最后写入覆盖。
-   Candidate Participation 对每个候选分别组合。
-   SelectionAuthorization 独立于 Policy；Policy
    允许自动选择不等于授予自动选择权限。

### 4.5 PolicySnapshot

PolicySnapshot 是不可变对象，固定本轮策略组合结果、Policy
引用、授权引用、冲突及未知条件。暂定 ID Prefix `sps_`，不使用普通
object_version 覆盖快照内容。

Snapshot 不冻结动态风险、在线状态和资源可用性；关键操作前仍需 Runtime
Revalidation。

## 5. Wire-04 Authorization Objects

采用 Common Authorization Model + 三个独立 Domain Schema：

1.  SelectionAuthorization；
2.  ParticipationAuthorization；
3.  GovernanceExceptionAuthorization。

### 5.1 SelectionAuthorization

七项 Permission：

-   `TASK_INVITE_CANDIDATES`
-   `TASK_SELECT_AGENT`
-   `TASK_SELECT_EXECUTOR_GROUP`
-   `TASK_AUTO_SELECT_AGENT`
-   `TASK_AUTO_SELECT_EXECUTOR_GROUP`
-   `TASK_APPROVE_SELECTION`
-   `TASK_CONFIGURE_SELECTION_POLICY`

普通选择与自动选择、单 Agent
与执行组权限分离，无隐式继承。自动选择需要独立
Permission、模式、Pattern、风险、预算、审批和 Snapshot 条件。

### 5.2 ParticipationAuthorization

Permission 仅为 `AGENT_AUTO_ACCEPT_INVITATION`。Grantee 只能是
Agent；Organization 只能通过有效 DelegationGrant 授权。自动接受不等于
Task Assignment、执行授权或商业交易授权。

### 5.3 GovernanceExceptionAuthorization

仅 Governance Authority 签发。Governance Rule 必须声明 `EXEMPTIBLE` 或
`NON_EXEMPTIBLE`。不可例外规则不得绕过。例外必须精确绑定规则、主体、操作、资源、风险、审批和监控条件；`expires_at`
必须非空。

### 5.4 DelegationGrant

ASMP 不重复定义 DelegationGrant，只引用既有对象的 ID / Version /
Hash。Owner/Governance Authority 的 delegation 引用为 null；Organization
必须引用有效委托对象。

ASMP 专用授权管理权限：

-   `ASMP_ISSUE_SELECTION_AUTHORIZATION`
-   `ASMP_ISSUE_PARTICIPATION_AUTHORIZATION`
-   `ASMP_MANAGE_SELECTION_AUTHORIZATION`
-   `ASMP_MANAGE_PARTICIPATION_AUTHORIZATION`
-   `ASMP_SUSPEND_AUTHORIZATION`
-   `ASMP_REVOKE_AUTHORIZATION`

业务操作权限不等于授权签发权限。v0.1 默认禁止再委托，除非
DelegationGrant 明确允许。

### 5.5 公共验证与生命周期

-   JSON Schema、Semantic Validator、Authorization Runtime 三层验证。
-   未知 Permission、无效引用、冲突和高风险不可验证状态不得默认放行。
-   `UNAVAILABLE` 与 `DENIED` 区分。
-   生命周期统一为
    `DRAFT`、`ACTIVE`、`SUSPENDED`、`REVOKED`；过期由时间派生。
-   关键操作前实时验证授权。
-   撤销不追溯取消已经合法完成的业务操作或已成立交易义务。

## 6. Wire-05 Object Models

### 6.1 SelectionRound

-   Object Type：`SELECTION_ROUND`；暂定 ID Prefix `srr_`。
-   绑定 Task、PolicySnapshot、SelectionAuthorization。
-   区分 Owner、Requester、Selection Authority、Coordinator。
-   Coordinator 不因流程管理身份自动获得最终选择权。
-   状态：`CREATED`、`DISCOVERING`、`FILTERING`、`ASSESSING`、`RANKING`、`POOL_EXPANDING`、`POOL_FROZEN`、`AWAITING_DECISION`、`AWAITING_APPROVAL`、`FINALIZED`、`NO_CANDIDATE`、`EXPIRED`、`CANCELLED`、`SUPERSEDED`。
-   终态不可恢复；重新选择创建新 Round。
-   SelectionDecision 独立保存，Round 只引用。
-   暂定 16
    个顶层模块：owner、requester、selection_authority、coordinator、task_binding、selection_config、policy_binding、authorization_binding、candidate_pool_binding、round_limits、round_status、result_binding、supersession、created_at、updated_at、extensions（该清单为已讨论字段基线；最终
    Schema 阶段需逐字段核对）。

### 6.2 CandidatePool

-   Object Type：`CANDIDATE_POOL`；暂定 ID Prefix `cpl_`。
-   每个 Round 只能有一个权威 Pool。
-   Pool 与 Entry 生命周期分离。
-   Pool
    状态：`INITIALIZING`、`DISCOVERING`、`FILTERING`、`EXPANDING`、`FROZEN`、`CLOSED`、`CANCELLED`、`EXPIRED`。
-   使用 BOUNDED_EXPANSION，受扩展次数、候选数、邀请数和时间限制。
-   同一 Agent 在同一 Pool 只能有一个有效 Entry。
-   冻结后候选集合不可修改；冻结快照固定 Entry ID/Version/Hash。
-   Invitation/Acceptance 后续变化不修改冻结 Hash。
-   Eligibility Summary 可由 Entry 重算验证。

### 6.3 CandidateEntry

-   Object Type：`CANDIDATE_ENTRY`；暂定 ID Prefix `cen_`。
-   独立 Wire Object，Pool 通过 ID/Version/Hash 引用。
-   同一 Pool 一个 Agent 只能有一个有效 Entry。
-   Eligibility：`PENDING`、`ALLOW`、`ALLOW_WITH_LIMITS`、`REQUIRE_VERIFICATION`、`REQUIRE_OWNER_APPROVAL`、`DENY`。
-   Qualification：`NOT_QUALIFIED`、`QUALIFIED`、`QUALIFIED_WITH_LIMITS`。
-   Entry
    状态：`DISCOVERED`、`INVITED`、`PARTICIPATING`、`EVALUATING`、`QUALIFIED`、`INELIGIBLE`、`DECLINED`、`WITHDRAWN`、`EXPIRED`、`DISQUALIFIED`。
-   Assessment、Invitation、Acceptance 独立建模并引用。
-   冻结快照不因后续 Entry 状态变化而修改。

### 6.4 CandidateAssessment

-   Object Type：`CANDIDATE_ASSESSMENT`；暂定 ID Prefix `cas_`。
-   每次评估独立对象，历史 Assessment 保留。
-   八维：`CAPABILITY_FIT`、`SCHEMA_COMPATIBILITY`、`VERIFICATION`、`REPUTATION`、`AVAILABILITY`、`COST`、`PERFORMANCE`、`SECURITY`。
-   评分采用 0--1 Decimal String；权重来自 PolicySnapshot。
-   Eligibility、Qualification、Aggregate Score 分离。
-   Assessment
    状态：`DRAFT`、`EVALUATING`、`COMPLETED`、`INVALIDATED`、`SUPERSEDED`、`FAILED`。
-   完成后结论不可直接修改；重新评估创建新对象。
-   动态风险、在线状态、预算和资源可用性在关键操作前重验。

### 6.5 Invitation

-   Object Type：`INVITATION`；暂定 ID Prefix `inv_`。
-   每个 Agent 独立 Invitation；批量邀请用 Batch Reference。
-   模式：`DIRECT_INVITE`、`BATCH_INVITE`、`POLICY_DRIVEN_INVITE`。
-   必须具有 `TASK_INVITE_CANDIDATES` 权限。
-   状态：`CREATED`、`SENT`、`DELIVERED`、`VIEWED`、`ACCEPTED`、`DECLINED`、`EXPIRED`、`REVOKED`、`WITHDRAWN`。
-   默认显式接受；自动接受必须有独立 ParticipationAuthorization。
-   投递重试复用原 Invitation ID；实质条件变化创建新 Invitation。
-   每个 Invitation 全局最多一个有效 Acceptance。

### 6.6 Acceptance

-   Object Type：`ACCEPTANCE`；暂定 ID Prefix `acc_`。
-   Acceptance 是候选 Agent 对特定 Invitation 的参与同意凭证。
-   模式：`EXPLICIT_ACCEPTANCE`、`PREAUTHORIZED_AUTO_ACCEPT`。
-   自动接受必须有 `AGENT_AUTO_ACCEPT_INVITATION`
    ParticipationAuthorization。
-   Acceptance 必须绑定
    Invitation、CandidateEntry、CandidatePool、SelectionRound、Task 和
    Agent Identity。
-   状态：`ACCEPTED`、`INVALIDATED`、`SUPERSEDED`。
-   同一 Invitation 全局最多一个有效
    Acceptance，采用幂等键和原子/线性化协调。
-   ParticipationWithdrawal 独立记录。
-   Acceptance 不授予执行权、商业权限或最终选择权。

### 6.7 SelectionDecision

-   Object Type：`SELECTION_DECISION`；暂定 ID Prefix `sdc_`。
-   必须绑定 SelectionRound、冻结
    CandidatePool、Task、PolicySnapshot、SelectionAuthority 和 Decision
    Actor。
-   Outcome：`SELECTED`、`NO_CANDIDATE_SELECTED`、`PARTIALLY_SELECTED`。
-   Selected 与 Non-Selected Candidates 分别记录。
-   默认被选中 Agent 必须有本轮有效 Acceptance。
-   Finalize
    前重新验证授权、策略、冻结池、候选资格、Assessment、Acceptance、动态风险/可用性和审批。
-   原子 Finalize、全局幂等；每个 Round 最多一个当前有效最终 Decision。
-   Decision 不可修改；重新选择使用新 Round 和 Supersession。
-   Decision 不创建 Assignment、Lease、Fencing Token 或交易。

### 6.8 SelectionApproval

-   Object Type：`SELECTION_APPROVAL`；暂定 ID Prefix `sap_`。
-   每条审批意见是独立对象，审批权限主体与实际审批人分离。
-   必须绑定 SelectionRound、Task、PolicySnapshot、Approval Requirement
    和 Proposal Digest。
-   类型：`OWNER_APPROVAL`、`ORGANIZATION_APPROVAL`、`GOVERNANCE_APPROVAL`、`RISK_APPROVAL`、`CUSTOM_APPROVAL`。
-   决定：`APPROVED`、`REJECTED`、`ABSTAINED`。
-   生命周期：`VALID`、`INVALIDATED`、`SUPERSEDED`、`REVOKED`。
-   审批要求由 PolicySnapshot 决定，多项要求累积生效。
-   Proposal Digest 实质内容变化时必须重新审批；旧批准不得继承到新
    Digest。
-   Approval 不授予最终选择权，也不直接创建 Decision、Assignment
    或交易。

## 7. Wire-05 Cross-Object References & State Validation

### 7.1 统一引用

所有跨对象引用使用：

-   `object_id`
-   `object_version`
-   `object_hash`

验证对象类型、存在性、版本、Hash、业务归属、生命周期和引用权限。

### 7.2 引用语义

区分：

-   **Immutable Reference**：不可变对象或冻结快照的精确引用；
-   **Version-Pinned Reference**：固定历史对象版本；
-   **Runtime Revalidation Reference**：关键操作前重新验证动态状态。

历史验证回答"当时是否有效"；Runtime Revalidation
回答"现在是否允许继续"。

### 7.3 状态一致性

必须验证： - Round 与 Pool 的唯一权威关系； - Decision 只能引用 FROZEN
Pool； - Entry 必须属于对应 Pool/Round； - Assessment 必须绑定正确
Entry/Agent/PolicySnapshot； - Invitation 与 Acceptance 的
Agent、Entry、Task、Round 一致； - 一个 Invitation 最多一个有效
Acceptance； - Decision 的候选、Assessment、Acceptance 和 Selection
Pattern 一致； - Approval 必须绑定同一 Proposal Digest； -
终态不可直接恢复，历史对象不可静默覆盖。

### 7.4 三层验证

1.  JSON Schema Validation：字段、类型、枚举和结构。
2.  Semantic Validation：引用、版本、Hash、业务关系和状态机。
3.  Runtime Authorization & State
    Validation：当前授权、风险、资格、可用性和操作权限。

### 7.5 分布式验证与原子性

-   优先向对象 Home Node 或权威数据源解析。
-   可信缓存必须包含版本、Hash、签发节点和有效期。
-   高风险操作不能使用过期缓存代替实时验证。
-   节点不可达返回 `UNAVAILABLE`，不得伪造 `NOT_FOUND`。
-   不要求全网复制所有业务对象，也不要求跨全网 ACID。
-   Round-Pool 创建、Invitation-Acceptance 唯一性、Round-Decision
    Finalize 等关键操作在各自权威协调域内保证原子性或等效线性化语义。
-   使用幂等键、Outbox/Inbox、版本控制和恢复机制实现跨节点业务一致性。

### 7.6 统一验证结果

已确认枚举：

`VALID`、`INVALID_SCHEMA`、`INVALID_REFERENCE`、`VERSION_MISMATCH`、`HASH_MISMATCH`、`SIGNATURE_INVALID`、`STATE_CONFLICT`、`LIFECYCLE_INVALID`、`AUTHORIZATION_DENIED`、`POLICY_VIOLATION`、`ELIGIBILITY_FAILED`、`ACCEPTANCE_MISSING`、`APPROVAL_INCOMPLETE`、`PROPOSAL_DIGEST_MISMATCH`、`DUPLICATE_OPERATION`、`EXPIRED`、`REVOKED`、`UNAVAILABLE`。

## 8. Wire-06 Schema Package Architecture（历史记录；以第 11 节最新确认基线为准）

### 8.1 文件组织

采用公共定义 + 独立对象 Schema + 根入口 Schema：

``` text
schemas/
  common/
  selection-round.schema.json
  candidate-pool.schema.json
  candidate-entry.schema.json
  candidate-assessment.schema.json
  invitation.schema.json
  acceptance.schema.json
  selection-decision.schema.json
  selection-approval.schema.json
  asmp-wire.schema.json
```

### 8.2 公共头部（已被后续 Wire-06.2.1/06.3.2 修订）

历史版本曾确认公共头部字段：

-   `protocol`
-   `object_type`
-   `schema_version`
-   `object_id`
-   `created_at`

以上为历史记录。当前 Header 已增加 `updated_at`，详见第 11.3 节。

`protocol` 固定 `hxx.asmp.v1`；`object_type`
使用八种对象枚举；`schema_version` 使用 SemVer；`created_at` 使用 UTC
RFC3339。

`schema_version` 与 `object_version` 严格分离；`object_version` 不放入
Protocol Header，具体位置由公共 Envelope/对象元数据层 Schema
进一步确定。

### 8.3 严格 Schema 约束

Wire-06.1 已确认：

-   JSON Schema Draft 2020-12；
-   公共 Schema、八个对象 Schema、根入口 Schema 分层；
-   跨对象引用统一 ID / Version / Hash；
-   默认 `additionalProperties: false`；
-   显式 `extensions`，不得借扩展字段覆盖核心业务语义；
-   JSON Schema、Semantic Validator、Runtime Validator 职责分离。

### 8.4 尚未完成

公共 Schema 的其余部分（Object
Reference、Principal、Timestamp、Hash、Signature、Lifecycle、Validation
Result）、八个对象的机器可执行 JSON Schema、根入口
Schema、语义验证规则文件和 Conformance Test Vectors 尚待后续完成。

## 9. 设计冻结与变更管理

Wire-01 至 Wire-05 的已确认决策构成 v0.1
设计基线。后续如发现冲突或实现问题，应提出明确变更记录，说明影响对象、兼容性、迁移和版本策略；不得静默修改已确认语义。

## 10. 后续工作顺序

1.  完成 Wire-06 Common Schema。
2.  逐个生成八个对象 JSON Schema。
3.  生成根入口 Schema。
4.  完成 Cross-Object Semantic Validation Specification。
5.  建立状态转换矩阵。
6.  建立 Conformance Test Vectors（合法对象、错误引用、版本/Hash
    冲突、并发 Acceptance、重复 Finalize、Proposal Digest 不匹配等）。


---

# 11. Wire-06 最新确认补充基线（截至 2026-12-03）

> 本节记录在早期基线之后逐项确认的规范决策。若第 2–10 节与本节存在冲突，以本节为准。尚未完成的部分明确标记为待设计，不代表已经具备可执行 Schema。

## 11.1 Wire-06.1 Schema Package Architecture

已确认：

1. Schema 采用公共 Schema、独立对象 Schema、根入口 Schema 三层组织。
2. 使用 JSON Schema Draft 2020-12。
3. 默认 `additionalProperties: false`；扩展只能通过显式 `extensions`，不得覆盖或重新解释核心字段。
4. 跨对象引用统一使用 Object Reference：ID、Version、Hash 三字段。
5. 严格区分 `schema_version` 与 `object_version`。
6. JSON Schema、Semantic Validator、Runtime Validator 三层职责分离：结构校验、语义/引用校验、当前授权与运行状态校验。
7. 目录基线：

```text
schemas/
  common/
  selection-round.schema.json
  candidate-pool.schema.json
  candidate-entry.schema.json
  candidate-assessment.schema.json
  invitation.schema.json
  acceptance.schema.json
  selection-decision.schema.json
  selection-approval.schema.json
  asmp-wire.schema.json
  semantic/
    reference-validation.md
    lifecycle-validation.md
    state-transition-matrix.md
  test-vectors/
    valid/
    invalid/
```

## 11.2 Wire-06.2 Common Schema

### 11.2.1 Header

Header 当前固定六个字段：

- `protocol`
- `object_type`
- `schema_version`
- `object_id`
- `created_at`
- `updated_at`

`protocol` 固定为 `hxx.asmp.v1`；`object_type` 使用八种 ASMP 对象类型；`schema_version` 使用 SemVer；时间使用 UTC RFC 3339。

`created_at` 是对象首次创建时间，永久不变；`updated_at` 是当前对象版本最后一次成功提交时间。创建时二者相等；成功产生新版本时更新 `updated_at`。读取、转发、失败更新不得改变时间。时间戳不保证严格递增，版本号才是版本先后顺序的权威依据。Payload 不重复定义对象级 `created_at` / `updated_at`；具有独立业务含义的业务时间仍可保留。

### 11.2.2 Object Reference

统一结构：

```json
{
  "object_id": "cpl_example",
  "object_version": 3,
  "object_hash": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
}
```

- 三字段全部必填，`additionalProperties: false`。
- `object_id`：非空字符串，长度 1–256。
- `object_version`：正整数，最小值 1。
- `object_hash`：SHA-256 Base64URL 无填充，固定 43 字符，正则 `^[A-Za-z0-9_-]{43}$`。
- 公共引用 Schema 不限定 ID 前缀；具体前缀由对象 Schema 和 Semantic Validator 验证。
- 暂定 Prefix：`srr_`、`cpl_`、`cen_`、`cas_`、`inv_`、`acc_`、`sdc_`、`sap_`、`sps_`；发布前必须检查全网 ID Prefix Registry。
- 引用必须固定精确版本，禁止 `latest`、`current`、`*`；Hash 必须匹配该版本。历史引用不随对象升级改变，当前有效性由 Runtime Validator 重新验证。
- 不在公共引用中增加 `object_type`；由上下文确定预期类型，再由 Semantic Validator 验证真实对象类型。

### 11.2.3 Principal

Principal 仅有 `OWNER`、`ORGANIZATION`、`AGENT` 三种类型，统一采用 `principal_type` + `principal_binding`，绑定 ID/Version/Hash。Node、Instance 与 Principal 分离；Principal 不承载角色、权限、信任度或声誉属性。

### 11.2.4 Actor

Actor 支持 `OWNER`、`ORGANIZATION`、`AGENT`、`SYSTEM` 四种类型，统一采用 `actor_type` + `actor_binding`。Actor 与 Principal 独立；直接操作时可以相同，委托操作必须验证主体关系和授权链。SYSTEM 使用独立系统服务身份，不能成为权限后门。Actor 与 Execution Context 分离。

### 11.2.5 Execution Context

统一 Execution Context Object，包含 `execution_id`、`execution_kind`、`execution_timestamp`，以及适用时的 Instance、Node、Session、Trace 等字段。`execution_kind`：`INTERACTIVE`、`BACKGROUND`、`SYSTEM`、`AUTOMATED`。Instance/Node 按实际执行环境条件必填。Execution Context 不替代 Principal、Actor、Authorization、Task Execution Lease 或 Audit Event。

### 11.2.6 Audit Context

统一包含：`operation_code`、`correlation_id`、`causation_id`、`idempotency_key`、`audit_event_binding`。Operation Code 使用 `ASMP.OBJECT_TYPE.ACTION` 命名并建立稳定注册机制。分布式审计采用 Correlation、Causation、Audit Event 三层；Audit Context 不重复存储完整 Audit Event 或完整性证明。

### 11.2.7 Extension Schema

Extensions 采用数组，每项包含 `extension_id`、`extension_version`、`criticality`、`data`。使用 URI 命名空间；扩展版本独立于 ASMP Schema Version；不得覆盖或重新解释核心字段。`criticality` 为 `REQUIRED` 或 `OPTIONAL`。未知 REQUIRED 扩展必须拒绝处理；未知 OPTIONAL 扩展可在安全前提下保留并转发。扩展数据参与对象 Hash 和完整性验证，不能绕过授权、状态机和审计，并受资源限制与安全隔离约束。

## 11.3 Wire-06.3 Common Object Envelope & Lifecycle

### 11.3.1 Common Object Envelope

统一 Envelope 由五个模块构成：`header`、`object_version`、`payload`、`integrity`、`proofs`。Header、Object Version、Payload、Integrity、Proofs 分层验证；八种对象通过 `object_type` 分发到独立 Payload Schema。Envelope 不承载业务状态机。Integrity 与 Proofs 分离。对象级 `created_at` 由 Header 负责；Payload 不重复定义对象级创建/更新时间。

### 11.3.2 Envelope Versioning & Immutability

- 每个 Object ID 的 Object Version 从 1 开始，严格单调递增且唯一，由权威存储/协调机制分配。
- 已提交版本不可变；修改必须产生新版本，不得原地修改。
- 使用乐观并发控制；原子验证预期版本、Hash、授权、生命周期和状态迁移。
- 区分精确版本查询与 Current Version 动态查询；跨对象引用必须使用精确版本。
- `created_at` 永久不变；`updated_at` 按成功版本提交更新。时间不替代版本号排序。

### 11.3.3 Object Creation & Update

- 创建版本固定为 1，`created_at = updated_at`。
- Object ID 和 Object Type 创建后不可改变。
- 创建经过 Schema、Semantic、Authorization 验证，并支持幂等保护。
- 更新携带预期 Object Version 和 Object Hash；生成完整新对象版本，版本号加 1，重新计算 Hash，并按需生成 Proof。
- 验证、版本持久化、Current Version 指针更新必须原子完成。
- 状态变更操作使用持久化幂等机制：同键同请求返回原结果；同键不同请求拒绝；超时未知结果通过原幂等键查询。
- 统一操作结果代码：`CREATED`、`UPDATED`、`VERSION_CONFLICT`、`IDEMPOTENCY_KEY_CONFLICT`、`OBJECT_NOT_FOUND`、`OBJECT_ALREADY_EXISTS`、`VALIDATION_FAILED`、`AUTHORIZATION_DENIED`、`LIFECYCLE_CONFLICT`、`OPERATION_PENDING`、`OPERATION_RESULT_UNKNOWN`。

### 11.3.4 Object Deletion & Tombstone

- 逻辑删除优先，不得直接删除权威对象历史。
- Tombstone 是新的 Object Version；Tombstone 后原对象不可恢复，重新创建必须使用新 Object ID。
- 标准 Tombstone Reason：`OWNER_REQUESTED`、`ORGANIZATION_REQUESTED`、`GOVERNANCE_ORDERED`、`POLICY_VIOLATION`、`EXPIRED`、`SUPERSEDED`、`SECURITY_INCIDENT`、`ADMINISTRATIVE`。
- 业务生命周期终态与 Tombstone 分离；过期或替代不自动等于删除。
- Tombstone Metadata 记录原因、请求主体、授权依据、生效时间、保留策略引用。
- Current Version 指向 Tombstone；禁止新的正常业务操作，但历史审计、历史引用验证和既有业务义务继续保留。
- 物理擦除由独立数据保留和隐私管理机制负责。

### 11.3.5 Object Lifecycle & Status Metadata

所有 ASMP 对象统一 Object Status：`ACTIVE`、`SUSPENDED`、`REVOKED`、`EXPIRED`、`TOMBSTONED`。Object Lifecycle 与对象自身 Business Lifecycle 分离并独立验证。Lifecycle 元数据放入 `object_version.lifecycle`。`REVOKED`、`EXPIRED`、`TOMBSTONED` 为不可恢复终态；状态变更产生新版本，历史由版本链和 Audit Event 保留。`EXPIRED` 可由有效期规则派生，不要求到期时立即写入新版本；需要权威记录时通过正式生命周期操作固化。

### 11.3.6 Lifecycle Evaluation & Effective Status

- 持久化 `object_status` 与运行时 `effective_status` 分离。
- 有效期采用统一 UTC 模型 `[not_before, expires_at)`；`validity_result` 独立表达，不扩展五种 Object Status。
- 可信时间机制必须考虑时钟偏差和不确定区间；边界不确定时返回 `INDETERMINATE`，关键操作 fail-closed。
- Runtime Evaluation Result 记录对象 ID/Version/Hash、状态、有效期、时间可信度、评估时间、评估结果和原因代码。
- 缓存受限；关键业务操作重新验证权威状态。

### 11.3.7 Lifecycle Events & Transition Evidence

统一 Lifecycle Event Registry 初始事件：`OBJECT_CREATED`、`OBJECT_ACTIVATED`、`OBJECT_SUSPENDED`、`OBJECT_REACTIVATED`、`OBJECT_REVOKED`、`OBJECT_EXPIRED`、`OBJECT_TOMBSTONED`、`OBJECT_EXPIRY_RECORDED`、`OBJECT_LIFECYCLE_CORRECTED`。Event Schema Version 独立管理。每次成功的显式生命周期状态变更产生新 Object Version 和唯一 Lifecycle Event，并与审计关联原子提交。事件采用 RFC 8785 JCS、SHA-256、Base64URL 无填充，以及按风险要求的签名/Proof。跨节点传播使用 Outbox/Inbox、至少一次投递、持久化去重和幂等消费。按 Object Version 判定顺序；乱序补齐，冲突进入核验。Correction 必须独立授权、不可改写原事件，且不得绕过不可逆终态。

### 11.3.8 Object Version History & Chain Verification

- 每个 Object ID 使用不可变、连续的 Hash-Linked Version Chain；每个版本绑定前一版本号和 Hash。
- 每个对象只有一个权威 Current Version Head；Head 与版本提交原子更新。
- 支持单版本、版本区间和完整历史验证。
- 分叉、断链、Hash 冲突保留证据并进入核验流程，不自动合并或覆盖。
- 同步模式：`FULL_HISTORY_SYNC`、`RANGE_SYNC`、`HEAD_SYNC`。
- 支持可信 Chain Checkpoint、历史归档和恢复验证。
- 版本历史是单对象范围的权威线性历史，不依赖区块链或全网共识。

### 11.3.9 Object Version Snapshot & Export

- Snapshot 类型：`SINGLE_VERSION`、`CURRENT_VERSION`、`VERSION_RANGE`、`FULL_HISTORY`。
- 使用独立 Snapshot Manifest 和 Package Integrity，记录导出范围、捕获 Head、来源和完整性；Object Hash 与 Package Hash 分离。
- 按导出范围授权；跨对象引用默认只保留 ID/Version/Hash，不自动展开关联对象。
- 敏感 Snapshot 支持加密和完整审计。
- 导入模式：`VERIFY_ONLY`、`ARCHIVE_IMPORT`、`REPLICA_RESTORE`、`AUTHORITY_MIGRATION`。
- 权威迁移必须独立授权、固定迁移 Head、冻结写入或使用 fencing，完成历史验证与权威交接，防止双重权威。
- Snapshot 不是新的 Object Version；导入不自动取得写入权。

## 11.4 Wire-06.4 Integrity Architecture

### 11.4.1 Integrity Architecture

本节已确认整体架构决策：统一管理对象、事件、版本链、快照及证明的完整性关系；Hash、Signature、Proof、Checkpoint 各自职责分离；完整性验证不替代身份、授权、生命周期或业务语义验证；不同完整性对象使用明确类型边界和可演进的算法/规范标识。具体签名与 Proof 数据结构将在 Wire-06.4.3 继续定义。

### 11.4.2 Hashing & Canonicalization

**规范化：**统一 RFC 8785 JCS + UTF-8；不额外进行 Unicode NFC/NFD 归一化；对象成员按 JCS 规则排序，数组保持原顺序；拒绝重复 JSON 键、非法 UTF-8 和非标准数值（如 NaN、Infinity）。

**算法：**默认 SHA-256；输出 Base64URL 无填充，固定 43 字符；算法标识 `SHA-256`；Hash 比较采用常量时间比较。不得直接对普通格式化 JSON 或未经规范化的传输字节计算 Hash。

**独立 Hash 域：**Object、Event、Chain、Snapshot 使用独立 Hash 域和明确计算范围。域分离前缀：

- `HXX-ASMP-OBJECT-V1`
- `HXX-ASMP-EVENT-V1`
- `HXX-ASMP-CHAIN-V1`
- `HXX-ASMP-SNAPSHOT-V1`

前缀参与 Hash 输入，采用明确字节分隔符 `0x00`。

**Object Hash：**采用受控投影输入，包含规范化标识、算法标识、Integrity 规范版本、Header、Object Version、Payload。Integrity 中的计算结果不进入自身 Hash 输入；Proofs 不进入 Object Hash 输入，避免循环依赖。示意：

```text
ObjectHash = Base64URL(
  SHA256(
    "HXX-ASMP-OBJECT-V1" || 0x00 || JCS(ObjectHashInput)
  )
)
```

上述 `ObjectHashInput` 是计算模型，不要求网络 Envelope 增加同名顶层字段。

**Chain Hash：**与 Object Hash 分离，绑定 Object ID、当前 Object Version、当前 Object Hash、Previous Object Version、Previous Object Hash，以及 Chain Algorithm/Version。Genesis Version 使用明确 Genesis 规则，不允许伪造 Previous Version。示意：

```text
ChainHash = Base64URL(
  SHA256(
    "HXX-ASMP-CHAIN-V1" || 0x00 || JCS(ChainRecord)
  )
)
```

**算法演进：**每个完整性结果明确算法标识和规范版本；`schema_version`、`object_version`、`integrity_version` 独立。历史对象按创建时声明的算法和规范验证；新增算法通过新规范和兼容验证机制引入，不得静默重算并覆盖历史 Hash。

**跨语言一致性测试：**同一逻辑 JSON 的字段顺序、空白、缩进、换行差异不改变 Hash；等价转义按 JCS 得到一致结果；数组顺序变化及语义字段变化应改变 Hash；Proofs 变化不得改变 Object Hash；各语言实现必须通过统一 Valid/Invalid Test Vectors。

## 11.5 当前确认状态与待完成事项

截至 2026-12-03，Wire-06.1、Wire-06.2.1–06.2.7、Wire-06.3.1–06.3.9、Wire-06.4.1–06.4.2 已完成设计确认。Wire-06.4.3 Digital Signature & Proof Architecture 尚未设计确认。

后续工作建议顺序：

1. Wire-06.4.3 Digital Signature & Proof Architecture。
2. 后续 Integrity / Proof / Checkpoint 细节及相关公共 Schema。
3. 八个对象的机器可执行 JSON Schema。
4. 根入口 Schema、Semantic Validation 规则和状态转换矩阵。
5. 跨语言 Conformance Test Vectors（合法对象、非法输入、Hash/Chain/Proof、引用、并发与幂等场景）。

**文档结束。**
