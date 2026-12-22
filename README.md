# mg

一个基于 [MyGo](https://github.com/egoist/mygo) 的桌面应用最小示例：**Go 写后端与窗口逻辑，Vue 3 + TypeScript + Vite 写前端页面**，页面运行在系统 WebView 中。

项目当前是一个跑通链路的 Demo，演示了三件事：

- Go 方法绑定到前端（`Native.Hello` → `Native.hello(name)`）
- Go 定时向前端推送事件（每秒发送一个递增整数，前端实时显示）
- 窗口生命周期控制（`Hidden: true` + `OnReadyToShow(win.Show)`，避免白屏闪现）

## 技术栈

| 部分       | 技术                                              |
| ---------- | ------------------------------------------------- |
| 应用框架   | MyGo `v1.0.0-beta.14`（`github.com/egoist/mygo`） |
| 前端       | Vue `3.5` + TypeScript + Vite `8`                 |
| 运行时桥接 | `mygo-runtime`（页面内注入 `window.mygo`）        |
| 构建/脚本  | Bun（`package.json` scripts 里调用 `bun run`）    |
| Go         | `go 1.27.5`                                       |

## 环境要求

- [Go](https://go.dev/dl/)（编译应用本体需要）
- [Bun](https://bun.sh/)（可选，也可自行改用 npm/pnpm，但 `mygo.config.ts` 里的命令写的是 `bun run`）
- 依赖已声明在 `package.json`，安装即可：

```sh
bun install
```

可用以下命令检查本机环境是否就绪：

```sh
bunx mygo doctor    # 检查缺少哪些构建/设备依赖
bunx mygo devices   # 列出可用的模拟器/真机（移动端调试用）
```

### Linux 依赖

在 Linux 上运行/构建桌面应用需要 GTK 4 与 WebKitGTK 6.0，Debian / Ubuntu 系列先安装：

```sh
sudo apt update
sudo apt install -y libgtk-4-1 libwebkitgtk-6.0-4
```

其他发行版的包名类似（Fedora：`gtk4`、`webkitgtk6.0`；Arch：`gtk4`、`webkitgtk-6.0`），以各发行版实际包名为准。

## 快速开始

```sh
# 1. 安装依赖
bun install

# 2. 启动桌面应用（带热更新）
bun run dev

# 3. 打包生产版本，产物在 build/<平台-架构>/
bun run build
```

> `bun run dev` 会执行 `mygo dev`：先按 `mygo.config.ts` 启动前端开发服务器（`http://localhost:5173`），再加载到桌面窗口里，改 Vue 代码会自动刷新。

### 常用脚本

| 脚本                  | 实际命令                     | 说明                                                                                                    |
| --------------------- | ---------------------------- | ------------------------------------------------------------------------------------------------------- |
| `bun run dev`         | `mygo dev`                   | 桌面端开发模式，热更新                                                                                  |
| `bun run dev:web`     | `vite`                       | 只在浏览器里调前端（`http://localhost:5173`）；注意浏览器中 `isMyGo()` 为 `false`，Go 绑定调用会 reject |
| `bun run dev:ios`     | `mygo dev -platform ios`     | iOS 模拟器/真机运行                                                                                     |
| `bun run dev:android` | `mygo dev -platform android` | Android 模拟器/真机运行                                                                                 |
| `bun run g`           | `mygo generate`              | 根据 Go 侧绑定重新生成 `src/bindings.ts`                                                                |
| `bun run tc`          | `tsc --noEmit`               | TypeScript 类型检查                                                                                     |
| `bun run build`       | `mygo build`                 | 打包桌面应用（内嵌前端产物到 `dist`）                                                                   |
| `bun run build:web`   | `tsc --noEmit && vite build` | 仅构建前端静态资源到 `dist/`                                                                            |

## 项目结构

```
mg/
├── main.go                  # Go 入口：绑定服务、创建窗口、发送事件、启动应用
├── go.mod / go.sum          # Go 模块定义（module mg）
├── mygo.config.ts           # MyGo 应用配置（名称、标识、开发/构建命令、输出目录等）
├── package.json             # 前端依赖与脚本
├── vite.config.ts           # Vite 配置（端口 5173，忽略 .mygo/build 监听）
├── tsconfig.json            # TypeScript 配置（strict）
├── index.html               # 页面入口，挂载 #app
├── resources/
│   └── icon.png             # 应用图标
├── src/
│   ├── main.ts              # 创建并挂载 Vue 应用
│   ├── App.vue              # 示例界面：展示事件值 + 调用 Go 方法
│   ├── bindings.ts          # 由 `mygo generate` 生成，请勿手改
│   ├── env.d.ts             # *.vue 模块声明
│   └── assets/css/base.css  # 全局样式与字体（vfonts）
├── .agents/ .claude/        # 给 AI 编码助手用的 mygo-skills 指引
├── build/                   # mygo build 产物（已忽略）
├── dist/                    # 前端构建产物（已忽略）
└── .mygo/                   # mygo dev 运行期文件（已忽略）
```

## 代码怎么跑起来的

### 1. Go 侧：`main.go`

```go
type Native struct{}

func (*Native) Hello(name string) string {
    return fmt.Sprintf("hello, %s", name)
}

var Fuck = mygo.NewEvent[any]("fuck")
```

- `mygo.Bind(&Native{})` 把 `Native` 的方法注册成可被前端调用的服务，方法名会导出为 `Native.Hello`。
- `mygo.NewEvent[any]("fuck")` 定义一个从 Go 发往前端的事件（示例事件名，可按需改成更有语义的名字）。
- `mygo.App.WhenReady` 在应用就绪后创建窗口：
  - 标题「测试窗口」，尺寸 640×480，`StateKey: "main"`（用于记忆窗口状态），`URL: "/"` 加载前端首页；
  - `Hidden: true` 先隐藏，等 `OnReadyToShow` 触发后再 `Show`，避免加载期间闪白；
  - 另起 goroutine 每秒 `Fuck.Emit(win, i)` 推送一个递增的 `i`。
- `mygo.App.Run()` 阻塞运行应用。

### 2. 绑定生成：`src/bindings.ts`

该文件由 `mygo generate` 根据 Go 侧代码自动生成，**不要手动修改**。结构很简单：

```ts
export const Native = {
  hello: bind<[string], string>('Native.Hello', (name: string) => [name]),
} as const

export const events = {
  fuck: event<unknown>('fuck'),
} as const
```

改动了 Go 的绑定方法或事件后，重新执行 `bun run g` 即可同步类型。

### 3. 前端侧：`src/App.vue`

```ts
events.fuck.on(i => {
  state.i = i
}) // 订阅 Go 推送的事件
alert(await Native.hello(state.name)) // 调用 Go 方法
```

页面里除了生成的绑定，还可以直接从 `mygo-runtime` 引入窗口/平台能力，例如 `currentWindow`、`isMyGo()`、`runtime()`，以及流式的 `Channel` / `Source`（见 `node_modules/mygo-runtime/README.md`）。

## 配置说明：`mygo.config.ts`

| 字段           | 当前值                  | 含义                                    |
| -------------- | ----------------------- | --------------------------------------- |
| `name`         | `mg`                    | 应用名                                  |
| `identifier`   | `com.example.mg`        | 应用标识（打包/发布用，正式项目记得改） |
| `version`      | `0.1.0`                 | 应用版本                                |
| `devUrl`       | `http://localhost:5173` | `mygo dev` 加载的地址，与 Vite 端口一致 |
| `devCommand`   | `bun run dev:web`       | 开发时启动前端的命令                    |
| `buildCommand` | `bun run build:web`     | 打包时构建前端的命令                    |
| `frontendDist` | `dist`                  | 前端产物目录，打包时内嵌进应用          |
| `bindings`     | `src/bindings.ts`       | 生成绑定的输出路径                      |
| `out`          | `build`                 | 应用打包输出目录                        |

iOS / Android 真机或商店发布所需的签名、权限配置（`ios` / `android` 字段）目前未填写，见文件内注释。

## 开发流程小结

1. 在 `main.go` 里改/加 Go 服务方法或事件；
2. 运行 `bun run g` 重新生成 `src/bindings.ts`；
3. 在 `src/App.vue` 等 Vue 组件里调用绑定；
4. `bun run dev` 看效果，`bun run tc` 做类型检查，`bun run build` 出包。

更多框架用法与 Agent 指引可查看：`./node_modules/.bin/mygo skills`（`mygo skills get <name>` 查看具体篇目）。
