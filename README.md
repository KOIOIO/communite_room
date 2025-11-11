# Communicate Room 项目文档

## 结论
- 本项目服务端通过 `net/http` 提供 HTTP 服务，并在路由 `/ws` 上使用 `gorilla/websocket` 协议升级为 WebSocket 连接。
- WebSocket 基于 TCP 传输，因此整体是基于 TCP 的实时通信实现；未使用 UDP。

## 项目概览
- 目标：提供一个支持多人在线的聊天室，通过 WebSocket 实现消息实时广播。
- 技术栈：
  - 服务端：Go、`net/http`、`gorilla/mux`、`gorilla/websocket`
  - 客户端：Vue 3、Vite（`front/chat-app`）

## Mermaid 架构图
```mermaid
flowchart LR
  subgraph Client[Browser / Frontend]
    A[ChatRoom.vue]
  end

  subgraph Server[Go Server]
    B[http.ListenAndServe<br/>127.0.0.1:8080]
    C[Router /mux<br/>route: /ws]
    D[WsHandler<br/>websocket.Upgrader]
    E[Hub.Run<br/>Register/Unregister/Broadcast]
    F1[reader]
    F2[writer]
  end

  A -- WebSocket ws://127.0.0.1:8080/ws --> B
  B --> C
  C --> D
  D --> E
  E --> F1
  E --> F2
  F1 -- 解析客户端消息\n驱动业务 --> E
  E -- 广播消息 --> F2
  F2 -- WriteMessage --> A
```

### 握手与消息时序
```mermaid
sequenceDiagram
  participant FE as Frontend (ChatRoom.vue)
  participant WS as WsHandler
  participant HUB as Hub

  FE->>WS: HTTP 请求 /ws
  WS->>FE: 升级为 WebSocket
  WS->>HUB: Register(conn)
  HUB->>FE: type=handshake, user_list
  FE->>HUB: {type: login, content: uname}
  HUB->>All Clients: {type: login, user_list}
  FE->>HUB: {type: user, content: "Hello"}
  HUB->>All Clients: {type: user, from, content}
  FE->>HUB: {type: logout}
  HUB->>All Clients: {type: logout, user_list}
  HUB->>WS: Unregister(conn)
  WS->>FE: Close()
```

## 数据处理流程（端到端）

```mermaid
flowchart TD
  FEmsg[客户端 JSON 消息<br/>type, content, user] --> R[reader]
  R -->|login/user/logout| HUBB[Hub.Broadcast]
  HUBB --> FOR[遍历 Clients]
  FOR --> Q[发送到 conn.Sc]
  Q --> W[writer]
  W --> WSWrite[WebSocket 写回客户端]

  subgraph 连接注册
    REG[WsHandler 创建 Connection]<-- 注册 --> HUBREG[Hub.Register]
    HUBREG --> HS[握手数据<br/>type=handshake, user_list, ip]
    HS --> Q
  end

  style FEmsg fill:#e7f5ff,stroke:#339af0,stroke-width:1px
  style R fill:#fff4e6,stroke:#f08c00,stroke-width:1px
  style HUBB fill:#f4fce3,stroke:#66a80f,stroke-width:1px
  style Q fill:#f8f0fc,stroke:#ae3ec9,stroke-width:1px
  style W fill:#ffe3e3,stroke:#c92a2a,stroke-width:1px
```

### 详细步骤
- 连接建立：
  - `WsHandler` 升级 HTTP 为 WebSocket，构造 `Connection{Ws, Sc(缓冲256), Data}`，写入 `Hub.Register`。
  - `Hub.Run` 注册分支：填充 `Data.Ip`、`Data.Type=handshake`、`Data.UserList`，序列化后写入该连接的 `Sc`，由 `writer` 回写给客户端。
- 客户端初始化：
  - 前端收到 `handshake` 后发送 `{type:'login', content: uname}` 完成登录。
  - `reader` 在 `login` 分支更新 `UserList`，并把上线广播放入 `Hub.Broadcast`。
- 聊天消息：
  - 前端发送 `{type:'user', content}`。
  - `reader` 在 `user` 分支把消息序列化后放入 `Hub.Broadcast`。
  - `Hub.Run` 广播分支遍历 `Clients`，尝试非阻塞地 `conn.Sc <- message`；慢连接会被剔除并关闭通道。
- 下线与清理：
  - 前端发送 `{type:'logout'}` 或连接读写出错。
  - `reader` 在 `logout` 分支更新 `UserList` 并广播；随后写入 `Hub.Unregister`。
  - `Hub.Run` 注销分支：从 `Clients` 删除并 `close(conn.Sc)`，`writer` 退出后关闭 `Ws`。

## 执行框架（并发模型）

```mermaid
flowchart LR
  MAIN[main.go] --> START[StartHub<br/>go 协程]
  MAIN --> ROUTER[SetupRouter]
  ROUTER --> WS[WsHandler]
  START --> HUBRUN[Hub.Run<br/>select 事件循环]
  WS --> CONN[Connection]
  CONN --> WRITER[writer<br/>go 协程]
  CONN --> READER[reader<br/>阻塞循环]
  HUBRUN --> REG[Register]
  HUBRUN --> UNREG[Unregister]
  HUBRUN --> BROAD[Broadcast]

  style HUBRUN fill:#f4fce3,stroke:#66a80f
  style READER fill:#fff4e6,stroke:#f08c00
  style WRITER fill:#ffe3e3,stroke:#c92a2a
```

### 关键通道与数据结构
- `Hub.Clients map[*Connection]bool`：在线连接集合，用互斥锁 `mu` 保护。
- `Hub.Register chan *Connection`：新连接注册入口。
- `Hub.Unregister chan *Connection`：连接注销入口。
- `Hub.Broadcast chan []byte`：全局广播队列。
- `Connection.Sc chan []byte`：每连接的发送队列（缓冲 256），供写协程消费。
- `Connection.Ws *websocket.Conn`：底层 WebSocket 连接。
- `Data`：消息载体，含 `ip/user/from/type/content/user_list`。

### 事件循环策略
- 注册：将连接加入 `Clients`，生成握手数据并写入该连接 `Sc`。
- 广播：遍历 `Clients`，对每个连接执行非阻塞写：
  - `select { case conn.Sc <- msg; default: 清理慢连接 }`
  - 避免因个别慢连接导致整个系统阻塞。
- 注销：删除连接并关闭其 `Sc`，触发 `writer` 退出并关闭 `Ws`。

### 资源释放与容错
- 通道关闭：
  - 仅在 `Hub.Run` 的注销/清理分支关闭 `conn.Sc`，写协程接收不到数据后自然退出。
- WebSocket 关闭：
  - 写协程退出后调用 `c.Ws.Close()`，确保底层连接释放。
- JSON 错误：
  - 解析失败会打印错误并跳过该消息，不影响后续处理。

### 状态机（Type 字段）
- `handshake`：服务端注册时发送，客户端据此发起 `login`。
- `login`：客户端登录，服务器更新 `UserList` 并广播。
- `user`：聊天消息，服务器广播到所有在线连接。
- `logout`：下线事件，服务器更新 `UserList` 并广播，然后注销连接。

### 关键变量补充解释
- `conn.Data.Ip`：通过 `conn.Ws.RemoteAddr().String()` 记录客户端远端地址。
- `conn.Data.UserList`：在握手与上下线时由服务器填充，供客户端渲染在线用户。
- `upgrader.CheckOrigin`：当前返回 `true`，允许任意来源；生产环境建议按域名限制。

## 架构说明
- 服务入口：`serve/cmd/server/main.go`
  - 启动 Hub（消息分发中心）。
  - 通过 `router.SetupRouter()` 注册路由，监听 `127.0.0.1:8080`。
  - 关键代码：
    ```go
    go handler.StartHub()
    r := router.SetupRouter()
    http.ListenAndServe("127.0.0.1:8080", r)
    ```
- 路由：`serve/internal/router/router.go`
  - 注册 WebSocket 端点：`/ws` 对应 `handler.WsHandler`。
- WebSocket 处理：`serve/internal/handler/ws_handler.go`
  - 使用 `gorilla/websocket.Upgrader` 升级连接。
  - 将连接注册到 Hub，并启动读写协程处理消息。
- 消息分发（Hub）：`serve/internal/logic/hub.go`
  - 维护客户端连接集合。
  - 支持 `Register/Unregister/Broadcast` 三类通道事件。
  - 读协程：解析客户端发来的 JSON，按 `type` 处理逻辑（`login/user/logout`）。
  - 写协程：从连接的发送通道中取消息并写回 WebSocket。
- 数据模型：`serve/internal/model/data.go`
  - `Data` 字段包含 `ip/user/from/type/content/user_list` 等。

## 文件作用与关键变量

### `serve/cmd/server/main.go`
- 作用：HTTP 服务入口，注册路由并启动监听。
- 关键变量与调用：
  - `http.ListenAndServe("127.0.0.1:8080", r)`：监听地址与端口。
  - `handler.StartHub()`：启动消息分发中心的事件循环。

### `serve/internal/router/router.go`
- 作用：定义 HTTP 路由。
- 关键点：
  - `r.HandleFunc("/ws", handler.WsHandler)`：WebSocket 端点路径。
  - 路由类型：`*mux.Router` 来自 `gorilla/mux`。

### `serve/internal/handler/ws_handler.go`
- 作用：将 HTTP 连接升级为 WebSocket，并创建连接对象。
- 关键变量：
  - `upgrader *websocket.Upgrader`：读写缓冲区设置与 `CheckOrigin` 放开跨域。
  - `conn.Sc`：`make(chan []byte, 256)`，缓冲发送通道，防止突发阻塞。
  - `conn.Data`：每连接的业务数据，初始为空结构。
- 关键流程：
  - `upgrader.Upgrade(w, r, nil)`：协议升级。
  - `logic.HubInstance.Register <- conn`：注册到 Hub。
  - `go logic.HandleConnection(conn)`：开启读写协程。

### `serve/internal/logic/hub.go`
- 作用：聊天室的核心事件循环与广播中心。
- 关键结构与变量：
  - `type Hub`：
    - `Clients map[*model.Connection]bool`：在线连接集合。
    - `Broadcast chan []byte`：广播消息通道。
    - `Register chan *model.Connection`：注册通道。
    - `Unregister chan *model.Connection`：注销通道。
    - `mu sync.Mutex`：保护 `Clients` 并发访问。
  - `HubInstance`：全局 Hub 单例。
  - `UserList []string` 与 `userListMu sync.Mutex`：在线用户列表与并发保护。
- 关键方法：
  - `Run()`：select 主循环，处理注册/注销/广播。
    - 注册：设置 `conn.Data.Type = "handshake"`，拷贝 `UserList` 到 `conn.Data.UserList`，将握手数据写入 `conn.Sc`。
    - 注销：`delete(Clients, conn)` 并 `close(conn.Sc)`，释放资源。
    - 广播：向各连接 `Sc` 非阻塞写入；写阻塞连接被移除并关闭。
  - `HandleConnection(c)`：启动 `writer(c)` 后进入 `reader(c)`。
  - `reader(c)`：按 `Data.Type` 处理 `login/user/logout` 并向 `Broadcast` 投递消息。
  - `writer(c)`：消费 `c.Sc` 并通过 WebSocket 写回客户端；退出后关闭 `c.Ws`。

### `serve/internal/model/connection.go`
- 作用：描述服务器端单个 WebSocket 连接的上下文。
- 关键字段：
  - `Ws *websocket.Conn`：底层 WebSocket 连接。
  - `Sc chan []byte`：发送队列，供写协程消费。
  - `Data *Data`：业务数据载体。

### `serve/internal/model/data.go`
- 作用：服务端与客户端之间交换的消息数据结构。
- 字段：
  - `Ip`：客户端远端地址。
  - `User`/`From`：当前用户与消息来源。
  - `Type`：消息类型（`handshake/login/user/logout`）。
  - `Content`：消息正文或用户名。
  - `UserList`：在线用户列表快照。

### `serve/internal/util/slice.go`
- 作用：工具函数集合。
- 函数：
  - `Remove(slice []string, user string)`：从字符串切片移除指定用户。

### 前端 `front/chat-app/`
- 作用：Vue 3 实现的聊天室界面与 WebSocket 客户端。
- 关键文件：
  - `src/components/ChatRoom.vue`：
    - 变量：`ws/users/messages/msg/uname`。
    - 连接：`new WebSocket('ws://127.0.0.1:8080/ws')`。
    - 握手：收到 `handshake` 后发送 `{type: 'login', content: uname}`。
    - 发送：`ws.send(JSON.stringify({ type: 'user', content }))`。
  - `src/components/UserList.vue`：展示在线用户列表。
  - `src/components/MessageList.vue`：展示消息列表。

## 消息协议
- 传输层协议：TCP（通过 WebSocket）。
- 应用层消息：JSON 文本，字段如下：
  - `type`：消息类型（`handshake`/`login`/`user`/`logout`）。
  - `content`：消息内容（如聊天文本或用户名）。
  - `user`：当前用户标识。
  - `from`：消息来源用户。
  - `user_list`：当前在线用户列表（服务器在广播时填充）。
  - `ip`：服务器记录的客户端远端地址。
- 服务端行为：
  - 新连接：发送 `handshake`，客户端收到后需回发 `{type:"login", content:"<用户名>"}`。
  - 聊天消息：客户端发送 `{type:"user", content:"<文本>"}`，服务端广播为 `type:"user"`。
  - 上下线：`login/logout` 会更新 `user_list` 并广播系统消息。

## 运行与构建

### 环境要求
- Go `1.23.7`（参考 `go.mod`）
- Node.js `>=16`（用于前端开发）

### 启动服务端（Windows 示例）
- 直接运行：
  - `cd communicate_room\serve\cmd\server`
  - `go run .`
- 或构建二进制：
  - `cd communicate_room\serve\cmd\server`
  - `go build -o ..\..\..\bin\server.exe`
  - 运行：`communicate_room\bin\server.exe`

### 启动前端
- 进入前端目录：`cd communicate_room\front\chat-app`
- 安装依赖：`npm install`
- 启动开发服务器：`npm run dev`
- 客户端默认在 `ChatRoom.vue` 中连接 `ws://127.0.0.1:8080/ws`。

## 连接示例
- 浏览器端（简化）：
  ```js
  const ws = new WebSocket('ws://127.0.0.1:8080/ws')
  ws.onopen = () => ws.send(JSON.stringify({ type: 'login', content: 'alice' }))
  ws.onmessage = (e) => console.log(JSON.parse(e.data))
  ws.send(JSON.stringify({ type: 'user', content: 'Hello!' }))
  ```

## 目录结构
- `serve/`：服务端源码
  - `cmd/server/`：服务入口
  - `internal/router/`：路由定义（注册 `/ws`）
  - `internal/handler/`：WebSocket 连接升级与处理
  - `internal/logic/`：Hub 与读写协程、广播逻辑
  - `internal/model/`：数据结构定义
  - `internal/util/`：工具函数
- `front/chat-app/`：前端聊天室（Vue 3 + Vite）

## 注意事项
- `Upgrader.CheckOrigin` 返回 `true`，允许任意来源连接，生产环境请按需收紧。
- 服务器监听地址为 `127.0.0.1:8080`，如需外网访问可改为 `0.0.0.0:8080`。
- WebSocket 只支持 TCP；如需 UDP，请另设计协议与服务器实现。

## 许可证
- 未显式声明许可证，如需开源，请补充许可证文件。