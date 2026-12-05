# 星环学院 Orbit Academy

[English](README.md) · **简体中文** · [繁體中文](README.zh-TW.md) · [日本語](README.ja.md)

[![CI](https://github.com/nsgo-dev/orbit-academy-game/actions/workflows/ci.yml/badge.svg)](https://github.com/nsgo-dev/orbit-academy-game/actions/workflows/ci.yml)
[![Pages](https://github.com/nsgo-dev/orbit-academy-game/actions/workflows/pages.yml/badge.svg)](https://github.com/nsgo-dev/orbit-academy-game/actions/workflows/pages.yml)
[![Code: MIT](https://img.shields.io/badge/code-MIT-blue)](LICENSE)
[![Assets: CC BY 4.0](https://img.shields.io/badge/assets-CC%20BY%204.0-lightgrey)](LICENSE-ASSETS.md)

一款以二次元魔法学院为舞台的俯视角竞技场生存游戏。法器会自己环绕着你出击，你只需要走位和冲刺。魔物从四面八方涌来，其他学员也在同一张无尽地图上游荡，捡到的东西会让你的法器越来越强。坚持十分钟，然后迎战最终首领。

**在浏览器里直接玩：https://orbit-academy.nsgo.games**（每次推送到 `main` 都会自动构建）。桌面端和移动端用的是同一份代码，目前还没有发布安装包。

游戏支持英语、简体中文、繁体中文、日语、韩语、西班牙语、巴西葡萄牙语、法语、德语、俄语、意大利语、土耳其语、印度尼西亚语、越南语、泰语和波兰语。首次启动时跟随系统或浏览器的语言，不支持的语言回退到英语；玩家可以在“设置 → 语言”里改选，选择会被保存。整个游戏用 Go 编写，基于 [NSGo](https://github.com/nsgo-dev/nsgo) 及其游戏层 [`nsgo-dev/game`](https://github.com/nsgo-dev/game)。

> 本文译自英文版 [README.md](README.md)，两者不一致时以英文版为准。

![标题画面](docs/screenshots/title-desktop.jpg)

| 激烈的混战 | 最终首领登场 |
| --- | --- |
| ![学院中庭里的战斗](docs/screenshots/fight-desktop.jpg) | ![星蚀巨像登场](docs/screenshots/final-desktop.jpg) |

![手机上两名学员的法器相撞](docs/screenshots/clash-phone.jpg)

## 一局是怎样的

- **你只管走，法器负责打。** 法器环绕在你身边，碰到什么就打什么，并把它击退。开局只有星刃，之后找到新的法器就会加入，最多六个槽位。你唯一的技能是冲刺：每隔几秒一次短促的爆发，用来追上对手或甩开追兵。
- **捡东西。** 符文碎片积满符文槽就给一件法器升级，打开宝箱时游戏暂停，从三项奖励里选一项（一种新法器、已有法器升一级、一种强化道具或被动道具），药水回血，引力护符把附近的掉落物吸过来，四种强化道具会提升你拥有的所有法器，四种被动道具则提升你自己。
- **三个章节。** 学院中庭、魔法森林和水晶遗迹各是一张独立的无尽地图，地面、布局、魔物、时间线和最终首领都不同：越打越碎的史莱姆王、在身边召唤幽灵的孢子女王，以及星蚀巨像。一开始只有学院中庭开放，打败一个章节的最终首领就会解锁下一章，打败星蚀巨像就拯救了学院。越往后的章节越难，得分也越高。
- **走得越远越危险。** 每个章节里，离起点每 1500 个单位就进入一个更高的危险层，共三层：魔物更强，掉落也更好。
- **跟着目标走。** 生命条下方的一行写着下一步要做什么，屏幕边缘的青色箭头指明方向和距离：激活星辉祭坛（站在光圈里顶住一波魔物，之后三选一并获得星辉）、开启封印宝库（击败守护的精英，拿走一大份奖励）、击败一只精英、前往本章第二层，再进入第三层。每完成一个目标都有奖励，跟着它们走，一局大约在第 6 到 7 分钟走到最远的危险层。其他学员也会争抢这些地标，小地图上会标出它们。
- **为最终首领做准备。** 从 8:00 起，界面会倒数本章最终首领降临的时间，并把你的战力和它的推荐战力并排显示。每点亮一座祭坛就多一份星辉，星辉能克制最终首领：一直待在起点附近的一局通常会败给它，跟着目标走的一局胜算更大。
- **每一局都有收获。** 无论输赢，每局都会按存活时间、点亮的祭坛、击败的首领和精英以及通关获得星辉，首次通关还有额外奖励。在商店里用星辉购买永久强化（最大生命、移动速度、伤害、拾取范围，以及多带一件初始武器的先发制人），或解锁另外四名学员作为可玩角色，每人都有专属武器和特性。AI 对手遵守同样的规则：拥有同样的强化和各自角色的特性。
- **其他学员也在玩。** 大约八名 AI 对手会刷怪、追打弱者、躲开强者。两名玩家的法器相碰时会拼刀并互相弹开，但冲刺后的一小会儿能破开对方的防御：想追上逃跑的弱小对手，就靠它。排行榜按得分给所有人排名：存活时间越长、走得越远，得分越高。身边的小地图标出其他学员（按你能否打过上色）、榜首、首领、精英、宝箱和下一片区域的边界。
- **十分钟。** 3:30 之后，魔物潮大约每 75 秒换一批，其间还会有魔物大军包围和带金边的精英魔物（每只必掉宝箱），中途首领在 2:00、4:00、5:45 和 7:30 登场（巨型暗影史莱姆或幽冥领主，登场前 3 秒发出警告，冲撞前会在地上画出冲锋路线）。4:00 起，流星会在每名学员身边的地上落下红圈，要在它爆开前走出去；一直待在原地会激怒魔物群，还会引来追猎的精英，所以构筑再强也得走动。最后两分钟是高潮，10:00 时本章的最终首领会来找你。打败它就算通关，中途倒下则本局结束。结算会显示得分、击倒你的人或魔物、你在学员中的名次和本局构筑；游戏会保留最好的五局成绩，通关的总排在倒下的前面。

### 法器

| | 法器 | 打法 |
| --- | --- | --- |
| <img src="resources/sprites/weapons/star.png" width="36" alt=""> | 星刃 | 小刀刃，轨道近、转得快；开局法器，也是内圈护卫，能扫到贴身的魔物 |
| <img src="resources/sprites/weapons/bubble.png" width="36" alt=""> | 奥术法球 | 大法球，轨道远、转得慢；伤害低，击退强 |
| <img src="resources/sprites/weapons/yoyo.png" width="36" alt=""> | 回旋轮 | 轨道半径一收一放，扫过一整圈环带 |
| <img src="resources/sprites/weapons/lolly.png" width="36" alt=""> | 魔导书 | 沉重的书本，中距离轨道；转得慢、伤害高，命中时轻微震屏 |
| <img src="resources/sprites/weapons/zap.png" width="36" alt=""> | 雷晶 | 慢速环绕的晶体，会电击范围内最近的敌人，并连锁到更多目标 |

每种法器有八个等级，数值表在 [`sim/data.yaml`](sim/data.yaml)。

### 进化

满 8 级的法器集齐对应的催化物（一种被动道具或增益）后即可进化。4:00 起，下一个宝箱的第一张卡就是金框的进化卡；选了别的卡，下一个宝箱还会再出。进化后的法器保留栏位和轨道，并多出一种新的攻击方式，HUD、暂停菜单和结算里都会带一颗金星。能让法器离进化更近一步的卡，角上会画出进化后的法器。其他学生也按同样的规则进化。

| 法器 | 催化物 | 进化为 | 新增的攻击 |
| --- | --- | --- | --- |
| 星刃 | 轻灵羽靴 ×2 | 彗星刃 | 刃片飞向轨道还够不着的怪物，贯穿一整列后飞回 |
| 奥术法球 | 守护盾徽 ×1 | 潮汐法球 | 每 2 秒每颗法球迸出一圈波浪，连最重的精英也能推开 |
| 回旋轮 | 生命护符 ×1 | 引力轮 | 摆到最外侧时停住，把怪物吸过来碾碎 |
| 魔导书 | 再生灵叶 ×1 | 流星魔导书 | 每秒标记范围内最耐打的怪物，砸下一颗流星 |
| 雷晶 | 扩环 ×2 | 风暴雷晶 | 更快、更长的连锁闪电，在击中处留下噼啪作响的电场 |

### 掉落物

| | 掉落物 | 效果 |
| --- | --- | --- |
| <img src="resources/sprites/pickups/candy.png" height="32" alt=""> | 符文碎片 | 符文槽 +1；积满时随机一件未满 8 级的法器 +1 级，每次升级比上一次需要更多碎片 |
| <img src="resources/sprites/pickups/box.png" height="32" alt=""> | 宝箱 | 三选一：一种新法器、一件法器升一级、一种强化道具或被动道具。精英和中途首领会掉落 |
| <img src="resources/sprites/pickups/heart.png" height="32" alt=""> | 治愈药水 | 生命 +40 |
| <img src="resources/sprites/pickups/magnet.png" height="32" alt=""> | 引力护符 | 10 秒内，200 单位内的掉落物都会飞向你 |
| <img src="resources/sprites/pickups/might.png" height="32" alt=""> | 力量结晶 | 所有法器伤害 +15%，最多 6 层 |
| <img src="resources/sprites/pickups/haste.png" height="32" alt=""> | 疾风徽章 | 转速 +10%，最多 5 层 |
| <img src="resources/sprites/pickups/reach.png" height="32" alt=""> | 扩环 | 轨道半径 +8%，最多 5 层 |
| <img src="resources/sprites/pickups/multi.png" height="32" alt=""> | 分身星饰 | 每件法器 +1 个，最多 2 层 |
| <img src="resources/sprites/pickups/vigor.png" height="32" alt=""> | 生命护符 | 生命上限 +8%，最多 3 层 |
| <img src="resources/sprites/pickups/swift.png" height="32" alt=""> | 轻灵羽靴 | 移速 +5%，最多 3 层 |
| <img src="resources/sprites/pickups/guard.png" height="32" alt=""> | 守护盾徽 | 受到的伤害 -3%，最多 3 层 |
| <img src="resources/sprites/pickups/regen.png" height="32" alt=""> | 再生灵叶 | 每秒回复 0.1 生命，最多 4 层 |

强化和被动效果一直持续到你倒下。倒下的玩家会掉落部分法器，其他人可以捡走。

## 操作

| | 键盘 | 手柄 | 触屏 | 鼠标 |
| --- | --- | --- | --- | --- |
| 移动 | WASD 或方向键 | 左摇杆或十字键 | 浮动摇杆：在屏幕左侧任意位置按下拇指 | 按住左键，朝光标方向走 |
| 冲刺 | 空格或 Shift | 下键（South） | 右下角的冲刺按钮 | 右键，或点击法器栏右边的冲刺图标 |
| 暂停、继续 | Esc 或 P | Start | 右上角的暂停按钮 | 右上角的暂停按钮 |
| 法器属性（桌面端） | 1–6 | | | 鼠标悬停在法器栏上 |
| 选择奖励 | 1–3，或方向键加 Enter | 方向键、South | 点按卡片 | 点击卡片 |
| 菜单 | 方向键、Enter 或空格、Backspace | 十字键、下键、右键（South、East） | 点按 | 点击 |

键盘和手柄的按键映射在 `game.yaml` 的输入配置里，触屏摇杆和冲刺按钮在 `ui/controls.touch.yaml`。设置里可以修改排行榜上的名字，调整音乐和音效音量、触屏设备上的震动，以及"减少动态"（其中包括关闭屏幕震动）。

## 在线排行榜

第一次启动时，游戏会请你取一个显示在排行榜上的名字（3–20 个英文字母、数字、`_` 或 `-`），并为它创建一个游客账号；之后的启动会用设备上保存的会话自动登录（保存在钥匙串或系统的安全存储里，网页版保存在浏览器存储里）。每局结束后成绩会提交到两个榜：本周榜（每周一 00:00 UTC 重置）和总榜，结算画面会显示名次。标题画面的"排行榜"显示两个榜的前几名、你的名次和你前后的玩家，名字可以在设置里修改。没有网络时游戏照常可玩：排行榜会显示离线，没能提交的成绩会在下次启动时补交。

服务端是 `cmd/orbit-server`，配置在 `deploy/`；[docs/deploy-server.md](docs/deploy-server.md)（英文）说明如何在一台小型 Linux 虚拟机上配合 Caddy 部署。

## 从源码构建

需要 Go 1.27（见 `go.mod`）。NSGo 和游戏工具都是本模块的 Go tool，克隆下来就能直接用 `go tool nsgo`。只有构建对应平台时才需要该平台的 SDK（macOS 和 iOS 需要 Xcode，Android 需要 Android SDK）。

```sh
go tool nsgo dev                      # 在本机桌面运行，支持热重载
go tool nsgo dev -target web          # 或在浏览器里运行，也可以换成其他平台
go tool nsgo build -target web        # 构建网页版到 dist/
go tool nsgo check                    # 静态检查
go tool nsgo test ./...               # 规则、AI 和画面的测试，无需窗口
go tool game check                    # 检查界面、图集和文件引用
```

`nsgo.yaml` 列出了构建目标（Windows、Linux、Android、网页，以及在 Mac 上的 macOS 和 iOS），`game.yaml` 里是导出预设。

### 测试

所有测试都不需要窗口。除了单元测试，`sim/balance_test.go` 和 `bot/bot_test.go` 会用多个随机种子完整地模拟对局，用具体数字约束游戏手感：第一分钟有多难、屏幕上有多热闹、法器成长多快、一局通常能不能撑到第十分钟、站着不动或在原地打转会不会输、最后几分钟够不够紧张、最终首领被打败的比例。模拟是确定性的，但对初始条件很敏感，在 amd64 和 arm64 上会走出不同的路径，所以 CI 在两种架构上都会跑（Linux 和 macOS）。

`internal/view/` 里的 `TestRenderScreens`（`go tool nsgo test -run TestRenderScreens ./internal/view`）会用 `gametest.RenderOps` 把标题、游戏中、混战、拼刀、小地图、最终首领、通关、暂停菜单、宝箱的三选一和结算画面，按手机（844x390，左侧有刘海）、平板（1180x820）和桌面（1440x900）三种尺寸画到 `.game/shots/` 里。设置 `SHOTS_TEXT=1` 时，如果平台有自己的渲染器，还会额外输出 `*_text.png`，用来显示文字；软件渲染器的位图字体按设计只会用占位方框标出文字位置。本文的截图就是这样生成的。

### 持续集成和部署

- `.github/workflows/ci.yml`：每个 pull request 和每次推送到 `main` 时，在 Linux 和 macOS 上检查、测试和构建，检查网页、Windows 和 Android 目标，并确保 WebAssembly 体积不超过 `benchmarks/web-budget.json`。
- `.github/workflows/pages.yml`：每次推送到 `main` 时构建网页版，发布到 GitHub Pages（orbit-academy.nsgo.games）。

## 目录结构

- `DESIGN.md`：设计约定。规则、数值、界面和资源都写在这里，测试会让代码和它保持一致（例如 `resources/` 下的每个文件都必须登记在里面）。
- `sim/`：游戏规则，纯函数式且确定。`World.Step` 根据每名玩家的一份输入推进一个 1/60 秒的帧；所有可调参数都在 `sim/data.yaml`。
- `bot/`：AI 学员，只根据它们能看到的东西做决定。
- `internal/view/`：画面层，一个包，只导出 `Root`。
  - `game.go`：主循环、输入、各个画面、一局的流程，以及世界里的事件如何变成特效、音效和震动。
  - `camera.go`：跟随主角的镜头，以及世界坐标到画面坐标的投影。
  - `draw.go`、`looks.go`、`fx.go`、`ground.go`：绘制世界（地面、装饰物、学员、魔物、掉落物、环绕的法器、光效），每个实体的动画状态，飞行中的特效，以及每个章节的地面纹理。
  - `view.go`：画布、指针处理、标题画面和浮动摇杆。
  - `ui.go`、`result.go`：HUD 和菜单、结算的数字滚动和暂停菜单也用的构筑显示，由 `gameui` 根据 `ui/*.screen.yaml` 和 `ui/strings.<locale>.yaml`（每种语言一张字符串表，以英语为源）按设备分别布局，并在参考尺寸下检查。
  - `art.go`、`audio.go`、`profile.go`：`resources/` 里的美术和音效，以及保存的设置、已看过的提示和最佳成绩。
  - `online.go`：在线排行榜的界面：取名提示、排行榜画面、设置里的名字和结算时的成绩提交。
- `internal/online/`：游戏一侧的在线客户端：游客账号、名字、提交成绩和读取排行榜。
- `internal/server/`、`cmd/orbit-server/`：在线服务端，把游戏层的账号服务、自托管排行榜和用户名组合在一起；`deploy/` 里是它的配置、systemd 单元和 Caddyfile。
- `main.go`、`project.go`、`files.go`：入口、解析后的 `game.yaml`，以及画面层启动时读取的内嵌数据（`ui/`、图集 JSON、地面纹理）。这些数据放在根目录，因为游戏工具在那里找它们，而 `internal/view/` 里的 `go:embed` 读不到上层目录。
- `ui/`：界面文件、文字表和触屏布局 `ui/controls.touch.yaml`。
- `resources/`、`assets/`：美术和音频，登记在 `DESIGN.md`，来源记录在 `resources/CREDITS.md`。
- `docs/screenshots/`：本文中的图片；`docs/deploy-server.md`：在线服务端的部署说明。

## 当前状态

在桌面端、移动端和网页上，都可以从标题画面一路玩到通关或失败。接下来的工作按里程碑记录在 [issues](https://github.com/nsgo-dev/orbit-academy-game/issues) 里：先做完整的一局（升级三选一、能撑满整局的成长曲线、能看到配装的结算画面），然后是让人想再来一局的理由、更多内容，最后是正式发布。

提交 pull request 之前，请运行 `AGENTS.md` 里的检查命令，并让 `DESIGN.md` 和代码保持一致。

## 许可证

代码采用 MIT 许可证（`LICENSE`）。`resources/` 和 `assets/` 中的美术、动画、音乐和音效采用 CC BY 4.0 许可证（`LICENSE-ASSETS.md`）；它们由 AI 模型生成并经过后期处理，每个文件的生成方式记录在 `resources/CREDITS.md`。
