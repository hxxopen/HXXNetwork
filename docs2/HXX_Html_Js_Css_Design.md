# HXX UI 架构与工程设计基线

**文档类型：** 内部架构设计评审稿  
**版本：** 0.1 统一整理稿  
**状态：** 设计基本确认；暂缓实现，仍属内部设计稿，不作为对外规范  
**适用范围：** HXX Network Application 的 UI、页面包及其构建流程  
**依据：** HN-01.16-118 至 HN-01.16-132 已确认决策；HN-UI-009 至 HN-UI-104 基线状态按原始决策记录记载  
**规范语言：** 本稿中的“必须/不得”仅在本稿被确认并转化为正式规范后具规范约束力；“建议/可”表示设计建议。

---

## 1. 摘要

HXX UI 采用标准 HTML、CSS 和基于既有 HXX Script 规范的 TypeScript/JavaScript 技术路线。页面结构、样式、脚本、组件、运行时、资源、安全和构建分别定义职责，通过统一 Application Package、Resource、Compiler/Build 和 UI Profile 机制连接。

架构目标是让 UI 能力可分析、可验证、可移植，并受宿主授权边界约束。V1 优先实现静态页面、受控绑定和动作、Interactive Island、轻量组件及必要的运行时协调能力；不要求同时实现完整前端框架或全部长期能力。

本稿是架构总览，不替代各专题协议、Schema 或 API 规范，也不把未定的实现细节提升为跨实现规则。

## 2. 设计目标与原则

1. **标准优先：** 复用 HTML、CSS、ES Modules 和成熟解析/构建工具，不另造通用标记语言或脚本语言。
2. **静态优先：** 页面结构、入口、路由和资源依赖尽量在构建期确定。
3. **职责分离：** HTML 表达结构和内容；CSS 表达视觉样式；HXX Script 表达交互逻辑。
4. **能力受控：** DOM、宿主系统和资源能力按 Profile、Package 声明与运行时授权边界开放。
5. **单一权威来源：** UI 复用 Application Package、Resource、Compiler、Build 和 Package Security 的既有定义，不重复发明清单或安全机制。
6. **渐进实现：** 长期架构基线与各阶段实际交付分开管理。
7. **跨平台语义一致：** UI 语义和应用可观察行为尽量统一；Renderer 可按平台存在实现差异，但须满足共同规范。

## 3. 架构组成与规范分层

HXX UI 规范体系由统一的 HXX UI Specification 管理，按专题拆分：

| 专题 | 职责 | 复用/边界 |
|---|---|---|
| UI-01 HTML Document | 文档结构、语义、元数据、页面与路由文档约束 | 沿用已确认的 HTML Element/Attribute Profile 与 URL Policy |
| UI-02 CSS Styling | 样式入口、作用域、令牌、主题、布局和 CSS Profile | 不定义脚本行为或运行时权限 |
| UI-03 HXX Script | UI 对脚本的调用和交互边界 | 直接引用 HXX Script、Compiler、Build 规范，不复制语言规则 |
| UI-04 DOM & Component | DOM API、Binding、Action、组件模型及其生命周期接口 | 沿用受控 DOM、hxx- directives、Action Registry、Interactive Island 决策 |
| UI-05 UI Runtime | 应用/页面 UI 生命周期、导航、事件、异步任务和错误协调 | 不拥有 Task 业务状态或宿主权限策略 |
| UI-06 Resource & Security | UI 资源接入、内容安全与宿主能力边界 | 复用 Resource、Application Package、Package Security 和实际运行环境策略 |
| UI-07 UI Build & Packaging | UI 依赖图、Profile 检查、UI 构建输入输出 | 集成 HXX Build；由 Application Packager 组装，不另建打包标准 |

上述专题可以独立成文，但应由统一 Profile 声明机制组合、版本化和验证。不得另建相互冲突的平行 Profile 继承体系。

## 4. 已确认决策与基线状态

### 4.1 继承的既有决策

以下 HN-01.16 决策按既有基线继承，不重新编号或重复确认：

| 决策 | 本设计中的落点 |
|---|---|
| HN-01.16-118 | HTML 元素 Core / Extended / Restricted / Forbidden 分类 |
| HN-01.16-119 | 表格与基础表单属于 Core |
| HN-01.16-120 | SVG、媒体、Dialog、Canvas 受控扩展 |
| HN-01.16-121 | HTML Attribute 白名单与 URL Policy |
| HN-01.16-122 | 禁止内联事件、内联 CSS 和未授权脚本 |
| HN-01.16-123 | 沿用 `hxx-` directives |
| HN-01.16-124 至 126 | Binding 静态可分析；条件为布尔条件；列表使用稳定唯一 Key |
| HN-01.16-127 | Action Registry |
| HN-01.16-128 至 129 | Interactive Island 及其显式接口和事件机制 |
| HN-01.16-130 | 页面、Script、CSS、资源统一入口管理 |
| HN-01.16-131 | Compiler 强制执行规范验证 |
| HN-01.16-132 | UI 语义跨平台统一，Renderer 可有平台差异 |

### 4.2 HN-UI-009 至 HN-UI-104 的记录

原设计文档记载：HN-UI-009 至 HN-UI-104 共 96 项新增决策已纳入 HXX UI Architecture Decision Baseline。本稿按该记录作为已纳入的架构基线进行整理，**不把这 96 项等同于 V1 一次性交付要求**。

发布正式规范前，应确保权威决策登记处保存每项决策的原文、状态、确认日期及变更历史。本稿不替代决策登记，也不擅自修改编号和决策状态。

## 5. 应用结构与统一入口

当前收敛的 UI 入口如下：

| 入口 | 职责 |
|---|---|
| `manifest.json` | Application Package 的权威应用声明；遵循 Package 规范 |
| `routes.json` | 路由声明；如 Package 规范后续将其纳入 Manifest，按正式规范迁移，不允许两处冲突 |
| `ui/index.html` | UI 根文档 |
| `ui/script/index.ts` | 唯一应用级 UI Script 入口 |
| `ui/styles/index.css` | 唯一应用级 CSS 入口 |

示例目录：

```text
application/
├── manifest.json
├── routes.json
├── ui/
│   ├── index.html
│   ├── script/
│   │   ├── index.ts
│   │   └── modules/
│   ├── pages/
│   ├── components/
│   ├── styles/
│   │   ├── index.css
│   │   ├── tokens.css
│   │   ├── base.css
│   │   ├── components.css
│   │   └── pages.css
│   └── assets/
└── tests/ui/
```

`ui/script/index.ts` 和 `ui/styles/index.css` 是唯一应用级加载入口。每个 HTML 页面只在模板规定的统一入口区域引用这两个根文件。其他 CSS 只能由 `ui/styles/index.css` 通过可静态分析的依赖引入；其他脚本模块只能由 `ui/script/index.ts` 通过可静态分析的依赖引入。页面、组件不得自行加载 CSS/JS；动态模块须预声明并可验证。平台专用实现通过明确的平台入口和 Package 声明引入。

## 6. HTML、CSS 与 Script 职责

### 6.1 HTML

HTML 负责页面结构、语义、元数据和静态内容。沿用既有元素/属性分类、URL Policy 与 `hxx-` directives 规则。每个 HTML 页面只允许在文档统一入口区域引用应用根 CSS 与 JS 入口；不得在页面任意位置加载其他 CSS/JS 文件。不得使用内联脚本、内联事件或内联 CSS，也不得以其他资源引用绕过统一入口和 Profile 检查。根入口引用由应用模板/HTML Profile 固定，页面作者不得自行增删或改指向。

HTML 文档编码、文档声明、语言元数据、无障碍要求、自定义元素和路由文档细则由 UI-01 规范固定。不得在本总览中另设与既有 Profile 冲突的元素分类。

### 6.2 CSS

CSS 使用标准 CSS，由 `ui/styles/index.css` 组织。样式按令牌、基础、组件和页面职责拆分；CSS 导入、`url()` 资源、作用域和 Profile 能力必须能被构建系统检查。未经授权的远程样式/资源及无法分析的加载不得绕开资源策略。

Design Tokens、主题模式、Cascade Layers、作用域方案、响应式要求、动效与减少动态效果偏好由 UI-02 及对应 Profile 规定。CSS Modules、Shadow DOM 等属于可选能力，只有 Profile 明确支持时方可依赖。

### 6.3 HXX Script

UI Script 文件统一置于 `ui/script/`，采用唯一入口 `ui/script/index.ts`，并复用既有 HXX Script 语言、类型、模块、Compiler 和 Build 规范。UI 交互通过受控 DOM/UI API、Binding、Action Registry 和组件接口完成。不得在本 UI 总览中重新定义脚本语法、类型规则或独立的动态执行模型。

禁止无法静态分析的依赖隐藏方式。动态模块必须预声明、受 Profile 约束并由构建器验证。第三方框架不是 Runtime 的硬依赖；框架兼容需由独立 Profile 明确支持范围和验证要求。

## 7. DOM、组件与 Interactive Island

标准 DOM 是 UI 文档模型。应用只能通过 HXX DOM Profile 授权的能力操作文档；静态 DOM 是默认形式。页面结构、组件和 Island 默认采用静态内容。确需动态生成内容时，必须在对应页面、组件或 Island 中显式声明，并由 DOM Profile 与构建期检查验证；未声明的动态内容生成不允许。运行时更新通过受控 UI API 执行。

架构采用轻量 HXX UI Component API，不要求 V1 自研 Virtual DOM、响应式引擎或模板编译器。组件的属性、状态、事件、注册、生命周期和销毁清理规则由 UI-04 定义。组件销毁时须释放其监听、任务、订阅和资源。

Interactive Island 是页面中的交互激活单元，不等同于普通组件。它沿用 HN-01.16-128、129 的声明和接口决策，并由 UI Runtime 协调其激活、暂停和销毁；Island 可以由组件构成。

## 8. UI Runtime 与状态生命周期

HXX UI Runtime 负责协调应用和页面 UI 生命周期、路由导航、UI 事件、异步任务、主题和 UI 错误处理。V1 可采用一个协调器并保持内部模块化。

建议状态范围包括组件、页面、应用和 Runtime 管理状态；状态权威及共享边界由 UI-05 明确。页面销毁须清理页面拥有的组件、Island、事件订阅与异步任务。缓存页面属于受控优化，须有容量/淘汰规则，不得造成资源无限增长。

Runtime 不取代宿主安全层，也不自行发明文件、网络或系统存储权限。Worker 等异步执行能力按标准技术和宿主授权策略使用，并纳入生命周期管理。

## 9. 资源与安全边界

UI 资源属于 Application Resource 管理体系。UI 构建可以生成依赖索引和元数据，但权威资源声明、寻址、完整性和包签名规则复用既有 Application Package、HXX Resource 与 Package Security 规范。

- 资源引用采用包内逻辑路径或正式规范定义的标识；路径规范化并防止越界访问。
- 未声明的远程资源默认拒绝；例外须由 Profile/Package 策略明确授权。
- 不可信数据不得直接作为可执行 HTML 注入；富文本通过受控 Sanitizer 处理。
- iframe、原生宿主 API、文件、网络和存储能力均受 Profile、Package 声明及宿主授权控制。
- 内容安全策略只能在实际执行环境确实实施时作为防御措施；配置文本本身不构成安全保证。
- 内容 Hash 用于完整性校验；数字签名用于验证发布者/来源；信任策略决定是否接受，两者不得混为一谈。

## 10. 构建、验证与打包

UI 构建集成 HXX Build System，使用既有 HXX Compiler 编译 HXX Script，并由 Application Packager 组装应用包。UI 构建负责自身输入的解析、依赖分析和 UI Profile 检查，不替代通用编译器、构建系统或包规范。

构建至少应能验证：

- HTML 元素、属性、指令、路由与资源引用符合声明的 Profile；每个 HTML 页面只在规定位置引用两个根入口；
- 禁止的内联脚本、内联样式、内联事件和未授权加载不存在；
- CSS 导入及资源引用、Script 模块依赖可追踪；
- 动态模块声明与目标一致且可验证；
- UI、Resource、Security Profile 组合满足兼容约束；
- 产物元数据和资源依赖信息符合既有包规范。

发现规范违规时，发布构建必须失败。开发诊断、Source Map、代码拆分、Tree Shaking、缓存、可复现构建和测试集成的具体级别由 UI-07 与 HXX Build 规范规定。

## 11. 分阶段实施边界

架构决策确定长期边界，不表示全部功能同时交付。建议按依赖分阶段：

### V1 基础

- 标准 HTML/CSS 与统一入口；
- 既有元素/属性和 DOM Profile 校验；
- 静态依赖分析及构建期拒绝违规资源加载；
- HXX `ui/script/index.ts` 入口、基础 Binding、Action Registry 与 Interactive Island 支持；
- 轻量组件与必要的 UI Runtime 生命周期管理；
- Application Resource 与 Package 机制集成。

### 后续能力

在对应规范和 Profile 定义并具备实现/验证条件后，再逐步增加：第三方框架兼容、CSS Modules、Shadow DOM、复杂状态管理、热更新、高级代码拆分和缓存、视觉回归测试及更丰富的嵌入内容能力。

具体阶段顺序、交付物和验收条件由工程实施计划管理；本设计稿不单独承诺发布日期或性能指标。

## 12. V1 明确不要求

- 不强制依赖 React、Vue、Angular 或其他大型 UI 框架；
- 不要求自研 Virtual DOM、通用响应式引擎或完整前端编译器；
- 不要求每个应用自行实现路由器、资源管理器或权限系统；
- 不把 UI Runtime 当作文件、网络、支付或宿主系统权限的授予方；
- 不因架构基线列出某项能力，就推断其已实现或已通过互操作验证。

## 13. 规范发布与一致性

本稿确认后，仍需把各专题的可互操作要求落入对应正式规范、Schema、Profile 和可执行 conformance 向量。对外发布前应检查术语、版本、依赖规范、状态标记和示例的一致性。

若本稿与已确认 Decision Baseline 或对应领域正式规范冲突，以已确认决策及其指定的正式规范为准；冲突须记录并修订本稿，不能由实现者自行选择解释。

## 14. 待确认事项

请评审以下整体收敛是否符合预期：

1. 是否接受本稿将 `manifest.json`、`routes.json`、`ui/index.html`、`ui/script/index.ts`、`ui/styles/index.css` 作为当前统一入口约定；
2. 是否接受 HN-UI-009 至 HN-UI-104 按原决策登记视为已纳入架构基线，同时不代表 V1 全部实现；
3. 是否接受本稿作为七个 UI 专题的总览设计，专题规范后续分别细化；`ui/script/` 为脚本目录，HTML 只引用 CSS/JS 两个根入口，CSS 与 Script 的内部依赖分别只从 `index.css`、`index.ts` 引入；
4. V1 与后续能力的划分是否符合项目实施节奏。

---

**文档状态：** 设计基本确认，暂缓实现；专题规范及实现计划另行安排。  
**维护说明：** 本稿整合原始设计材料，不新增决策编号；任何实质性架构变化应回到 Decision Baseline 记录。





