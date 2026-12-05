# 星環學院 Orbit Academy

[English](README.md) · [简体中文](README.zh-CN.md) · **繁體中文** · [日本語](README.ja.md)

[![CI](https://github.com/nsgo-dev/orbit-academy-game/actions/workflows/ci.yml/badge.svg)](https://github.com/nsgo-dev/orbit-academy-game/actions/workflows/ci.yml)
[![Pages](https://github.com/nsgo-dev/orbit-academy-game/actions/workflows/pages.yml/badge.svg)](https://github.com/nsgo-dev/orbit-academy-game/actions/workflows/pages.yml)
[![Code: MIT](https://img.shields.io/badge/code-MIT-blue)](LICENSE)
[![Assets: CC BY 4.0](https://img.shields.io/badge/assets-CC%20BY%204.0-lightgrey)](LICENSE-ASSETS.md)

一款以動漫風魔法學院為舞台的俯視角競技場生存遊戲。法器會自己環繞著你出擊，你只需要走位和衝刺。魔物從四面八方湧來，其他學員也在同一張無盡地圖上遊蕩，撿到的東西會讓你的法器越來越強。撐過十分鐘，然後迎戰最終頭目。

**在瀏覽器裡直接玩：https://orbit-academy.nsgo.games**（每次推送到 `main` 都會自動建置）。桌面版和行動版用的是同一份程式碼，目前還沒有發布安裝套件。

遊戲支援英語、簡體中文、繁體中文、日語、韓語、西班牙語、巴西葡萄牙語、法語、德語、俄語、義大利語、土耳其語、印尼語、越南語、泰語和波蘭語。首次啟動時跟隨系統或瀏覽器的語言，不支援的語言改用英語；玩家可以在「設定 → 語言」裡改選，選擇會被儲存。整個遊戲以 Go 撰寫，基於 [NSGo](https://github.com/nsgo-dev/nsgo) 及其遊戲層 [`nsgo-dev/game`](https://github.com/nsgo-dev/game)。

> 本文譯自英文版 [README.md](README.md)，兩者不一致時以英文版為準。

![標題畫面](docs/screenshots/title-desktop.jpg)

| 激烈的混戰 | 最終頭目登場 |
| --- | --- |
| ![學院中庭裡的戰鬥](docs/screenshots/fight-desktop.jpg) | ![星蝕巨像登場](docs/screenshots/final-desktop.jpg) |

![手機上兩名學員的法器相撞](docs/screenshots/clash-phone.jpg)

## 一局是怎麼進行的

- **你只管走，法器負責打。** 法器環繞在你身邊，碰到什麼就打什麼，並把它擊退。開局只有星刃，之後找到新的法器就會加入，最多六個欄位。你唯一的技能是衝刺：每隔幾秒一次短促的爆發，用來追上對手或甩開追兵。
- **撿東西。** 符文碎片積滿符文槽就讓一件法器升級，打開寶箱時遊戲暫停，從三項獎勵裡選一項（一種新法器、已有法器升一級、一種強化道具或被動道具），藥水回血，引力護符把附近的掉落物吸過來，四種強化道具會提升你擁有的所有法器，四種被動道具則提升你自己。
- **三個章節。** 學院中庭、魔法森林和水晶遺跡各是一張獨立的無盡地圖，地面、布局、魔物、時間線和最終首領都不同：越打越碎的史萊姆王、在身邊召喚幽靈的孢子女王，以及星蝕巨像。一開始只有學院中庭開放，打敗一個章節的最終首領就會解鎖下一章，打敗星蝕巨像就拯救了學院。越往後的章節越難，得分也越高。
- **走得越遠越危險。** 每個章節裡，離起點每 1500 個單位就進入更高的危險層，共三層：魔物更強，掉落也更好。
- **跟著目標走。** 生命條下方的一行寫著下一步要做什麼，螢幕邊緣的青色箭頭指出方向和距離：啟動星輝祭壇（站在光圈裡頂住一波魔物，之後三選一並獲得星輝）、開啟封印寶庫（擊倒守護的精英，拿走一大份獎勵）、擊倒一隻精英、前往本章第二層，再進入第三層。每完成一個目標都有獎勵，跟著它們走，一局大約在第 6 到 7 分鐘走到最遠的危險層。其他學員也會爭搶這些地標，小地圖上會標出它們。
- **為最終首領做準備。** 從 8:00 起，介面會倒數本章最終首領降臨的時間，並把你的戰力和它的推薦戰力並排顯示。每點亮一座祭壇就多一份星輝，星輝能剋制最終首領：一直待在起點附近的一局通常會敗給它，跟著目標走的一局勝算更大。
- **每一局都有收穫。** 無論輸贏，每局都會按存活時間、點亮的祭壇、擊倒的首領和精英以及通關獲得星輝，首次通關還有額外獎勵。在商店裡用星輝購買永久強化（最大生命、移動速度、傷害、拾取範圍，以及多帶一件初始武器的先發制人），或解鎖另外四名學員作為可玩角色，每人都有專屬武器和特性。AI 對手遵守同樣的規則：擁有同樣的強化和各自角色的特性。
- **其他學員也在玩。** 大約八名 AI 對手會刷怪、追打弱者、避開強者。兩名玩家的法器相碰時會拼刀並互相彈開，但衝刺後的一小段時間能破開對方的防禦：想追上逃跑的弱小對手，就靠它。排行榜依得分為所有人排名：存活越久、走得越遠，得分越高。身邊的小地圖標出其他學員（依你能否打贏上色）、榜首、頭目、精英、寶箱和下一片區域的邊界。
- **十分鐘。** 3:30 之後，魔物潮大約每 75 秒換一批，其間還會有魔物大軍包圍和帶金邊的精英魔物（每隻必掉寶箱），中途首領在 2:00、4:00、5:45 和 7:30 登場（巨型暗影史萊姆或幽冥領主，登場前 3 秒發出警告，衝撞前會在地上畫出衝鋒路線）。4:00 起，流星會在每名學員身邊的地上落下紅圈，要在它爆開前走出去；一直待在原地會激怒魔物群，還會引來追獵的精英，所以構築再強也得走動。最後兩分鐘是高潮，10:00 時本章的最終首領會來找你。打倒它就算通關，中途倒下則本局結束。結算會顯示得分、擊倒你的人或魔物、你在學員中的名次和本局構築；遊戲會保留最好的五局成績，通關的總排在倒下的前面。

### 法器

| | 法器 | 戰鬥方式 |
| --- | --- | --- |
| <img src="resources/sprites/weapons/star.png" width="36" alt=""> | 星刃 | 小刀刃，軌道近、轉得快；開局法器，也是內圈護衛，能掃到貼身的魔物 |
| <img src="resources/sprites/weapons/bubble.png" width="36" alt=""> | 奧術法球 | 大法球，軌道遠、轉得慢；傷害低，擊退強 |
| <img src="resources/sprites/weapons/yoyo.png" width="36" alt=""> | 迴旋輪 | 軌道半徑一收一放，掃過一整圈環帶 |
| <img src="resources/sprites/weapons/lolly.png" width="36" alt=""> | 魔導書 | 沉重的書本，中距離軌道；轉得慢、傷害高，命中時輕微震動畫面 |
| <img src="resources/sprites/weapons/zap.png" width="36" alt=""> | 雷晶 | 慢速環繞的晶體，會電擊範圍內最近的敵人，並連鎖到更多目標 |

每種法器有八個等級，數值表在 [`sim/data.yaml`](sim/data.yaml)。

### 進化

滿 8 級的法器集齊對應的催化物（一種被動道具或增益）後即可進化。4:00 起，下一個寶箱的第一張卡就是金框的進化卡；選了別的卡，下一個寶箱還會再出。進化後的法器保留欄位和軌道，並多出一種新的攻擊方式，HUD、暫停選單和結算裡都會帶一顆金星。能讓法器離進化更近一步的卡，角上會畫出進化後的法器。其他學生也按同樣的規則進化。

| 法器 | 催化物 | 進化為 | 新增的攻擊 |
| --- | --- | --- | --- |
| 星刃 | 輕靈羽靴 ×2 | 彗星刃 | 刃片飛向軌道還搆不著的怪物，貫穿一整列後飛回 |
| 奧術法球 | 守護盾徽 ×1 | 潮汐法球 | 每 2 秒每顆法球迸出一圈波浪，連最重的精英也能推開 |
| 迴旋輪 | 生命護符 ×1 | 引力輪 | 擺到最外側時停住，把怪物吸過來碾碎 |
| 魔導書 | 再生靈葉 ×1 | 流星魔導書 | 每秒標記範圍內最耐打的怪物，砸下一顆流星 |
| 雷晶 | 擴環 ×2 | 風暴雷晶 | 更快、更長的連鎖閃電，在擊中處留下劈啪作響的電場 |

### 掉落物

| | 掉落物 | 效果 |
| --- | --- | --- |
| <img src="resources/sprites/pickups/candy.png" height="32" alt=""> | 符文碎片 | 符文槽 +1；積滿時隨機一件未滿 8 級的法器 +1 級，每次升級比上一次需要更多碎片 |
| <img src="resources/sprites/pickups/box.png" height="32" alt=""> | 寶箱 | 三選一：一種新法器、一件法器升一級、一種強化道具或被動道具。精英和中途首領會掉落 |
| <img src="resources/sprites/pickups/heart.png" height="32" alt=""> | 治癒藥水 | 生命 +40 |
| <img src="resources/sprites/pickups/magnet.png" height="32" alt=""> | 引力護符 | 10 秒內，200 單位內的掉落物都會飛向你 |
| <img src="resources/sprites/pickups/might.png" height="32" alt=""> | 力量結晶 | 所有法器傷害 +15%，最多 6 層 |
| <img src="resources/sprites/pickups/haste.png" height="32" alt=""> | 疾風徽章 | 轉速 +10%，最多 5 層 |
| <img src="resources/sprites/pickups/reach.png" height="32" alt=""> | 擴環 | 軌道半徑 +8%，最多 5 層 |
| <img src="resources/sprites/pickups/multi.png" height="32" alt=""> | 分身星飾 | 每件法器 +1 個，最多 2 層 |
| <img src="resources/sprites/pickups/vigor.png" height="32" alt=""> | 生命護符 | 生命上限 +8%，最多 3 層 |
| <img src="resources/sprites/pickups/swift.png" height="32" alt=""> | 輕靈羽靴 | 移速 +5%，最多 3 層 |
| <img src="resources/sprites/pickups/guard.png" height="32" alt=""> | 守護盾徽 | 受到的傷害 -3%，最多 3 層 |
| <img src="resources/sprites/pickups/regen.png" height="32" alt=""> | 再生靈葉 | 每秒回復 0.1 生命，最多 4 層 |

強化和被動效果會持續到你倒下。倒下的玩家會掉落部分法器，其他人可以撿走。

## 操作

| | 鍵盤 | 手把 | 觸控 | 滑鼠 |
| --- | --- | --- | --- | --- |
| 移動 | WASD 或方向鍵 | 左搖桿或十字鍵 | 浮動搖桿：在螢幕左側任意位置按下拇指 | 按住左鍵，朝游標方向走 |
| 衝刺 | 空白鍵或 Shift | 下鍵（South） | 右下角的衝刺按鈕 | 右鍵，或點擊法器欄右邊的衝刺圖示 |
| 暫停、繼續 | Esc 或 P | Start | 右上角的暫停按鈕 | 右上角的暫停按鈕 |
| 法器屬性（桌面版） | 1–6 | | | 滑鼠停在法器欄上 |
| 選擇獎勵 | 1–3，或方向鍵加 Enter | 方向鍵、South | 點選卡片 | 點擊卡片 |
| 選單 | 方向鍵、Enter 或空白鍵、Backspace | 十字鍵、下鍵、右鍵（South、East） | 點按 | 點擊 |

鍵盤和手把的按鍵對應在 `game.yaml` 的輸入設定裡，觸控搖桿和衝刺按鈕在 `ui/controls.touch.yaml`。設定中可以修改排行榜上的名字，調整音樂和音效音量、觸控裝置上的震動，以及「減少動態效果」（其中包括關閉畫面震動）。

## 線上排行榜

第一次啟動時，遊戲會請你取一個顯示在排行榜上的名字（3–20 個英文字母、數字、`_` 或 `-`），並為它建立一個訪客帳號；之後的啟動會用裝置上保存的工作階段自動登入（保存在鑰匙圈或系統的安全儲存區，網頁版保存在瀏覽器儲存空間）。每局結束後成績會提交到兩個榜：本週榜（每週一 00:00 UTC 重置）和總榜，結算畫面會顯示名次。標題畫面的「排行榜」顯示兩個榜的前幾名、你的名次和你前後的玩家，名字可以在設定裡修改。沒有網路時遊戲照常可玩：排行榜會顯示離線，沒能提交的成績會在下次啟動時補交。

伺服器是 `cmd/orbit-server`，設定在 `deploy/`；[docs/deploy-server.md](docs/deploy-server.md)（英文）說明如何在一台小型 Linux 虛擬機上搭配 Caddy 部署。

## 從原始碼建置

需要 Go 1.27（見 `go.mod`）。NSGo 和遊戲工具都是本模組的 Go tool，複製儲存庫後就能直接使用 `go tool nsgo`。只有建置對應平台時才需要該平台的 SDK（macOS 和 iOS 需要 Xcode，Android 需要 Android SDK）。

```sh
go tool nsgo dev                      # 在本機桌面執行，支援熱重載
go tool nsgo dev -target web          # 或在瀏覽器裡執行，也可以換成其他平台
go tool nsgo build -target web        # 建置網頁版到 dist/
go tool nsgo check                    # 靜態檢查
go tool nsgo test ./...               # 規則、AI 和畫面的測試，不需要視窗
go tool game check                    # 檢查介面、圖集和檔案參照
```

`nsgo.yaml` 列出建置目標（Windows、Linux、Android、網頁，以及在 Mac 上的 macOS 和 iOS），`game.yaml` 則是匯出預設。

### 測試

所有測試都不需要視窗。除了單元測試之外，`sim/balance_test.go` 和 `bot/bot_test.go` 會用多個隨機種子完整模擬對局，用具體數字約束遊戲手感：第一分鐘有多難、畫面上有多熱鬧、法器成長多快、一局通常能不能撐到第十分鐘、站著不動或在原地打轉會不會輸、最後幾分鐘夠不夠緊張、最終頭目被打倒的比例。模擬是確定性的，但對初始條件非常敏感，在 amd64 和 arm64 上會走出不同的路徑，所以 CI 在兩種架構上都會執行（Linux 和 macOS）。

`internal/view/` 裡的 `TestRenderScreens`（`go tool nsgo test -run TestRenderScreens ./internal/view`）會用 `gametest.RenderOps` 把標題、遊戲中、混戰、拼刀、小地圖、最終頭目、通關、暫停選單、寶箱的三選一和結算畫面，依手機（844x390，左側有瀏海）、平板（1180x820）和桌面（1440x900）三種尺寸繪製到 `.game/shots/`。設定 `SHOTS_TEXT=1` 時，若平台有自己的繪製器，還會額外輸出 `*_text.png` 來顯示文字；軟體繪製器的點陣字型依設計只會用佔位方框標出文字位置。本文的截圖就是這樣產生的。

### 持續整合與部署

- `.github/workflows/ci.yml`：每個 pull request 和每次推送到 `main` 時，在 Linux 和 macOS 上檢查、測試和建置，檢查網頁、Windows 和 Android 目標，並確保 WebAssembly 大小不超過 `benchmarks/web-budget.json`。
- `.github/workflows/pages.yml`：每次推送到 `main` 時建置網頁版，發布到 GitHub Pages（orbit-academy.nsgo.games）。

## 目錄結構

- `DESIGN.md`：設計約定。規則、數值、介面和資源都寫在這裡，測試會讓程式碼與它保持一致（例如 `resources/` 下的每個檔案都必須登記在裡面）。
- `sim/`：遊戲規則，純粹且具確定性。`World.Step` 依每名玩家的一份輸入推進一個 1/60 秒的畫格；所有可調參數都在 `sim/data.yaml`。
- `bot/`：AI 學員，只根據它們看得到的東西做決定。
- `internal/view/`：畫面層，一個套件，只匯出 `Root`。
  - `game.go`：主迴圈、輸入、各個畫面、一局的流程，以及世界中的事件如何變成特效、音效和震動。
  - `camera.go`：跟隨主角的鏡頭，以及世界座標到畫面座標的投影。
  - `draw.go`、`looks.go`、`fx.go`、`ground.go`：繪製世界（地面、裝飾物、學員、魔物、掉落物、環繞的法器、光效）、每個實體的動畫狀態、飛行中的特效，以及每個章節的地面紋理。
  - `view.go`：畫布、指標處理、標題畫面和浮動搖桿。
  - `ui.go`、`result.go`：HUD 和選單、結算的數字滾動和暫停選單也用的構築顯示，由 `gameui` 依 `ui/*.screen.yaml` 和 `ui/strings.<locale>.yaml`（每種語言一張字串表，以英語為來源）為各類裝置分別排版，並在參考尺寸下檢查。
  - `art.go`、`audio.go`、`profile.go`：`resources/` 裡的美術和音效，以及儲存的設定、已看過的提示和最佳成績。
  - `online.go`：線上排行榜的介面：取名提示、排行榜畫面、設定裡的名字和結算時的成績提交。
- `internal/online/`：遊戲端的線上用戶端：訪客帳號、名字、提交成績和讀取排行榜。
- `internal/server/`、`cmd/orbit-server/`：線上伺服器，把遊戲層的帳號服務、自架排行榜和使用者名稱組合在一起；`deploy/` 裡是它的設定、systemd 單元和 Caddyfile。
- `main.go`、`project.go`、`files.go`：進入點、解析後的 `game.yaml`，以及畫面層啟動時讀取的內嵌資料（`ui/`、圖集 JSON、地面紋理）。這些資料放在根目錄，因為遊戲工具會在那裡找它們，而 `internal/view/` 裡的 `go:embed` 讀不到上層目錄。
- `ui/`：介面檔案、文字表和觸控排版 `ui/controls.touch.yaml`。
- `resources/`、`assets/`：美術和音訊，登記在 `DESIGN.md`，來源記錄在 `resources/CREDITS.md`。
- `docs/screenshots/`：本文中的圖片；`docs/deploy-server.md`：線上伺服器的部署說明。

## 目前狀態

在桌面版、行動版和網頁上，都可以從標題畫面一路玩到通關或失敗。接下來的工作依里程碑記錄在 [issues](https://github.com/nsgo-dev/orbit-academy-game/issues) 中：先做出完整的一局（升級三選一、能撐滿整局的成長曲線、能看到配裝的結算畫面），接著是讓人想再來一局的理由、更多內容，最後是正式發布。

送出 pull request 之前，請執行 `AGENTS.md` 裡的檢查指令，並讓 `DESIGN.md` 與程式碼保持一致。

## 授權

程式碼採用 MIT 授權（`LICENSE`）。`resources/` 和 `assets/` 中的美術、動畫、音樂和音效採用 CC BY 4.0 授權（`LICENSE-ASSETS.md`）；它們由 AI 模型產生並經過後製，每個檔案的產生方式記錄在 `resources/CREDITS.md`。
