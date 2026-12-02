# 星環学院 Orbit Academy

[English](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · **日本語**

[![CI](https://github.com/nsgo-dev/orbit-academy-game/actions/workflows/ci.yml/badge.svg)](https://github.com/nsgo-dev/orbit-academy-game/actions/workflows/ci.yml)
[![Pages](https://github.com/nsgo-dev/orbit-academy-game/actions/workflows/pages.yml/badge.svg)](https://github.com/nsgo-dev/orbit-academy-game/actions/workflows/pages.yml)
[![Code: MIT](https://img.shields.io/badge/code-MIT-blue)](LICENSE)
[![Assets: CC BY 4.0](https://img.shields.io/badge/assets-CC%20BY%204.0-lightgrey)](LICENSE-ASSETS.md)

アニメ調の魔法学院を舞台にした、見下ろし型のアリーナ・サバイバルゲームです。武器は自動であなたの周りを回って攻撃するので、あなたは移動とダッシュをするだけ。四方から魔物の群れが押し寄せ、ほかの学生たちも同じ果てのないマップを歩き回ります。拾ったアイテムで武器はどんどん強くなります。15 分生き延びたら、最後のボスとの決戦です。

**ブラウザですぐに遊べます：https://orbit-academy.nsgo.games**（`main` へのプッシュごとに自動ビルド）。デスクトップ版とモバイル版も同じコードから作られますが、配布パッケージはまだありません。

ゲームは英語、簡体字中国語、繁体字中国語、日本語、韓国語、スペイン語、ブラジルポルトガル語、フランス語、ドイツ語、ロシア語、イタリア語、トルコ語、インドネシア語、ベトナム語、タイ語、ポーランド語に対応しています。初回起動時はシステムまたはブラウザーの言語に合わせ、対応していない言語では英語になります。「設定 → 言語」で選び直すことができ、選択は保存されます。ゲームはすべて Go で書かれており、[NSGo](https://github.com/nsgo-dev/nsgo) とそのゲーム層 [`nsgo-dev/game`](https://github.com/nsgo-dev/game) を使っています。

> この文書は英語版の [README.md](README.md) の翻訳です。内容が食い違う場合は英語版が正となります。

![タイトル画面](docs/screenshots/title-desktop.jpg)

| 乱戦 | 最終ボスの登場 |
| --- | --- |
| ![学院の中庭での戦闘](docs/screenshots/fight-desktop.jpg) | ![星蝕の巨像の登場](docs/screenshots/final-desktop.jpg) |

![スマートフォンで 2 人の学生の武器がぶつかり合う様子](docs/screenshots/clash-phone.jpg)

## 1 回のプレイの流れ

- **歩くだけ、攻撃は武器まかせ。** 武器はあなたの周りを回り、触れたものに攻撃してノックバックさせます。最初は星刃だけですが、新しい武器を見つけるたびに加わり、最大 6 スロットまで持てます。唯一のスキルはダッシュ：数秒ごとに使える短い加速で、ライバルに追いついたり振り切ったりできます。
- **アイテムを拾う。** ルーンの欠片はゲージを満たして武器のレベルを上げ、宝箱を開けるとゲームが止まり、3 つの報酬（新しい武器、持っている武器のレベル +1、強化アイテムかパッシブアイテム）から 1 つを選べます。ポーションで回復し、引力の護符は周りのアイテムを引き寄せ、4 種類の強化アイテムは持っている武器すべてを、4 種類のパッシブアイテムはあなた自身を強くします。
- **遠くへ行くほど危険に。** マップに果てはありません。スタート地点から 1500 単位ごとに危険度が上がり、学院の中庭、魔法の森、水晶の遺跡と進んでいきます。魔物は強くなり、ドロップも良くなります。
- **目標を追う。** 体力ゲージの下の一行が次にやることを示し、画面の端のシアンの矢印が方向と距離を指します。星輝の祭壇（星辉祭坛。光の輪の中で魔物の波に耐えると、3 つから 1 つ報酬を選べて星輝も得られます）を灯す、封印の宝庫（封印宝库。守護のエリートを倒すと大きな報酬）を開ける、エリートを倒す、魔法の森へ、そして水晶の遺跡へ。目標をこなすたびに報酬が落ち、たどっていくと 10〜12 分ごろには最も遠いエリアに着きます。ほかの生徒もランドマークを奪い合い、ミニマップにも表示されます。
- **最終ボスに備える。** 13:00 から画面は星蝕の巨像の到来までをカウントダウンし、あなたの戦力を巨像の推奨戦力と並べて表示します。祭壇を灯すたびに星輝が増え、巨像によく効きます。中庭にとどまったランはたいてい巨像に敗れ、目標を追ったランはたいてい勝ちます。
- **ほかの学生もプレイしています。** 約 8 人の AI のライバルが魔物を狩り、弱い相手を追い、強い相手からは逃げます。2 人の武器が触れ合うと打ち合って弾かれますが、ダッシュした直後の一瞬だけは相手のガードを破れます。逃げる格下のライバルを捕まえるにはこれが決め手です。ランキングは全員をスコアで並べます。生き延びた時間が長く、遠くまで進んでいるほどスコアは高くなります。周囲のミニマップには、勝てるかどうかで色分けしたほかの学生、首位、ボス、エリート、宝箱、次のエリアの境目が映ります。
- **15 分。** 4:30 以降、魔物の群れは 2 分ごとに顔ぶれが変わり、その合間には魔物の大群による包囲や、金色の縁取りをしたエリート（必ず宝箱を落とします）が現れ、3 分ごとに中ボス（巨大シャドウスライムか幽冥の領主。登場の 3 秒前に警告が出て、突進の前には地面にその進路を描きます）がやって来ます。15:00 になると星蝕の巨像（星蚀巨像）があなたを狙ってやって来ます。倒せばクリア、途中で倒れればそこで終了です。リザルトにはスコア、あなたを倒した相手、学生の中での順位、今回のビルドが表示されます。ベスト 5 の記録が残り、クリアした回は倒れた回より常に上に並びます。

### 武器

| | 武器 | 戦い方 |
| --- | --- | --- |
| <img src="resources/sprites/weapons/star.png" width="36" alt=""> | 星刃 | 近くを速く回る小さな刃。最初の武器で、密着した魔物も切り払う内側の守り |
| <img src="resources/sprites/weapons/bubble.png" width="36" alt=""> | 奥術法球 | 遠くをゆっくり回る大きな魔法の球。ダメージは低いがノックバックが強い |
| <img src="resources/sprites/weapons/yoyo.png" width="36" alt=""> | 回旋輪 | 軌道の半径が伸び縮みし、輪状の帯を一掃するチャクラム |
| <img src="resources/sprites/weapons/lolly.png" width="36" alt=""> | 魔導書 | 中距離を回る重い本。遅いが高ダメージで、当たると画面が少し揺れる |
| <img src="resources/sprites/weapons/zap.png" width="36" alt=""> | 雷晶 | ゆっくり回る結晶。範囲内で最も近い敵に電撃を放ち、さらに連鎖する |

どの武器にも 8 段階のレベルがあり、数値表は [`sim/data.yaml`](sim/data.yaml) にあります。

### アイテム

| | アイテム | 効果 |
| --- | --- | --- |
| <img src="resources/sprites/pickups/candy.png" height="32" alt=""> | ルーンの欠片（符文碎片） | ゲージ +1。満タンでレベル 8 未満の武器をランダムに 1 つ +1 レベル。レベルが上がるほど必要な欠片が増える |
| <img src="resources/sprites/pickups/box.png" height="32" alt=""> | 宝箱 | 3 つから 1 つを選ぶ：新しい武器、武器のレベル +1、強化アイテムかパッシブアイテム。エリートと中ボスが落とします |
| <img src="resources/sprites/pickups/heart.png" height="32" alt=""> | 治癒のポーション（治愈药水） | HP +30 |
| <img src="resources/sprites/pickups/magnet.png" height="32" alt=""> | 引力の護符（引力护符） | 10 秒間、200 単位以内のアイテムが飛んでくる |
| <img src="resources/sprites/pickups/might.png" height="32" alt=""> | 力の結晶（力量结晶） | 全武器のダメージ +15%、最大 6 スタック |
| <img src="resources/sprites/pickups/haste.png" height="32" alt=""> | 疾風の徽章（疾风徽章） | 回転速度 +10%、最大 5 スタック |
| <img src="resources/sprites/pickups/reach.png" height="32" alt=""> | 拡環（扩环） | 軌道の半径 +8%、最大 5 スタック |
| <img src="resources/sprites/pickups/multi.png" height="32" alt=""> | 分身の星飾り（分身星饰） | 全武器の数 +1、最大 2 スタック |
| <img src="resources/sprites/pickups/vigor.png" height="32" alt=""> | 生命の護符（生命护符） | 最大 HP +8%、最大 3 スタック |
| <img src="resources/sprites/pickups/swift.png" height="32" alt=""> | 軽やかな羽靴（轻灵羽靴） | 移動速度 +5%、最大 3 スタック |
| <img src="resources/sprites/pickups/guard.png" height="32" alt=""> | 守護の盾章（守护盾徽） | 受けるダメージ -3%、最大 3 スタック |
| <img src="resources/sprites/pickups/regen.png" height="32" alt=""> | 再生の霊葉（再生灵叶） | 毎秒 HP 0.1 回復、最大 4 スタック |

強化とパッシブは倒れるまで続きます。倒れたプレイヤーは武器の一部を落とし、ほかのプレイヤーが拾えます。

## 操作

| | キーボード | ゲームコントローラー | タッチ | マウス |
| --- | --- | --- | --- | --- |
| 移動 | WASD または矢印キー | 左スティックまたは十字キー | フローティングジョイスティック：画面左側のどこにでも親指を置く | 左ボタンを押したままカーソルの方向へ歩く |
| ダッシュ | Space または Shift | South | 右下のダッシュボタン | 右ボタン、または武器スロット右のダッシュアイコンをクリック |
| 一時停止・再開 | Esc または P | Start | 右上の一時停止ボタン | 右上の一時停止ボタン |
| 武器の詳細（デスクトップ） | 1–6 | | | 武器スロットにカーソルを合わせる |
| 報酬を選ぶ | 1–3、または矢印キーと Enter | 十字キー、South | カードをタップ | カードをクリック |
| メニュー | 矢印キー、Enter または Space、Backspace | 十字キー、South、East | タップ | クリック |

キーボードとコントローラーの割り当ては `game.yaml` の入力設定に、タッチ操作のジョイスティックとダッシュボタンは `ui/controls.touch.yaml` にあります。設定では、ランキングに表示する名前、音楽と効果音の音量、タッチ端末での振動、「視覚効果を減らす」（画面の揺れをオフにするなど）を変更できます。

## オンラインランキング

初回起動時に、ランキングに表示する名前（3〜20 文字の英字、数字、`_` または `-`）を尋ね、そのためのゲストアカウントを作成します。2 回目以降は端末に保存したセッション（キーチェーンやシステムの安全な保存領域、Web 版ではブラウザのストレージ）で自動的にサインインします。プレイが終わるたびに、スコアは今週のボード（毎週月曜 00:00 UTC にリセット）と総合ボードの 2 つに送られ、結果画面に順位が表示されます。タイトル画面の「排行榜」では、両方のボードの上位、自分の順位と前後のプレイヤーが見られ、名前は設定で変更できます。ネットに接続していなくても普段どおり遊べます。ランキングはオフラインと表示され、送れなかったスコアは次回起動時に送信されます。

サーバーは `cmd/orbit-server` で、設定は `deploy/` にあります。[docs/deploy-server.md](docs/deploy-server.md)（英語）に、小さな Linux VM で Caddy と組み合わせて動かす手順があります。

## ソースからのビルド

Go 1.27 が必要です（`go.mod` を参照）。NSGo とゲームツールはこのモジュールの Go tool なので、クローンしてすぐに `go tool nsgo` が使えます。各プラットフォームの SDK は、そのターゲットをビルドするときだけ必要です（macOS と iOS には Xcode、Android には Android SDK）。

```sh
go tool nsgo dev                      # このデスクトップでホットリロード付きで実行
go tool nsgo dev -target web          # ブラウザや他のターゲットで実行
go tool nsgo build -target web        # Web 版を dist/ にビルド
go tool nsgo check                    # 静的チェック
go tool nsgo test ./...               # ルール、AI、画面のテスト（ウィンドウ不要）
go tool game check                    # 画面、アトラス、ファイル参照のチェック
```

ビルドターゲット（Windows、Linux、Android、Web、Mac 上では macOS と iOS）は `nsgo.yaml` に、エクスポートのプリセットは `game.yaml` に書かれています。

### テスト

テストはすべてウィンドウなしで動きます。単体テストに加えて、`sim/balance_test.go` と `bot/bot_test.go` は複数のシードで対戦を丸ごとシミュレーションし、ゲームの手触りを数値で保証します：最初の 1 分の難しさ、画面のにぎわい、武器の成長の速さ、典型的なプレイが 10 分目まで届くか、最終ボスがどのくらいの割合で倒されるか。シミュレーションは決定的ですが初期条件に敏感で、amd64 と arm64 では異なる展開になるため、CI は両方のアーキテクチャ（Linux と macOS）で実行します。

`internal/view/` の `TestRenderScreens`（`go tool nsgo test -run TestRenderScreens ./internal/view`）は、タイトル、プレイ中、乱戦、打ち合い、ミニマップ、最終ボス、クリア、一時停止メニュー、宝箱の 3 択、リザルトを、スマートフォン（844x390、左にノッチ）、タブレット（1180x820）、デスクトップ（1440x900）の 3 サイズで `gametest.RenderOps` により `.game/shots/` に描画します。`SHOTS_TEXT=1` を付けると、プラットフォーム自身のレンダラーがある場合は `*_text.png` も出力し、文字を表示します。ソフトウェアレンダラーのビットマップフォントは、仕様上、文字の位置を四角で示すだけです。この README のスクリーンショットはこのテストで作られています。

### 継続的インテグレーションとデプロイ

- `.github/workflows/ci.yml`：プルリクエストごと、および `main` へのプッシュごとに Linux と macOS でチェック・テスト・ビルドを行い、Web、Windows、Android ターゲットをチェックし、WebAssembly のサイズを `benchmarks/web-budget.json` の範囲に収めます。
- `.github/workflows/pages.yml`：`main` へのプッシュごとに Web 版をビルドし、GitHub Pages（orbit-academy.nsgo.games）に公開します。

## ディレクトリ構成

- `DESIGN.md`：設計の取り決め。ルール、数値、画面、リソースはここに書かれており、テストがコードとの一致を保ちます（たとえば `resources/` のすべてのファイルはここに記載されている必要があります）。
- `sim/`：ゲームのルール。純粋かつ決定的です。`World.Step` はプレイヤーごとの入力 1 つから 1/60 秒を 1 ティック進めます。調整可能な値はすべて `sim/data.yaml` にあります。
- `bot/`：AI の学生。見えている情報だけで判断します。
- `internal/view/`：画面層。1 つのパッケージで、公開しているのは `Root` だけです。
  - `game.go`：ループ、入力、各画面、プレイの流れ、そして世界のイベントをエフェクト・効果音・振動に変える処理。
  - `camera.go`：主人公を追うカメラと、ワールド座標から画面座標への投影。
  - `draw.go`、`looks.go`、`fx.go`、`ground.go`：世界の描画（地面、装飾、学生、魔物、アイテム、周回する武器、光）、エンティティごとのアニメーション状態、飛んでいるエフェクト、地面のテクスチャとエリア間のブレンド。
  - `view.go`：キャンバス、ポインター処理、タイトル画面、フローティングジョイスティック。
  - `ui.go`、`result.go`：HUD とメニュー、リザルトのカウントアップと一時停止メニューでも使うビルド表示。`gameui` が `ui/*.screen.yaml` と `ui/strings.<locale>.yaml`（言語ごとの文字列テーブル、英語が原文）から端末の種類ごとにレイアウトし、基準サイズでチェックします。
  - `art.go`、`audio.go`、`profile.go`：`resources/` の画像と音、保存される設定・表示済みのヒント・ベスト記録。
  - `online.go`：オンラインランキングの画面。名前の入力、ランキング画面、設定の名前、結果画面でのスコア送信。
- `internal/online/`：ゲーム側のオンラインクライアント。ゲストアカウント、名前、スコアの送信、ボードの読み込み。
- `internal/server/`、`cmd/orbit-server/`：オンラインのバックエンド。ゲームレイヤーのアカウントとセルフホストのランキングにユーザー名を組み合わせたもの。`deploy/` にその設定、systemd ユニット、Caddyfile があります。
- `main.go`、`project.go`、`files.go`：エントリーポイント、解析済みの `game.yaml`、画面層が起動時に読む埋め込みデータ（`ui/`、アトラスの JSON、地面のテクスチャ）。これらはゲームツールが探すルートに置かれており、`internal/view/` の `go:embed` からは上の階層を参照できないため、ここにあります。
- `ui/`：画面ファイル、文字列テーブル、タッチ操作のレイアウト `ui/controls.touch.yaml`。
- `resources/`、`assets/`：画像と音声。`DESIGN.md` に記載され、出典は `resources/CREDITS.md` にあります。
- `docs/screenshots/`：この README の画像。`docs/deploy-server.md`：オンラインのバックエンドのデプロイ手順。

## 現在の状況

デスクトップ、モバイル、Web のどれでも、タイトルからクリアまたは敗北まで通して遊べます。今後の予定は [issues](https://github.com/nsgo-dev/orbit-academy-game/issues) でマイルストーンごとに管理しています。まずは 1 回のプレイを完成させ（3 択のアップグレード、15 分間続く成長カーブ、構成が分かるリザルト画面）、次にもう一度遊びたくなる仕組み、コンテンツの追加、そして正式リリースへと進みます。

プルリクエストを出す前に `AGENTS.md` のチェックを実行し、`DESIGN.md` をコードと一致させてください。

## ライセンス

コードは MIT ライセンス（`LICENSE`）です。`resources/` と `assets/` の画像、アニメーション、音楽、効果音は CC BY 4.0（`LICENSE-ASSETS.md`）です。これらは AI モデルで生成し後処理を加えたもので、各ファイルの作り方は `resources/CREDITS.md` に記録されています。
