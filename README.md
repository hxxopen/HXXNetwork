# HXX Network

HXX Network 是面向开放 Agent 网络与应用生态的协议和基础设施项目。项目致力于让不同主体运营的 Browser、Gateway、Node、Agent、Capability Provider 与 Runtime 能够依据公开协议协作。

本仓库同时维护协议设计文档和工程实现。协议定义跨实现可观察的消息、对象、状态、安全、版本及符合性要求；具体产品、编程语言、数据库和部署拓扑由实现方根据规范选择。

> 当前仓库仍处于早期设计与工程实现阶段。文档成熟度因模块而异；公开评审草案、设计基线和提案不代表已发布标准，也不意味着对应能力已经实现或通过生产互操作认证。使用前请查看具体文档中的状态说明。

## 核心组成

- **Browser**：用户侧应用与交互环境。
- **Gateway**：业务 API 和工作流服务。
- **Node**：网络服务节点及其基础设施能力。
- **Agent / Capability Provider**：执行任务或提供可发现、可调用的能力。
- **Runtime**：应用、模块和 Provider 的受控执行环境。
- **协议体系**：Common Wire、身份、节点、通信、发现、ASMP、Task、信任、交易、支付、风险、结算与争议等标准模块。

这些名称描述架构角色，不要求各自对应独立进程或特定部署拓扑。

## 仓库目录

```text
HXXNetwork/
├── README.md                   # 仓库入口
├── docs/                       # 面向公开评审和实现者的标准文档
│   ├── cn-ZH/                  # 简体中文主版本，含中英混排内容
│   └── en/                     # 英文文档入口，后续逐步补齐
├── docs2/                      # 内部工程计划、历史来源与设计材料
└── src/                        # 源码与工程工具
    ├── cmd/hxxnode/            # 节点程序入口
    ├── internal/               # 应用内部实现
    ├── pkg/commonwire/v1/      # Common Wire Go 实现
    └── tools/                  # 规范资源同步等开发工具
```

公开文档从 [`docs/README.md`](docs/README.md) 开始。简体中文标准目录、分类和状态说明见 [`docs/cn-ZH/README.md`](docs/cn-ZH/README.md)。`docs2/` 用于内部工程和设计工作，不应视为已发布标准入口。

## 当前实现

源码当前以 Go 为主，模块定义在 [`src/go.mod`](src/go.mod)。已建立 `hxxnode` 的基础程序骨架，并开始实现 Common Wire v1 的信封解码、语义校验和本地 Schema 注册能力。

Common Wire 工程包位于 [`docs/cn-ZH/30-engineering/common-wire-v1.0/v1.0/README.md`](docs/cn-ZH/30-engineering/common-wire-v1.0/v1.0/README.md)。该包当前用于工程评审与实现验证，不能据此宣称生产互操作认证。UI 的 HTML/CSS/Script 设计暂留在内部设计稿中，尚未进入实现阶段。

## 本地验证

在仓库根目录执行 Go 检查：

```powershell
cd src
go test ./...
go vet ./...
```

在 Common Wire v1.0 工程包目录运行公开 conformance 和密码学向量：

```powershell
cd docs/cn-ZH/30-engineering/common-wire-v1.0/v1.0
python tools/run_conformance.py
python tools/run_crypto_vectors.py
```

密码学向量中的域分离与 Envelope 签名格式仍有提案性质；测试向量用于验证指定实现，不会单独批准相关规则。工具依赖和可选验证器要求见 Common Wire 工程包 README。

## 参与与变更

协议和源码仍在持续演进。提交实现前，请先阅读对应模块的状态、规范版本和适用 Profile；不要将提案或实现细节描述成跨实现的规范要求。涉及外部可观察行为、安全边界、兼容性或资金副作用的变更，应先补充决策记录、规范约束和可执行测试材料。
