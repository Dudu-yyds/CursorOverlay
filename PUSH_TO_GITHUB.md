# 推送到 GitHub —— 操作清单

准备工作已经全部做完，本地仓库、首次提交、截图、License、CI 都就位。
你只需要做下面 3 步（约 3 分钟），然后跑一条命令。

---

## 第 0 步（可选）：改掉占位署名

首次提交用的是占位署名 `CursorOverlay Dev <dev@users.noreply.github.com>`。
想换成你自己的名字，在本目录终端执行：

```powershell
git config user.name  "你的名字"
git config user.email "你的邮箱或 12345+用户名@users.noreply.github.com"
git commit --amend --reset-author --no-edit
```

（不改也能推，只是 GitHub 上提交不会挂到你的头像下。）

---

## 第 1 步：在 GitHub 建一个空仓库

打开 <https://github.com/new>

- **Repository name**：`CursorOverlay`（想叫别的也行，后面地址跟着改）
- **Description**：`Windows 鼠标悬浮准星/圆环工具 · Go + Win32 · 单文件绿色版`
- 可见性：**Public**（想私有就选 Private，功能上没有区别）
- ⚠️ **不要**勾选 "Add a README file"、".gitignore"、"license" —— 本地已经有了，勾了会冲突
- 点 **Create repository**

建好后页面上会显示仓库地址，形如：

```
https://github.com/你的用户名/CursorOverlay.git
```

---

## 第 2 步：推送

在本目录（`D:\DS工作区\CursorOverlay`）打开 PowerShell，执行：

```powershell
.\push.ps1 -Repo https://github.com/你的用户名/CursorOverlay.git
```

首次推送会弹出 **GitHub 登录窗口**（Git Credential Manager），登录并授权一次即可，凭据会被保存。
推送成功后 `push.ps1` 会打印仓库地址。

> 如果脚本因执行策略被拦（`无法加载文件 ... 未数字签名`），改用：
> ```powershell
> powershell -ExecutionPolicy Bypass -File .\push.ps1 -Repo https://github.com/你的用户名/CursorOverlay.git
> ```
>
> 或者不用脚本，手动三条命令：
> ```powershell
> git remote add origin https://github.com/你的用户名/CursorOverlay.git
> git branch -M main
> git push -u origin main
> ```

---

## 第 3 步（可选）：发布可执行文件

仓库里**不包含** exe（`.gitignore` 已排除），推荐用 GitHub Releases 挂二进制：

1. 本地已有编译好的 `CursorOverlay.exe`（本目录下），或跑一次 `build.bat` 重新生成。
2. 在仓库页面 → 右侧 **Releases** → **Create a new release**
3. Tag 填 `v4.0`，标题随便写，把 `CursorOverlay.exe` 拖进附件区，发布。

另外仓库带了 GitHub Actions（`.github/workflows/build.yml`）：
每次 push 都会自动 `go vet` + `gofmt` 检查 + 交叉编译，
产物在 Actions → 对应 run → Artifacts 里下载；
打 `v*` 标签时会自动把 exe 挂到 Release 上。

---

## 当前仓库里有什么

```
.gitattributes          统一 LF，bat 保持 CRLF
.gitignore              排除 *.exe / 编辑器临时文件
LICENSE                 MIT
README.md               带截图徽章式说明（编译/使用/自启/技术要点/FAQ）
build.bat               一键编译
push.ps1                本目录的推送脚本
docs/                   README 用的两张设置面板截图
.github/workflows/      自动构建 CI
src/                    entry.go / main.go / overlay.go / settings.go / go.mod
```

首次提交：`3da9d75 feat: CursorOverlay v4 - Windows 鼠标悬浮准星/圆环工具`（12 个文件，3230 行）

## 需要我接手的话

把仓库地址（和想要的署名）发我，我可以直接执行 `git remote add` + `git push`。
如果推送时卡在认证，也可以给我一个 **Fine-grained Personal Access Token**
（GitHub → Settings → Developer settings → Personal access tokens → Fine-grained，
只勾选该仓库的 `Contents: Read and write`），我用它推，推完你把 token 删掉即可。