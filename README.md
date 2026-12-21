# 词迹 WordRec · 背单词网站

采用 **React + TypeScript (Vite)** 前端（可直接部署到 **Cloudflare Pages**）+ **Go (Gin)** 后端 + **SQLite (`modernc.org/sqlite`, WAL 模式)** 数据库（零外部数据库进程，非常适合 **2G + 30G DMIT VPS**）。

## 目录结构（遵循 `go-python-struct` 规范）

```text
backend/
├── cmd/server/main.go         # 程序入口
├── common/
│   ├── crypto/                # 加盐哈希 & 随机邀请码
│   ├── httpx/                 # 统一 JSON 响应
│   └── timeutil/              # UTC 时间工具
├── internal/
│   ├── app/                   # 配置、SQLite 迁移/种子数据、Gin 路由
│   ├── auth/                  # 登录、邀请码注册、JWT、登录日志
│   ├── words/                 # 单词查询筛选、CSV/JSON 导入（词性严格校验）
│   ├── study/                 # 背单词会话、记录表、错题本
│   ├── teacher/               # 学生情况、批量邀请码（12h）、分配任务
│   └── admin/                 # 权限管理、重置记录、登录监控（不看答题详情）
└── go.mod

frontend/
└── src/
    ├── api/client.ts          # API 类型与请求封装
    ├── context/AuthContext.tsx
    ├── components/            # Layout、ProtectedRoute
    └── pages/                 # Login / StudentHome / Study / Mistakes / Words / Teacher / Admin
```

## 默认测试账号（首次启动自动初始化）

| 角色 | 账号 | 密码 | 说明 |
| --- | --- | --- | --- |
| 管理员 (`admin`) | `admin` | `admin123456` | 统一管理、权限给予、重置记录、登录监控（不看答题详情） |
| 老师 (`mini-admin`) | `teacher` | `teacher123456` | 查看学生情况、导入单词、分配任务、批量生成邀请码 |

> 学生账号需由老师在「老师工作台 → 邀请码管理」中批量生成 8 位随机邀请码（12 小时有效、用完即过期）后，在登录页切换到「邀请码注册」自行注册。

## 单词导入格式（`POST /api/teacher/words/import`）

- **CSV**：每行 `word,trans`（可选表头 `word,trans`）
- **JSON**：`{"word": "n. 释义", "abandon": "v. 放弃"}`
- 支持网页粘贴或上传 `.csv` / `.json` 文件。
- **词性校验**：`trans` 必须包含带空格的词性标记（如 `n. `、`v. `、`adj. `、`adv. `、`conj. `、`pron. `、`prep. `），否则自动拒收并在返回结果的 `rejected` 列表中说明原因。

## 本地运行

### 1. 启动后端

```powershell
cd backend
go run ./cmd/server
```

默认监听 `:8080`，SQLite 数据保存在 `backend/data/wordrec.db`（首次启动会自动写入 24 个示例单词）。

### 2. 启动前端

```powershell
cd frontend
npm install
npm run dev
```

打开 `http://localhost:5173`，Vite 会自动把 `/api` 代理到 `http://localhost:8080`。

## 部署建议（DMIT + Cloudflare Pages）

### 后端（DMIT 2G+30G）

```bash
cd backend
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o wordrec-server ./cmd/server
```

上传 `wordrec-server` 到服务器，设置环境变量（参考 `backend/.env.example`，务必修改 `JWT_SECRET`、`ADMIN_PASSWORD`、`ALLOWED_ORIGIN`），配合 `systemd` 或 `screen` 运行，并用 Nginx / Caddy 反代 HTTPS 到 `8080`。备份时只需定期备份 `data/wordrec.db`。

### 前端（Cloudflare Pages）

1. 在 Cloudflare Pages 导入仓库，根目录选择 `frontend`。
2. 构建命令：`npm run build`，输出目录：`dist`。
3. 添加环境变量：`VITE_API_BASE=https://你的后端API域名`。
4. `public/_redirects` 已包含 SPA 路由回退规则。
