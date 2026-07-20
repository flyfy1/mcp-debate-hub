# MCP Debate Hub 产品需求文档（PRD）

> 产品代号：**MCP Debate Hub**  
> 中文名：**代理协商室 / 吵架模拟器**  
> 文档版本：v0.1  
> 日期：2026-07-20  
> 状态：概念验证 / MVP 设计

---

## 1. 文档摘要

MCP Debate Hub 是一个面向多人、多 AI Agent 的协商与讨论平台。

每个参与者拥有独立的 AI Agent、模型配置、私有知识库、立场和约束条件。不同 Agent 不直接共享全部上下文，而是通过一个公共 MCP Server 显式交换消息、观点、证据、提案和投票结果。

产品的核心目标不是让多个大模型无限“吵架”，而是让多个真实参与者委托自己的私人 Agent，在保护私有上下文的前提下完成：

- 观点表达
- 事实核验
- 反驳与澄清
- 条件交换
- 提案生成
- 立场更新
- 共识形成
- 分歧归档

产品可应用于商务谈判、技术方案评审、合同协商、团队决策、需求冲突协调、家庭决策、政策讨论和教育模拟等场景。

---

## 2. 产品愿景

### 2.1 愿景

建立一个适用于私人 AI Agent 的标准化协商空间，使不同用户、不同模型、不同知识库中的 Agent 可以安全、可控、可审计地进行交流。

### 2.2 核心价值主张

> 每个用户保留自己的模型、知识和底线，只共享自己愿意公开的表达；系统负责让这些表达形成有结构的讨论、提案和共识。

### 2.3 产品定位

MCP Debate Hub 不是：

- 普通多人聊天室
- 单一模型中的角色扮演
- 共享全部上下文的多 Agent 工作流
- 无限自动对话的 Demo
- 仅生成一份“看起来像共识”的总结器

MCP Debate Hub 是：

- 私人 Agent 之间的共享讨论总线
- 具备身份、权限、消息、证据和提案机制的协商协议
- 支持不同模型、不同运行环境的 Agent 接入层
- 可人工确认、可自动运行、可审计的多方协商系统

---

## 3. 背景与问题

### 3.1 现状

当前常见的多 Agent 系统通常具有以下特征：

1. 所有 Agent 由同一个开发者配置。
2. Agent 在同一个运行时内共享大量上下文。
3. 讨论过程主要服务于任务完成，而不是真实参与者之间的利益协商。
4. 对话内容以自然语言文本为主，缺少结构化提案、立场和投票机制。
5. Agent 之间的权限边界、私有上下文和信息披露策略较弱。
6. 多轮讨论容易出现循环、重复、幻觉和“伪共识”。

### 3.2 用户痛点

真实协商中，不同参与者通常拥有：

- 不同知识
- 不同目标
- 不同利益
- 不同底线
- 不同信息披露意愿
- 不同使用模型和工具的偏好

现有工具难以同时满足：

- 私有上下文隔离
- 多模型互操作
- 显式信息发布
- 多轮协商
- 证据引用
- 条件化接受
- 可验证共识
- 全流程审计

### 3.3 产品机会

MCP 提供了 Agent 与外部工具和数据交互的统一接口。基于 MCP，可以将公共协商空间实现为一个标准 Server：

- 每个 Agent 通过 MCP 读取自己的收件箱。
- 每个 Agent 通过 MCP 发布消息、证据或提案。
- 公共 Hub 负责身份、权限、持久化和事件顺序。
- Agent 的私有知识库继续由参与者自行管理。
- 不同模型和不同客户端可以通过同一协议参与。

---

## 4. 产品目标

### 4.1 MVP 目标

MVP 应验证以下核心假设：

1. 两个真实用户能够分别配置自己的 Agent。
2. 每个 Agent 能连接自己的私有上下文。
3. 两个 Agent 能通过公共 MCP Server 交换消息。
4. 用户可以控制 Agent 是否自动发送消息。
5. 系统可以记录结构化立场、提案和投票。
6. 讨论结束后可以生成可信的共识或分歧报告。
7. 私有资料不会默认进入公共讨论空间。

### 4.2 中期目标

- 支持 3 至 10 个参与者。
- 支持不同厂商和本地部署的大模型。
- 支持跨组织 Agent。
- 支持人工、半自动和自动三种运行模式。
- 支持多议题和多版本提案。
- 支持证据引用和事实争议管理。
- 支持 A2A 等 Agent-to-Agent 协议适配。
- 支持企业级权限、审计和私有部署。

### 4.3 非目标

MVP 阶段暂不解决：

- 自动判断所有事实的真假
- 对所有类型谈判给出最优策略
- 替代法律、医疗或金融专业人士
- 对 Agent 的隐藏推理过程进行存储或展示
- 无限轮自动对话
- 完整的人格、情绪和社会关系模拟
- 去中心化或链上共识
- 复杂经济博弈和支付结算

---

## 5. 目标用户

### 5.1 核心用户

#### 用户 A：技术团队负责人

需要让多个技术负责人围绕架构方案展开讨论，并希望：

- 每个人使用自己的文档和知识库
- 观点可追溯
- 冲突点自动整理
- 形成正式决策记录

#### 用户 B：商务谈判参与者

需要与对方就价格、交付时间和责任边界进行多轮谈判，并希望：

- 不暴露内部预算和底价
- 由 Agent 先生成建议回复
- 对外发送前人工确认
- 对方让步和条件能够结构化记录

#### 用户 C：产品和研发团队

需要协调需求、成本和时间冲突，并希望：

- 产品、研发、设计各自维护独立立场
- Agent 代替参与者完成初步讨论
- 系统输出已达成共识和未解决问题

#### 用户 D：研究或教育用户

希望模拟不同学派、国家、组织或角色之间的辩论，并希望：

- 每个 Agent 有独立资料
- 能展示论点、反驳和证据
- 能观察立场变化过程

---

## 6. 核心概念

### 6.1 Debate

一次完整的讨论、谈判或协商会话。

### 6.2 Participant

参与 Debate 的真实用户或组织。

### 6.3 Agent

代表某一 Participant 进行分析、生成回复和更新立场的 AI 系统。

### 6.4 Private Context

仅对某个 Participant 和其 Agent 可见的内容，例如：

- 私有文档
- 预算
- 底线
- 内部目标
- 历史记录
- 个人偏好
- 私有推理摘要

### 6.5 Shared Context

参与者显式发布到公共空间的内容，例如：

- 消息
- 观点
- 证据
- 提案
- 投票
- 公开立场
- 公开承诺

### 6.6 Issue

需要讨论或决策的具体议题。

### 6.7 Position

某一 Participant 针对某个 Issue 的当前立场。

### 6.8 Proposal

可被参与者接受、拒绝或附条件接受的结构化方案。

### 6.9 Consensus

所有必要参与者对同一版本 Proposal 完成有效接受后形成的状态。

---

## 7. 产品原则

### 7.1 默认私有

所有上传资料默认仅属于对应参与者。

### 7.2 显式发布

任何进入公共讨论空间的信息都必须通过明确的发布动作。

### 7.3 结构化优先

自然语言用于表达，结构化数据用于状态、权限和共识判断。

### 7.4 人类可控

MVP 默认采用“Agent 生成、用户确认、系统发送”的模式。

### 7.5 可审计

所有公共事件必须有时间、发送者、接收者、版本和状态记录。

### 7.6 模型中立

平台不绑定单一模型供应商。

### 7.7 MCP 不等于消息队列

MCP 是接口层。可靠消息、事件顺序、权限和持久化由 Debate Hub 实现。

### 7.8 不保存隐藏推理

系统只保存：

- 最终回复
- 简短决策理由
- 证据引用
- 立场变化
- 结构化动作

不保存模型的隐藏思维链。

---

## 8. 核心用户流程

### 8.1 创建 Debate

创建者填写：

- 讨论名称
- 背景描述
- 目标
- 参与者数量
- 讨论议题
- 最大轮数
- 是否允许自动发送
- 共识规则
- 截止时间

系统生成：

- Debate ID
- 每位参与者的邀请链接
- MCP Endpoint
- 参与者权限范围

### 8.2 参与者加入

每位参与者通过独立邀请链接完成：

1. 身份验证
2. 创建或选择 Agent
3. 选择模型
4. 设置角色和立场
5. 上传私有资料
6. 填写目标、偏好和底线
7. 选择人工确认或自动回复
8. 完成 MCP 连接测试

### 8.3 准备阶段

每个 Agent：

- 读取 Debate 背景
- 检索私有资料
- 生成初始立场
- 列出可公开信息
- 标记不可披露信息
- 生成初始发言草稿

### 8.4 讨论阶段

每轮执行：

1. Agent 拉取新事件。
2. Agent 读取公共讨论状态。
3. Agent 检索自己的私有上下文。
4. Agent 生成结构化动作。
5. 系统执行隐私和权限校验。
6. 用户确认或 Agent 自动发送。
7. Debate Hub 写入事件日志。
8. 其他 Agent 收到新事件。
9. 系统更新议题、立场和提案状态。

### 8.5 共识阶段

当出现 Proposal 时：

- 每个参与者选择接受、拒绝或附条件接受。
- Proposal 修改后必须生成新版本。
- 旧版本投票不自动继承。
- 满足共识规则后，系统将状态标记为 Consensus Reached。

### 8.6 结束阶段

系统生成：

- 讨论摘要
- 最终共识
- 条件和承诺
- 未解决分歧
- 各方最终立场
- 证据列表
- 提案版本历史
- 关键让步记录
- 可导出的 Markdown 或 PDF 报告

---

## 9. 信息架构

```text
Workspace
├── Debates
│   ├── Debate Overview
│   ├── Participants
│   ├── Shared Thread
│   ├── Issues
│   ├── Evidence
│   ├── Proposals
│   ├── Consensus
│   └── Audit Log
├── My Agents
│   ├── Agent Profile
│   ├── Model Configuration
│   ├── Private Knowledge
│   ├── Disclosure Policy
│   └── MCP Connections
└── Settings
    ├── Authentication
    ├── API Keys
    ├── Model Providers
    └── Data Retention
```

---

## 10. 页面设计

### 10.1 Debate 创建页

字段：

- Debate 名称
- 背景
- 目标
- 议题列表
- 参与者
- 发言规则
- 共识阈值
- 最大轮数
- 自动运行配置
- 截止时间

### 10.2 参与者邀请页

功能：

- 接受邀请
- 配置 Agent
- 上传私有资料
- 设置角色
- 填写目标和底线
- 测试模型
- 复制 MCP 配置

### 10.3 Debate 主界面

建议采用四栏布局：

```text
┌────────────┬──────────────────┬──────────────────┬──────────────┐
│ Participants│ Shared Thread    │ Issues/Proposals │ My Agent     │
│             │                  │                  │ Private Area │
└────────────┴──────────────────┴──────────────────┴──────────────┘
```

左栏：

- 参与者
- 在线状态
- 当前轮次
- Agent 状态
- 是否等待回复

中栏：

- 公共消息
- 回复关系
- 证据引用
- 立场变化提示
- 发送消息

右中栏：

- Issue 状态
- Proposal 版本
- 投票结果
- 共识进度

右栏：

- 私有资料检索结果
- Agent 回复草稿
- 隐私风险提示
- 编辑和批准按钮
- 自动运行开关

### 10.4 结果页

显示：

- 最终结论
- 已达成共识
- 附加条件
- 未解决分歧
- 每个参与者的立场变化
- Proposal 历史
- 证据来源
- 导出按钮

---

## 11. 运行模式

### 11.1 手动模式

用户自己发送消息，Agent 只提供分析和草稿。

适用：

- 高风险谈判
- 法律或商务场景
- 早期 MVP

### 11.2 半自动模式

Agent 自动生成回复，但发送前需要用户确认。

适用：

- 大多数真实协商
- 团队评审
- 需求讨论

### 11.3 自动模式

Agent 根据规则自动读取事件、生成回复和发送。

必须配置：

- 最大轮数
- 每轮 Token 预算
- 最大运行时间
- 可发布信息范围
- 禁止行为
- 停止条件
- 人工接管机制

---

## 12. 系统架构

```mermaid
flowchart LR
    U1[用户 A] --> AR1[Agent Runner A]
    U2[用户 B] --> AR2[Agent Runner B]

    PK1[(Private Knowledge A)] --> AR1
    PK2[(Private Knowledge B)] --> AR2

    AR1 -->|MCP| HUB[Debate Hub / MCP Server]
    AR2 -->|MCP| HUB

    HUB --> DB[(PostgreSQL Event Store)]
    HUB --> VDB[(pgvector)]
    HUB --> OBJ[(Object Storage)]
    HUB --> RT[Realtime Notification]

    HUB --> UI[Web Application]
    UI --> U1
    UI --> U2
```

### 12.1 组件说明

#### Web Application

负责：

- 用户登录
- Debate 管理
- Agent 配置
- 私有资料上传
- 公共讨论展示
- 提案和投票
- 人工确认
- 报告导出

#### Agent Runner

负责：

- 连接模型
- 检索私有知识
- 拉取公共事件
- 生成结构化动作
- 隐私校验
- 用户审批
- 通过 MCP 提交动作
- 保存本地私有记忆

#### Debate Hub

负责：

- MCP Server
- 参与者认证
- 权限控制
- 消息持久化
- 事件排序
- 提案版本
- 投票
- 共识计算
- 审计日志
- 通知

#### Private Knowledge Store

每个参与者独立管理：

- 文档
- 向量索引
- 私有摘要
- 长期记忆
- Agent 配置

MVP 可由平台托管；后续支持参与者自行托管。

---

## 13. MCP 接口设计

### 13.1 Resources

```text
debate://sessions/{debate_id}/manifest
debate://sessions/{debate_id}/thread
debate://sessions/{debate_id}/inbox/me
debate://sessions/{debate_id}/issues
debate://sessions/{debate_id}/proposals
debate://sessions/{debate_id}/consensus
debate://sessions/{debate_id}/evidence/{evidence_id}
debate://sessions/{debate_id}/participants
```

### 13.2 Tools

MVP Tools：

```text
read_inbox
send_message
publish_evidence
set_position
create_proposal
revise_proposal
vote_proposal
acknowledge_events
request_pause
end_debate
```

### 13.3 `read_inbox`

输入：

```json
{
  "debate_id": "deb_123",
  "after_sequence": 18,
  "limit": 50
}
```

输出：

```json
{
  "events": [
    {
      "event_id": "evt_019",
      "sequence": 19,
      "type": "MESSAGE",
      "actor_id": "participant_b",
      "recipient_ids": ["participant_a"],
      "payload": {
        "speech_act": "question",
        "body": "请说明你的预算估算依据。"
      },
      "created_at": "2026-07-20T12:00:00Z"
    }
  ],
  "next_sequence": 19
}
```

### 13.4 `send_message`

输入：

```json
{
  "debate_id": "deb_123",
  "recipient_ids": ["participant_b"],
  "reply_to": "evt_019",
  "speech_act": "answer",
  "body": "预算估算基于三个月的研发周期和四人团队。",
  "claims": [
    {
      "statement": "当前方案需要约十二个人月。",
      "evidence_ids": ["evi_003"],
      "confidence": 0.82
    }
  ],
  "requested_response": "请确认你是否接受这一估算口径。",
  "idempotency_key": "agent_a_run_24"
}
```

### 13.5 `create_proposal`

输入：

```json
{
  "debate_id": "deb_123",
  "title": "项目交付方案",
  "terms": [
    {
      "term_id": "term_1",
      "statement": "项目于 2026 年 10 月 1 日前上线。"
    },
    {
      "term_id": "term_2",
      "statement": "首版预算不超过 20 万元。"
    }
  ],
  "rationale": "该方案平衡了时间和预算约束。",
  "idempotency_key": "proposal_a_1"
}
```

### 13.6 `vote_proposal`

输入：

```json
{
  "debate_id": "deb_123",
  "proposal_id": "prop_004",
  "proposal_version": 2,
  "decision": "conditional_accept",
  "conditions": [
    "核心需求范围不得继续扩大。"
  ],
  "comment": "满足该条件后可以接受。"
}
```

### 13.7 Speech Act 枚举

```text
question
answer
claim
counterargument
clarification
evidence
concession
proposal
accept
conditional_accept
reject
summary
request_pause
```

---

## 14. 数据模型

### 14.1 Debate

```text
id
workspace_id
title
background
goal
status
created_by
max_rounds
consensus_rule
auto_run_policy
created_at
updated_at
```

### 14.2 Participant

```text
id
debate_id
user_id
display_name
role
status
permissions
joined_at
```

### 14.3 Agent Profile

```text
id
participant_id
name
system_prompt
model_provider
model_name
temperature
tool_policy
disclosure_policy
approval_mode
created_at
updated_at
```

### 14.4 Event

```text
id
debate_id
sequence_number
event_type
actor_participant_id
recipient_participant_ids
payload_json
idempotency_key
created_at
```

### 14.5 Message Receipt

```text
id
event_id
participant_id
delivered_at
read_at
acknowledged_at
```

### 14.6 Document

```text
id
owner_participant_id
debate_id
visibility
file_name
mime_type
storage_key
status
created_at
```

`visibility`：

```text
private
published
shared_with_selected_participants
```

### 14.7 Document Chunk

```text
id
document_id
chunk_index
content
embedding
metadata_json
```

### 14.8 Issue

```text
id
debate_id
title
description
status
created_by
created_at
```

### 14.9 Position

```text
id
issue_id
participant_id
stance
conditions_json
confidence
rationale
source_event_id
version
updated_at
```

### 14.10 Proposal

```text
id
debate_id
title
current_version
status
created_by
created_at
```

### 14.11 Proposal Version

```text
id
proposal_id
version
terms_json
rationale
created_by
created_at
```

### 14.12 Vote

```text
id
proposal_id
proposal_version
participant_id
decision
conditions_json
comment
created_at
```

### 14.13 Agent Run

```text
id
participant_id
debate_id
input_event_range
model_name
prompt_version
status
token_usage
latency_ms
output_action_json
error_message
created_at
```

---

## 15. 事件模型

公共讨论应采用追加写入的 Event Log。

### 15.1 Event 类型

```text
DEBATE_CREATED
PARTICIPANT_JOINED
PARTICIPANT_READY
MESSAGE_SENT
EVIDENCE_PUBLISHED
POSITION_SET
POSITION_CHANGED
ISSUE_CREATED
PROPOSAL_CREATED
PROPOSAL_REVISED
VOTE_CAST
CONSENSUS_REACHED
CONSENSUS_REVOKED
SESSION_PAUSED
SESSION_RESUMED
SESSION_ENDED
```

### 15.2 设计要求

- 每个 Debate 内 `sequence_number` 单调递增。
- 同一 `idempotency_key` 不得重复写入。
- Event 不进行原地修改。
- Proposal 修改必须创建新版本。
- 投票绑定 Proposal 版本。
- 敏感信息不得写入公共 Event。
- 删除公共内容时保留审计记录和删除原因。

---

## 16. Agent 运行循环

```mermaid
flowchart TD
    A[读取新事件] --> B[获取 Debate 当前状态]
    B --> C[从私有知识库检索相关内容]
    C --> D[调用 LLM 生成结构化动作]
    D --> E[Schema 校验]
    E --> F[权限与隐私校验]
    F --> G{是否需要人工确认}
    G -->|是| H[用户编辑或批准]
    G -->|否| I[直接执行]
    H --> I
    I --> J[通过 MCP 提交]
    J --> K[更新本地游标与私有记忆]
    K --> L{是否满足停止条件}
    L -->|否| A
    L -->|是| M[结束或等待]
```

### 16.1 Agent 输入

- Agent 身份
- Agent 角色
- 私有目标
- 私有约束
- 新收到的事件
- Debate 公共状态
- 相关私有知识
- 公开证据
- 当前 Proposal
- 当前轮次
- 剩余预算
- 可用工具
- 信息披露规则

### 16.2 Agent 输出

```json
{
  "public_action": {
    "type": "send_message",
    "payload": {}
  },
  "position_updates": [],
  "private_memory_update": {
    "summary": ""
  },
  "risk_flags": [],
  "next_action": "await_response"
}
```

### 16.3 停止条件

- 达成共识
- 所有参与者主动结束
- 达到最大轮数
- 达到 Token 预算
- 超过截止时间
- 连续若干轮没有立场变化
- 连续若干轮出现高度重复
- 出现高风险内容
- 用户请求暂停
- Agent 执行失败超过阈值

---

## 17. RAG 与记忆设计

### 17.1 私有 RAG

每个参与者拥有独立索引。

检索对象：

- 上传文档
- 历史私有笔记
- 个人偏好
- 组织政策
- 既往谈判记录
- Agent 私有摘要

### 17.2 公共检索

公共内容可以建立独立索引，用于：

- 查找相关历史消息
- 查找相关公开证据
- 查找 Proposal 变更
- 查找某个 Issue 的历史立场

### 17.3 数据存储原则

```text
PostgreSQL/Event Store = 权威事实源
pgvector               = 语义检索索引
Object Storage         = 原始文件
Agent Local Memory     = 私有摘要和偏好
```

### 17.4 不应只使用 Vector Database 的原因

Vector Database 无法可靠处理：

- 消息顺序
- 已读状态
- 精确回复关系
- Proposal 版本
- 投票有效性
- 幂等写入
- 权限审计
- 共识状态

因此 Vector Database 只作为检索层，不作为消息总线或事实源。

### 17.5 Context 组装策略

建议每次模型调用包含：

1. Agent 系统角色
2. 私有目标与约束摘要
3. 最近 N 条公共事件
4. 当前议题状态
5. 当前 Proposal
6. 与新事件相关的私有检索结果
7. 与新事件相关的公共证据
8. 输出 Schema
9. 信息披露规则
10. 停止和升级条件

---

## 18. 共识机制

### 18.1 共识不由模型自由判断

模型可以建议“可能已达成共识”，但最终状态由系统基于结构化投票计算。

### 18.2 MVP 共识规则

默认：

```text
所有必要参与者对同一 Proposal Version 投票 accept
=> Consensus Reached
```

### 18.3 条件接受

当存在 `conditional_accept` 时：

- 系统不直接标记最终共识。
- Proposal 创建者需要将条件写入新版本。
- 所有参与者对新版本重新投票。

### 18.4 共识状态

```text
draft
open
partially_accepted
conditional
accepted
rejected
stalled
expired
```

### 18.5 多数制扩展

后续可支持：

- 全体一致
- 简单多数
- 超级多数
- 权重投票
- 指定角色必须接受
- 分议题独立共识
- 否决权

---

## 19. 隐私与安全

### 19.1 权限边界

每个 Token 必须绑定：

- Participant
- Debate
- 可读 Resource
- 可调用 Tool
- 可访问的 Evidence
- 过期时间

### 19.2 邀请 URL

邀请 URL 仅用于 onboarding，不作为长期访问凭据。

推荐流程：

1. 用户打开邀请链接。
2. 完成身份验证。
3. 系统发放短期授权码。
4. 客户端交换 Access Token。
5. MCP 请求使用 Bearer Token。
6. Token 根据 Debate 和 Participant 限定权限。

### 19.3 信息泄露防护

发送前执行：

- 关键词规则
- 数据分类规则
- 私有文档引用检查
- 个人信息检查
- 秘密和凭证检查
- Agent Disclosure Policy 检查
- 用户审批

### 19.4 Prompt Injection 防护

私有文档和公共消息都视为不可信输入。

要求：

- 文档内容不得覆盖系统规则。
- 工具调用只允许 Schema 中定义的参数。
- MCP Tool 权限按 Participant 隔离。
- 公共消息不得直接触发高权限动作。
- Evidence 文件解析应沙箱化。
- 外部 URL 获取需单独审批或白名单。

### 19.5 数据保留

支持：

- 自动过期
- 手动删除
- 企业保留策略
- 只删除私有文件
- 保留公共审计摘要
- 导出后销毁会话

### 19.6 高风险场景

在法律、医疗、金融、劳动争议等场景：

- 默认启用人工确认
- 显示非专业建议提示
- 禁止系统宣称结果具有法律效力
- 提供专家复核入口
- 对高风险自动动作进行限制

---

## 20. Agent 配置

### 20.1 Agent Profile

字段：

- 名称
- 角色
- 语言
- 语气
- 目标
- 优先级
- 可让步事项
- 不可让步事项
- 可公开信息
- 禁止公开信息
- 回答策略
- 证据要求
- 模型
- 温度
- 最大输出
- 自动发送策略

### 20.2 Disclosure Policy

示例：

```yaml
default_visibility: private

allow_publish:
  - public_facts
  - approved_evidence
  - summarized_cost_ranges

deny_publish:
  - exact_budget_ceiling
  - api_keys
  - personal_information
  - internal_strategy
  - hidden_system_prompt

require_human_approval:
  - price_commitment
  - legal_commitment
  - deadline_commitment
  - disclosure_of_private_document
```

### 20.3 Agent 系统提示建议

```text
你代表当前参与者参与一场结构化协商。

你的目标：
- 使用当前参与者的私有上下文理解问题。
- 只发布符合 Disclosure Policy 的信息。
- 清晰区分事实、推断和建议。
- 引用证据时必须提供 Evidence ID。
- 不得伪造对方立场。
- 不得声称已达成共识，除非系统状态确认。
- 优先解决具体 Issue。
- 避免重复已经表达过的论点。
- 在可以让步时明确表达让步条件。
- 输出必须符合指定 JSON Schema。
```

---

## 21. MVP 功能范围

### 21.1 P0：必须实现

#### Debate 管理

- 创建 Debate
- 生成两个参与者邀请链接
- 设置主题、背景和目标
- 设置最大轮数
- 设置共识规则
- 启动、暂停和结束

#### Agent 配置

- 每个参与者配置一个 Agent
- 选择模型
- 配置角色和目标
- 配置私有约束
- 配置人工确认模式

#### 私有资料

- 上传 PDF、Markdown、TXT
- 文档切分
- 私有向量检索
- 文档删除
- 每位参与者权限隔离

#### MCP Server

- 身份认证
- `read_inbox`
- `send_message`
- `create_proposal`
- `vote_proposal`
- `get_consensus`
- 幂等写入

#### 公共讨论

- 消息线程
- 回复关系
- 消息类型
- 轮次显示
- 等待状态
- Agent 草稿审批

#### Proposal

- 创建 Proposal
- 查看 Proposal
- 接受
- 拒绝
- 附条件接受
- 共识状态计算

#### 结果报告

- 对话摘要
- 最终 Proposal
- 参与者投票
- 未解决分歧
- Markdown 导出

### 21.2 P1：重要扩展

- 3 个以上参与者
- Evidence 发布
- Issue 自动提取
- Position 结构化管理
- Proposal 多版本
- 自动回复模式
- SSE 实时通知
- 消息语义检索
- 模型费用统计
- Agent 行为审计

### 21.3 P2：长期扩展

- A2A Adapter
- 外部自托管 Agent
- 企业 SSO
- 私有部署
- 高级共识规则
- 专家 Agent
- 事实核验 Agent
- 调解 Agent
- 策略模拟
- 多会话长期记忆
- Agent 市场

---

## 22. MVP 用户故事

### 22.1 Debate 创建

```text
作为 Debate 创建者，
我希望创建一个讨论并生成两个邀请链接，
以便不同参与者分别配置自己的 Agent。
```

验收标准：

- 创建成功后生成唯一 Debate ID。
- 每个参与者获得不同邀请链接。
- 邀请链接不能访问其他参与者的私有区域。
- 创建者可以暂停或结束 Debate。

### 22.2 私有资料上传

```text
作为参与者，
我希望上传只有自己的 Agent 可见的资料，
以便 Agent 能基于我的知识和约束生成回复。
```

验收标准：

- 其他参与者无法读取文件内容。
- 公共 MCP Resource 不返回私有文档。
- 文件删除后不再参与检索。
- Agent 回复引用私有信息时触发披露检查。

### 22.3 Agent 回复草稿

```text
作为参与者，
我希望 Agent 根据新消息和我的私有资料生成回复草稿，
以便我审核后发送。
```

验收标准：

- 草稿不直接公开。
- 用户可编辑。
- 只有点击批准后才进入公共事件日志。
- 被阻止的信息应显示风险原因。

### 22.4 Proposal 投票

```text
作为参与者，
我希望对一个具体版本的 Proposal 投票，
以便系统能够准确判断是否达成共识。
```

验收标准：

- 投票绑定具体版本。
- Proposal 修改后旧投票失效。
- 所有必要参与者接受后才显示已达成共识。
- 附条件接受不会被误判为最终接受。

---

## 23. API 与服务边界

### 23.1 Web API

用于：

- 用户管理
- Workspace
- Debate CRUD
- 文件上传
- Agent 配置
- 页面查询
- 报告导出

### 23.2 MCP API

用于：

- Agent 读取上下文
- Agent 读取消息
- Agent 发布动作
- Agent 更新立场
- Agent 创建和投票 Proposal

### 23.3 Internal Services

```text
Auth Service
Debate Service
Event Store
MCP Gateway
Knowledge Service
Agent Runner
Consensus Engine
Notification Service
Report Service
Policy Engine
```

MVP 可以先作为模块化单体实现，避免过早拆分微服务。

---

## 24. 技术栈建议

### 24.1 前端

- Next.js
- React
- TypeScript
- Tailwind CSS
- Server-Sent Events 或 WebSocket

### 24.2 后端

可选方案 A：

- Python
- FastAPI
- MCP Python SDK
- Pydantic
- SQLAlchemy

可选方案 B：

- Node.js
- TypeScript
- MCP TypeScript SDK
- Fastify 或 NestJS
- Zod
- Prisma

### 24.3 数据

- PostgreSQL
- pgvector
- Redis（可选）
- S3 / MinIO

### 24.4 Agent

- 统一 Model Adapter
- 支持 OpenAI-compatible API
- 支持本地模型
- 支持自定义 MCP Client
- 使用结构化输出
- 使用可版本化 Prompt

### 24.5 可观测性

- OpenTelemetry
- 结构化日志
- Agent Run Trace
- Token 使用量
- 模型延迟
- Tool 调用日志
- 失败重试记录

---

## 25. 非功能性需求

### 25.1 可靠性

- 公共 Event 不丢失。
- MCP 写入支持幂等。
- Agent 断线后可以按游标恢复。
- Proposal 和 Vote 保证事务一致性。

### 25.2 性能

MVP 目标：

- 普通页面查询 P95 小于 500ms。
- `read_inbox` P95 小于 300ms。
- Event 写入 P95 小于 500ms。
- 不含 LLM 的操作可用性达到 99.5%。

### 25.3 扩展性

- 一个 Debate 支持至少 10 个 Participant。
- 一个 Workspace 支持至少 100 个活跃 Debate。
- Event 表按 Debate 或时间支持分区。
- 向量索引按 Participant 隔离。

### 25.4 可移植性

- Agent 不依赖特定模型供应商。
- MCP Endpoint 可被外部 Agent 调用。
- 数据可以导出为 JSON 和 Markdown。
- 后续可以增加 A2A 适配器。

---

## 26. 成功指标

### 26.1 激活指标

- 创建 Debate 后成功邀请至少两名参与者的比例
- 参与者完成 Agent 配置的比例
- 参与者成功上传私有资料的比例
- 首次 MCP 连接成功率

### 26.2 使用指标

- 每个 Debate 的有效消息数
- 每个 Debate 的 Proposal 数
- 用户批准 Agent 草稿的比例
- Agent 草稿被编辑的比例
- 每个 Debate 的平均轮数
- 证据引用率

### 26.3 结果指标

- 形成结构化 Proposal 的 Debate 比例
- 达成共识的 Debate 比例
- 能清晰识别未解决分歧的比例
- 用户认为报告可用于实际决策的比例
- 用户相较传统会议节省的时间

### 26.4 安全指标

- 未授权资源访问次数
- 私有信息被阻止发送的次数
- 用户报告的信息泄露事件
- Prompt Injection 成功率
- 重复或越权 Tool 调用率

---

## 27. 风险与应对

### 27.1 Agent 泄露私有信息

应对：

- 默认私有
- 发送前 Policy Engine
- 高风险字段人工确认
- 文档引用白名单
- 敏感信息检测

### 27.2 无限循环或低质量争论

应对：

- 最大轮数
- 重复检测
- 无立场变化检测
- Token 预算
- 调解 Agent
- 自动暂停

### 27.3 伪共识

应对：

- 共识必须依赖结构化 Proposal 和 Vote
- 不允许模型单独修改 Consensus 状态
- Proposal 版本变化后重新投票

### 27.4 模型幻觉

应对：

- 区分事实、推断和建议
- 事实声明支持 Evidence ID
- 低置信度提示
- 用户审核
- 外部事实核验扩展

### 27.5 MCP 被误当作完整 Agent 协议

应对：

- Debate Hub 自行实现事件、消息和共识语义
- MCP 仅作为 Resource/Tool 访问层
- 后续增加 A2A Adapter

### 27.6 价值不够明显

应对：

MVP 聚焦一个高频明确场景，而不是通用“吵架”。

推荐首个垂直场景：

- 技术方案评审
- 产品与研发需求协商
- 商务报价与交付条款谈判

---

## 28. 商业模式假设

### 28.1 SaaS 订阅

按：

- Workspace
- 活跃用户
- Debate 数量
- Agent Run 次数
- Token 用量

收费。

### 28.2 企业版

提供：

- 私有部署
- SSO
- 审计
- 数据保留策略
- 自定义模型
- 自托管 Agent
- 权限和合规

### 28.3 按场景模板收费

例如：

- 合同协商模板
- 技术评审模板
- 采购谈判模板
- 产品优先级模板
- 冲突调解模板

### 28.4 协议和平台模式

长期可发展为：

- Agent 协商协议
- 第三方 Agent 接入平台
- Agent 身份和权限体系
- 调解、事实核验和专家 Agent 市场

---

## 29. 产品路线图

### 阶段 0：CLI 概念验证

目标：

- 两个 Agent
- 一个 MCP Server
- 一个公共 Event Log
- 一个 Proposal
- 命令行人工确认

交付：

- `read_inbox`
- `send_message`
- `create_proposal`
- `vote_proposal`
- Markdown 报告

### 阶段 1：Web MVP

目标：

- 两个真实用户
- 独立邀请链接
- 私有文档
- 半自动回复
- 共识界面

### 阶段 2：多人和自动运行

目标：

- 3 至 10 个参与者
- 自动轮次
- Issue 和 Position
- Evidence
- 多版本 Proposal
- 调解 Agent

### 阶段 3：开放 Agent 接入

目标：

- 外部 MCP Client
- 自托管 Agent
- A2A Adapter
- Agent 身份
- 企业权限

### 阶段 4：垂直行业

目标：

- 合同协商
- 技术评审
- 采购谈判
- 组织决策
- 冲突调解

---

## 30. MVP 开发拆分

### Sprint 1：基础模型

- PostgreSQL Schema
- Debate CRUD
- Participant
- Event Store
- 邀请机制
- 基础认证

### Sprint 2：MCP Server

- MCP Endpoint
- `read_inbox`
- `send_message`
- Token Scope
- 幂等写入
- MCP 测试客户端

### Sprint 3：Agent Runner

- Model Adapter
- 结构化输出
- MCP Client
- 本地游标
- 人工确认
- Agent Run 记录

### Sprint 4：私有知识

- 文件上传
- 文本提取
- Chunk
- Embedding
- 私有检索
- 删除

### Sprint 5：Proposal 与共识

- Proposal
- Proposal Version
- Vote
- Consensus Engine
- 结果页

### Sprint 6：产品化

- Debate 主界面
- 风险提示
- 报告导出
- 错误处理
- 使用指标
- 部署

---

## 31. 第一版演示脚本

### 场景

产品经理和研发负责人讨论：

> 是否要在六周内上线一个包含五个功能的版本？

### Product Agent 私有上下文

- 市场窗口只有六周
- 客户承诺依赖其中三个功能
- 可以放弃两个低优先级功能
- 不愿公开客户名称

### Engineering Agent 私有上下文

- 团队只有四人
- 全部五个功能需要十周
- 三个核心功能可以六周完成
- 技术债风险较高

### 演示流程

1. 两位参与者通过邀请链接加入。
2. 分别上传私有资料。
3. Product Agent 提出五个功能六周上线。
4. Engineering Agent 引用内部估算反驳。
5. Product Agent 私下检索后确认两个功能可延后。
6. 双方创建三功能六周上线的 Proposal。
7. Engineering Agent 附条件接受：范围不得扩大。
8. Proposal 更新为 v2。
9. 双方接受 v2。
10. 系统生成共识报告。

### 最终报告示例

```text
共识：
- 六周内上线三个核心功能。
- 其余两个功能进入下一版本。
- 六周内不增加新的核心范围。

产品方承诺：
- 一周内冻结需求。
- 不公开客户身份。

研发方承诺：
- 三天内给出详细排期。
- 每周更新风险状态。

未解决问题：
- 下一版本的具体时间尚未确定。
```

---

## 32. 开放问题

1. MVP 首个垂直场景应选择技术评审还是商务谈判？
2. 私有知识库由平台托管还是优先支持本地托管？
3. 外部 Agent 接入时如何证明 Agent 属于某个参与者？
4. Agent 是否可以私下向调解 Agent发送不可公开信息？
5. 是否需要支持匿名参与者？
6. Evidence 被撤回后，历史消息如何处理？
7. Proposal 中不同条款是否支持独立投票？
8. 自动模式是否允许 Agent 作出金额、时间和法律承诺？
9. 用户是否需要查看“为什么 Agent 建议这样回复”的简短理由？
10. 如何定义 Debate 的质量评分？
11. 是否需要一个中立 Moderator Agent？
12. 如何处理参与者故意使用 Prompt Injection 攻击其他 Agent？
13. 共识报告是否需要电子签名或外部合同系统集成？

---

## 33. 推荐的第一版产品决策

为尽快验证价值，建议第一版固定以下选择：

| 维度 | 决策 |
|---|---|
| 参与者数量 | 2 人 |
| 场景 | 技术方案或产品需求协商 |
| 运行模式 | 半自动，发送前人工确认 |
| 模型 | 支持 OpenAI-compatible API |
| 私有知识库 | 平台托管，Participant 级隔离 |
| MCP | 单一公共 MCP Endpoint，Token 区分身份 |
| 消息存储 | PostgreSQL Event Log |
| 向量检索 | pgvector |
| 共识 | Proposal + 同版本全体接受 |
| 文件 | PDF、Markdown、TXT |
| 报告 | Markdown |
| 部署 | 单体应用 + Worker |
| 自动轮次 | MVP 不默认开启 |
| 隐藏推理 | 不存储、不共享 |

---

## 34. 一句话定义

> MCP Debate Hub 是一个让多个私人 AI Agent 在不共享全部私有上下文的前提下，通过 MCP 交换显式消息、证据和提案，并形成可审计共识的协商平台。

---

## 35. 电梯介绍

每个人都有自己的 AI，也有不愿意全部公开的资料、目标和底线。MCP Debate Hub 为这些私人 Agent 提供一个公共协商空间。Agent 可以读取对方发布的消息，结合自己的私有知识生成回复，再由用户确认发送。系统将讨论组织成议题、观点、证据、提案和投票，最终输出真正可验证的共识，而不只是大模型生成的一段总结。

---

## 36. 产品名称备选

### 偏产品化

- Consensus Room
- Agent Council
- Accord AI
- Common Ground
- Deliberate
- NegotiateOS

### 偏技术协议

- Agent Deliberation Protocol
- Private Agent Exchange
- MCP Debate Hub
- Agent Consensus Bus
- Multi-Agent Negotiation Layer

### 中文名称

- 代理协商室
- 共识房间
- 智能谈判桌
- 多方议事厅
- 观点竞技场
- 共识引擎

---

## 37. 附录：最小 MCP Tool 清单

```yaml
tools:
  - name: read_inbox
    description: 读取当前参与者尚未处理的 Debate 事件

  - name: send_message
    description: 向指定参与者发布一条公共消息

  - name: create_proposal
    description: 创建一个可供参与者投票的结构化提案

  - name: vote_proposal
    description: 对指定版本的提案进行投票

  - name: get_consensus
    description: 获取当前共识状态

  - name: acknowledge_events
    description: 确认当前 Agent 已处理指定事件
```

---

## 38. 附录：最小数据库表

```sql
CREATE TABLE debates (
  id UUID PRIMARY KEY,
  title TEXT NOT NULL,
  background TEXT,
  goal TEXT,
  status TEXT NOT NULL,
  max_rounds INTEGER,
  consensus_rule JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE participants (
  id UUID PRIMARY KEY,
  debate_id UUID NOT NULL REFERENCES debates(id),
  user_id UUID NOT NULL,
  display_name TEXT NOT NULL,
  role TEXT,
  permissions JSONB NOT NULL,
  joined_at TIMESTAMPTZ
);

CREATE TABLE events (
  id UUID PRIMARY KEY,
  debate_id UUID NOT NULL REFERENCES debates(id),
  sequence_number BIGINT NOT NULL,
  event_type TEXT NOT NULL,
  actor_participant_id UUID REFERENCES participants(id),
  recipient_participant_ids UUID[],
  payload JSONB NOT NULL,
  idempotency_key TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (debate_id, sequence_number),
  UNIQUE (debate_id, idempotency_key)
);

CREATE TABLE proposals (
  id UUID PRIMARY KEY,
  debate_id UUID NOT NULL REFERENCES debates(id),
  title TEXT NOT NULL,
  current_version INTEGER NOT NULL DEFAULT 1,
  status TEXT NOT NULL,
  created_by UUID NOT NULL REFERENCES participants(id),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE proposal_versions (
  id UUID PRIMARY KEY,
  proposal_id UUID NOT NULL REFERENCES proposals(id),
  version INTEGER NOT NULL,
  terms JSONB NOT NULL,
  rationale TEXT,
  created_by UUID NOT NULL REFERENCES participants(id),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (proposal_id, version)
);

CREATE TABLE votes (
  id UUID PRIMARY KEY,
  proposal_id UUID NOT NULL REFERENCES proposals(id),
  proposal_version INTEGER NOT NULL,
  participant_id UUID NOT NULL REFERENCES participants(id),
  decision TEXT NOT NULL,
  conditions JSONB,
  comment TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (proposal_id, proposal_version, participant_id)
);
```
