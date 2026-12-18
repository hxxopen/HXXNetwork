# HXX Network 协议标准

此目录是计划纳入代码仓库的**公开文档区**。按规范治理、领域 Profile、工程制品和背景资料分类。公开目录不代表其中每个文件都是已冻结规范；请先看状态标签。

## 分类

- [`10-governance/`](10-governance/)：标准总纲、术语、规范用语、版本治理与发布规则。
- [`20-profiles/`](20-profiles/)：Identity、Node、Communication、Discovery、ASMP、Task、商业等领域协议。当前多数是已确认设计基线或工程草案，需按文件状态使用。
- [`30-engineering/`](30-engineering/)：机器可读 Schema、测试向量、符合性要求、离线工具及校验和。
- [`40-background/`](40-background/)：非规范性架构背景、评审记录、未批准提案与限制说明；供评审追溯，不得当作强制要求。

## 推荐阅读

1. [HXX Network Protocol Standards v0.1.0](10-governance/HXX_Network_Protocol_Standards_v0.1.0.md)
2. 按实现模块阅读 `20-profiles/` 对应协议，并检查文件头部的状态、范围和 Deferred Decisions。
3. 若实现 Common Wire，阅读 [`30-engineering/common-wire-v1.0/v1.0/`](30-engineering/common-wire-v1.0/v1.0/) 中规范、Schema、向量、工具和 README。
4. 评审时参阅 `40-background/`，不要把提案或测试报告当成规范性文本。

## 状态约定

- **Published**：已批准的不可变规范版本，具备规范条文、Schema/语义规则、错误与重试语义及一致性测试。
- **Public Review Draft**：公开征求意见，可供实验实现，仍可能变更，不承诺完整互操作。
- **Design Baseline**：确认的架构/业务决策，未必具有可执行 Wire/API 契约。
- **Proposal**：待批准建议，不具约束力。
- **Background / Report**：背景或验证证据，不独立产生规范要求。

## 仓库边界建议

- `src/` 放实现代码；`docs/` 放仅供公开的规范、工程制品和背景材料。
- 未公开的设计讨论、内部备注、密钥/凭据、客户数据和私人评审不进入此目录。
- 若 `docs/` 发布在公共仓库，则此处所有内容默认公开。删除 Git 文件不能保证清除历史提交；敏感信息应从未进入仓库。
- 本目录当前是一份公开评审材料集合，不是“全套已发布标准”。仅当模块进入 Published 状态后，才对该模块声明规范符合性。

## 反馈与变更

请通过仓库 Issue/PR 提交问题。规范变更需描述动机、兼容影响、迁移方案、安全影响和测试变化。版本化发布文件不原地改变语义；更新时新增版本并记录变更。
