# HXX Agent Network --- ASMP Wire Specification v0.1（已确认基线）

**状态：** Wire-01 至 Wire-05 已完成设计确认；Wire-06 正在进行\
**整理日期：** 2026-11-26\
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

## 8. Wire-06 Schema Package Architecture（已确认部分）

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

### 8.2 公共头部

Wire-06.2.1 已确认公共头部字段：

-   `protocol`
-   `object_type`
-   `schema_version`
-   `object_id`
-   `created_at`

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
