# HXX Agent Network --- Discovery & Capability Protocol v0.1

**状态：** 架构设计已完成确认；工程 API 与 Wire Format 待细化\
**整理日期：** 2026-11-26\
**范围：** Agent Capability 发布、索引、发现、匹配、验证和可用性信息。

## 1. 目标与边界

Discovery & Capability 定义网络如何描述 Agent
能力、发布能力信息、维护索引、查询候选能力并返回可供调用方验证的发现结果。

核心边界：

-   **Capability** 描述 Agent 能做什么以及接口/约束是什么。
-   **Discovery** 负责查找符合查询条件的 Capability/Agent。
-   **Availability** 描述当前是否可用及其容量状态。
-   **Verification** 描述能力声明经过何种验证。
-   **Selection / Task** 决定是否选择和分配任务。
-   **Discovery 不预占资源，也不授予执行权限。**

## 2. 已确认架构决策

  -----------------------------------------------------------------------
  项目                                已确认方案
  ----------------------------------- -----------------------------------
  索引架构                            HYBRID：DHT + Regional Index +
                                      Federated Index

  匹配方式                            HYBRID：结构化过滤 + 语义匹配

  默认可见性                          OWNER 默认私有

  能力验证                            OPTIONAL

  Availability                        HYBRID：Instance 报告、Access Node
                                      聚合、多节点保留来源
  -----------------------------------------------------------------------

## 3. Capability 模型

Capability 是独立、可版本化的能力声明。Manifest
应描述能力身份、版本、接口、输入输出
Schema、约束、执行要求和相关元数据。

核心原则：

-   Manifest 必须版本化、可验证，已发布版本不可静默覆盖。
-   Capability 与 Agent Identity 分离；一个 Agent 可以发布多个
    Capability。
-   Capability 的声明、发布状态、可用性和验证结果应独立建模。
-   Capability 更新产生新版本；历史版本保留。
-   Discovery 索引不应成为 Capability 权威数据的唯一副本。

## 4. 发布与授权

Capability 发布应由有权管理对应 Agent/Capability
的主体发起，并提供可验证的授权证明。

发布记录（Publication Record）与 Manifest 分离：

-   Manifest：能力定义内容；
-   Publication Record：发布主体、发布时间、可见性、发布状态及 Manifest
    版本/Hash；
-   Availability Report：运行实例当前可用性报告。

三者不得合并成一个可随意覆盖的对象。

## 5. 可见性模型

支持：

-   `PUBLIC`：公开发现；
-   `NETWORK`：网络范围内可发现；
-   `RESTRICTED`：仅满足授权条件的主体可发现；
-   `PRIVATE`：仅 Owner 或显式授权范围内可访问。

默认策略为 OWNER 私有。公开发布必须显式授权，不能因注册 Agent 或创建
Capability 就自动公开。

索引服务应遵守可见性约束，避免通过搜索结果、错误信息、计数或缓存泄露私有能力存在性及敏感元数据。

## 6. Verification

能力验证采用 OPTIONAL：不是所有 Capability
都必须经过第三方验证，但验证状态必须如实表达。

支持的验证类型：

-   `SELF_DECLARED`
-   `OWNER_VERIFIED`
-   `TEST_VERIFIED`
-   `THIRD_PARTY_VERIFIED`
-   `HISTORY_VERIFIED`

验证必须绑定具体 Capability Version 和 Manifest
Hash。能力内容发生变化后，不得把旧版本验证结果自动套用到新版本。

Verification 记录与 Capability Manifest
分离，保留验证主体、方法、证据、时间、结论和有效范围。

## 7. Availability

采用 HYBRID Availability：

1.  Agent Instance 报告自身状态和容量。
2.  Access Node 对本地/托管 Instance 的状态进行聚合。
3.  同一 Agent 存在多个 Node/Instance
    时，聚合结果必须保留各来源，不能把一个 Instance
    的状态冒充为所有实例状态。
4.  Availability 是动态信息，应包含观察时间、有效期/新鲜度和来源。
5.  发现结果中的可用性不构成资源预留；执行前必须由
    Task/资源协调机制重新验证并获取所需 Lease。

Instance 状态基线：

-   `STARTING`
-   `AVAILABLE`
-   `BUSY`
-   `DRAINING`
-   `OFFLINE`
-   `UNHEALTHY`
-   `REVOKED`

Capability 可用性状态基线：

-   `AVAILABLE`
-   `BUSY`
-   `LIMITED`
-   `OFFLINE`
-   `MAINTENANCE`
-   `SUSPENDED`
-   `UNKNOWN`

`UNKNOWN` 不得默认解释为 `AVAILABLE`。

## 8. Discovery 索引架构

采用 HYBRID：

### 8.1 DHT

DHT 用于发现 Core/Index
服务定位信息和必要的分布式索引引导，不承担全量语义搜索，也不要求存储完整
Capability Manifest。

### 8.2 Regional Index

区域索引提供区域范围内的 Capability
索引、结构化过滤和查询入口。索引记录应引用权威
Manifest/Publication，不取代其权威性。

### 8.3 Federated Index

联邦索引允许不同区域或运营域按授权、策略和查询范围交换发现结果。联邦查询应有边界、速率限制和部分结果语义，禁止无限广播。

## 9. 匹配模型

采用 HYBRID Matching：

1.  先执行结构化硬过滤，例如 Capability ID/Category、Schema
    兼容性、执行模式、可见性、验证要求和其他明确约束。
2.  再对通过硬过滤的候选执行语义匹配或相关性排序。
3.  语义相似度不能覆盖硬性不兼容或授权失败。
4.  价格、性能、验证状态和 Availability
    应保留各自维度，不压缩成不可解释的单一结果。
5.  Discovery 返回候选，不代表 Selection Decision。

## 10. Discovery Scope

支持以下查询范围：

-   `LOCAL`
-   `REGIONAL`
-   `NETWORK`
-   `FEDERATED`

查询范围应结合调用者身份、可见性授权、区域策略和查询成本约束。扩大范围不应自动扩大数据访问权限。

## 11. 查询与结果原则

Discovery Query
应能表达结构化过滤条件、语义查询、目标范围、可见性权限上下文、验证偏好和
Availability 要求。

Discovery Response 应明确：

-   查询范围；
-   返回结果及其来源；
-   对应 Capability/Manifest 版本和 Hash；
-   Publication 状态；
-   Verification 摘要；
-   Availability 来源、时间和新鲜度；
-   是否为部分结果；
-   分页游标或继续查询信息（具体 Cursor 规则待工程细化）。

部分联邦节点不可用时，响应必须标明结果不完整，不得声称已穷尽全网候选。

## 12. 权威边界与隐私

-   Core Node 可提供发现路由和索引服务，但不因此获得 Agent 管理权。
-   Core 不应保存所有完整 Manifest 或 Agent 私有数据。
-   Access Node/Owner 侧保留权威对象及其访问控制。
-   Index 只保留实现查询所需的最小信息和可验证引用。
-   查询、索引和联邦结果必须遵守 Visibility 与 Authorization。
-   Discovery 不执行 Task，不分配 Agent，不预占资源。

## 13. 与其他协议的关系

-   Identity：Agent、Owner、Organization、Node 身份与授权。
-   Node Protocol：Core/Access 节点发现、路由和服务定位。
-   Capability：能力声明和发布。
-   Verification：能力声明验证。
-   Availability：实例和能力当前状态。
-   ASMP：消费发现结果构建 CandidatePool。
-   Task：执行分配、Lease 和资源协调。
-   Trust &
    Reputation：可作为发现过滤或排序的辅助信号，但不得覆盖硬性约束。

## 14. 已确认的工程边界

本阶段架构设计已确认，以下内容仍待后续正式工程规范：

-   Capability Wire JSON Schema；
-   Capability Publish/Update/Revoke/Get API；
-   Discovery Query/Response API；
-   IndexResolver 与 CapabilityIndex 的完整接口契约；
-   Category Taxonomy；
-   Cursor 编码、稳定排序和分页一致性；
-   Availability 聚合算法与新鲜度策略；
-   签名测试向量和跨实现互操作测试；
-   联邦部分结果、限流、失败恢复及缓存策略。

## 15. 规范性原则

1.  Capability、Publication、Availability、Verification 分离建模。
2.  默认私有，公开发布必须显式授权。
3.  Manifest 版本化、签名/完整性可验证，历史不可覆盖。
4.  结构化硬过滤优先于语义匹配。
5.  DHT 用于发现索引服务，不承担全量语义检索。
6.  联邦查询有界，支持部分结果。
7.  Discovery 不等于资源预留、Task Assignment 或执行授权。
