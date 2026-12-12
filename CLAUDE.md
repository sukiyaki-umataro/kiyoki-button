# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

個人 Vtuber「きよき一瓢」のファンサイト（ボイスボタンとミニゲーム）。Spring Boot 3.1.5 + Thymeleaf + Maven、Java 17。利用者とのやり取り、UI の文言、コードのコメントは日本語。

## コマンド

```bash
mvn spring-boot:run                    # http://localhost:8080 で起動
mvn package                            # target/app.jar を作る（target/ を書き換える。下の注意を参照）
mvn test -Dtest=ClassName#methodName   # 単体テストの実行
```

- 開発は Eclipse（Pleiades）で行っていて、Maven Wrapper は無い。`mvn` が PATH に無い環境もある。
- テストコードはまだ無い（`src/test` が存在しない）。リンターの設定も無い。
- Eclipse が起動していると `target/` を自動でビルドし直すので、自分が触っていないファイルが変化することがある。

## 構成

`ButtonController` がすべてのルートを持ち、各テンプレートを返すだけのアプリ。DB や API は無く、ゲームの状態はすべてブラウザ側にある。

| URL | テンプレート | 内容 |
|---|---|---|
| `/` | `button.html` | ボイスボタン。各ゲームへのリンクとバージョン表記もここ |
| `/link` | `link.html` | タップゲーム（DOM + CSS アニメーション） |
| `/stack` | `stack.html` | 投票箱タワー（canvas） |

- **ボイスボタンは自動生成**：コントローラーが `classpath:static/audio/*.mp3` を走査し、拡張子を除いたファイル名の一覧を渡す。ファイル名がそのままボタンの文言と再生 URL になるので、音声の追加は MP3 を置くだけでよい。
- CSS は、`button.html` が `static/styles.css` を使い、ゲームの2ページは各テンプレート内の `<style>` を使う。効果音は音声ファイルではなく WebAudio で生成している。
- `ButtonController.java` の前半は、コメントアウトされた旧実装。

### stack.html

1つの `<script>` にすべて入っている。

- 座標は論理サイズ 360×600。高さは地面からの距離（`levelBottom(段)`）で持ち、`screenY()` で `camera` 分ずらして描く。
- `update(dt)` が状態（`title` / `playing` / `ending` / `result`）を進め、`draw()` が毎フレーム描く。
- 高さに応じた演出は、定数の表と出現段数で決まる：`PLANETS`、`DEEP_SPACE`、`HEAVEN_FLOOR`。持ち去り役（エイリアン・神様）は `stealRule()` と `STEAL_*` / `GOD_WAIT`。段数を変えるときは、前後の景色の順番も合わせて確認する。
- 高い段の見た目は、ブラウザのコンソールで `boxes` を積むか `camera` を直接指定して確認できる。

## 注意点

- **Thymeleaf は JavaScript やコメントの中の `[[ ]]`・`[( )]` も式として解釈し、500 エラーになる。** `stack.html` の `<script>` は `th:inline="none"` を付けて回避している。`button.html` は逆に `th:inline="javascript"` でサーバーの値を埋め込んでいる。
- テンプレートを静的な HTML として開くだけでは Thymeleaf のエラーは見つからない。テンプレートを変えたら Spring Boot 経由で表示して確認する。
- `target/` は `.gitignore` にあるが、過去にコミットされたファイルが追跡されたまま。コミットは `src/` など必要なファイルだけを指定し、`git add -A` は使わない。
