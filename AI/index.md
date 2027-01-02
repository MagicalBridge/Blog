## The AI Series

用于存放 AI 应用开发相关的系统学习笔记与实践记录。

---

### 推荐阅读路线（小白友好）

> 原则：**先懂底层概念 → 再看组合应用 → 先手写理解原理 → 最后学协议与框架**。每篇都以前一篇为铺垫，避免读到一半卡在陌生名词上。

#### 第零阶段：全局地图与前置底座（先看清全貌）

1. [Foundation · 01.一文看懂AI发展脉络：从规则时代到Agent时代](./Foundation/01.一文看懂AI发展脉络：从规则时代到Agent时代.md)
   > 站在宏观视角串起 70 年演进，搞清机器学习、深度学习、Transformer、LLM、RAG、Agent 各自的位置与关系。

#### 第一阶段：数据与知识增强（让模型“知道私有知识”）

2. [VectorDB · 01.一文看懂向量数据库：核心原理与常见选型](./VectorDB/01.一文看懂向量数据库：核心原理与常见选型.md)
   > 先理解“向量”和“语义相似度检索”，后面学 RAG 和 Agent 记忆都会用到它。
3. [RAG · 01.一文看懂RAG：核心原理与工作流程](./RAG/01.一文看懂RAG：核心原理与工作流程.md)
   > 把向量数据库真正用起来，解决大模型“不知道最新/私有资料”的问题。

#### 第二阶段：工具、记忆与智能体（让模型“能动手、能闭环”）

4. [Agent · 01.一文看懂Tools（工具调用）：给大模型装上“手和脚”](./Agent/01.一文看懂Tools（工具调用）：给大模型装上“手和脚”.md)
   > 搞清 Tool Calling 核心机制：模型只输出结构化指令，宿主程序负责真正执行。
5. [Agent · 02.一文看懂KV库、关系库与向量数据库：Agent存储与记忆设计指南](./Agent/02.一文看懂KV库、关系库与向量数据库：Agent存储与记忆设计指南.md)
   > 衔接第一阶段的向量库，横向对比 KV 库与关系库，搭建 Agent 分层记忆底座。
6. [Agent · 03.一文看懂Agent（上）：核心原理与工作流程](./Agent/03.一文看懂Agent（上）：核心原理与工作流程.md)
   > 把前面学过的 RAG、Tools、记忆装进一张大图，建立 Agent 四大件的心智模型。
7. [Agent · 04.一文看懂Agent（下）：从单次工具调用到自主闭环（含极简实现）](./Agent/04.一文看懂Agent（下）：从单次工具调用到自主闭环（含极简实现）.md)
   > 用 60 行极简 Python 代码跑通 Agent 循环，补齐架构模式与生产工程护栏。

#### 第三阶段：协议与工程框架（把能力“标准化、工程化”）

8. [MCP · 01.MCP学习笔记](./MCP/01.MCP学习笔记.md) *（大纲待补全）*
   > 看懂 Tools 之后再学 MCP，就能秒懂为什么需要统一的“工具接入 USB 接口”。
9. [Skills · 01.一文看懂Agent Skills：给AI装上可复用的“工作手册”](./Skills/01.一文看懂Agent%20Skills：给AI装上可复用的“工作手册”.md)
   > 学会用 `SKILL.md` 和渐进式披露，把团队 SOP、模板与脚本沉淀成按需加载的技能模块。
10. [LangChain · 01.一文看懂LCEL：小白也能轻松理解的LangChain表达式语言](./LangChain/01.一文看懂LCEL：小白也能轻松理解的LangChain表达式语言.md)
    > 理解原生原理后，再学习用框架把 Prompt、模型和工具串成工程化流水线。

---

### 待补齐的知识拼图（系统化路线图）

- [ ] **第零阶段补充（LLM 使用基础）**：Token、上下文窗口、Temperature、Prompt 工程、结构化输出（JSON）
- [ ] **RAG 进阶**：文本切分（Chunking）策略、混合检索（BM25 + 向量）、Rerank 与效果评估
- [ ] **MCP 完整篇**：补全 `MCP/01.MCP学习笔记.md`，增加一个最小 MCP Server 实战
- [ ] **Agent 进阶**：分层记忆系统实战、评测基准与防投毒安全实践、LangGraph / Multi-Agent

---

### 专题目录

- `Foundation/`：AI 发展脉络、LLM 基础概念等宏观与入门底座笔记
- `VectorDB/`：向量数据库（Vector Database）相关学习笔记
- `RAG/`：Retrieval-Augmented Generation（检索增强生成）相关学习笔记
- `Agent/`：AI Agent（智能体）、Tools 与记忆存储相关学习笔记
- `MCP/`：Model Context Protocol（模型上下文协议）相关学习笔记
- `Skills/`：Agent Skills（智能体技能）规范、设计与实践笔记
- `LangChain/`：LangChain / LCEL 等应用开发框架学习笔记
