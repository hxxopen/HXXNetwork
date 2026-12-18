# HXX Network 仓库布局与实现规划

## 1. 仓库职责

- `docs/`：唯一受维护的公开标准、工程制品和必要背景。
- `src/`：Go 源码工作区。
- `docs2/`：去重后的历史草稿和决策来源，仅用于追溯，不作为公开规范入口。
- `docs3/`：保留的早期评审索引；不放置标准正文或工程包副本。

提交前应确认 `docs/` 中无内部评审、客户资料、凭据或密钥。若计划公开仓库，整个 `docs/` 与 Git 历史都按公开内容处理。

## 2. 源码拓扑

首期采用 Go 模块化单体。逻辑模块按领域分界，先由一个 Node 可执行程序组合运行；只有出现独立部署、伸缩、隔离或团队所有权需求时，再拆成多个可执行程序/服务。不要把每个逻辑包默认变成微服务。

```text
src/
  go.mod
  cmd/hxxnode/          # 节点入口
  internal/app/         # 装配根与生命周期
  internal/platform/    # 配置、传输、存储、消息、日志等适配
  internal/modules/     # Identity、Node、Discovery、ASMP、Task、Trading、Runtime
  pkg/commonwire/v1/    # 可复用的公共线协议类型
  api/openapi/          # HTTP 等传输绑定描述
  build/                # 构建脚本
  deploy/                # 容器及本地部署配置
```

## 3. 依赖与数据边界

- 每个领域模块拥有自己的状态和写入 API；其他模块不得直接访问其内部存储结构。
- 跨模块调用使用明确接口、请求/事件契约和版本。
- 身份、授权、平台和关联信息通过显式 Execution Context 传递。
- 支付、退款、选择 Finalize 等副作用须按对应 Profile 实现幂等、原子边界和对账恢复。
- 协议 Schema 的唯一来源在 `docs/`；生成代码必须可重复生成并注明来源版本。
- `pkg/` 只放有明确跨模块复用价值的稳定公共 API；领域实现留在 `internal/`。

## 4. 推荐实施顺序

1. Common Wire 编解码、结构/语义验证和一致性向量。
2. Node 配置、身份接入、传输绑定、健康与就绪状态。
3. Identity 与授权接口，以及审计/撤销边界。
4. Capability 发布/发现和 ASMP 选择流程。
5. Task 执行、Runtime 接入和结果交付。
6. Trading、Ledger、Payment、Risk、Settlement 与 Dispute；开始资金流程前先固化金额守恒、幂等和对账不变量。

这是依赖顺序建议，不代表所有域都必须进入首个可运行节点。

## 5. 可执行程序命名

节点入口目录使用 `cmd/hxxnode`，命令名不带连字符。未来新增独立产品时采用 `cmd/<短而稳定的命令名>`，共享代码通过模块 API 依赖。
