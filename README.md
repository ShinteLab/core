# core

将棋のアプリを作るときに要る「盤を画面に出す」「棋譜を読み書きする」「エンジンと話す」を、そのまま使えます。Go のライブラリと、ビルドの要らない Web Component が入っています。

## こんなことができます

- **盤をページに出す** — HTML に `<shogi-board>` を 1 つ書くだけで、駒のフォントごと表示できます
- **棋譜を読み書きする** — KIF・KI2・CSA・盤面図（BOD）を扱えます
- **局面と手を変換する** — SFEN の盤面と USI の手を、読み取る・組み立てる・おかしな局面を見つける、ができます
- **将棋エンジンを動かす** — USI エンジンを起動して、局面を渡し、読み筋や評価値を受け取れます
- **駒の字を作る** — 好きなフォントから駒の字だけを抜き出して、軽いフォントを作れます

<!-- 画像がほしい: <shogi-board> で出した初期局面の盤 -->

## 使いはじめる

```bash
go get github.com/ShinteLab/core
```

```go
import "github.com/ShinteLab/core/kifu"

doc, err := kifu.Parse(text) // KIF の文字列を読む
```

ページに盤を出すときは、`web/` を配信して次のように書きます。

```html
<script type="module" src="/path/to/core/web/index.js"></script>
<shogi-board sfen="lnsgkgsnl/1r5b1/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL"></shogi-board>
```

| パッケージ | できること |
|---|---|
| `sfen` | SFEN の盤面の読み取り・生成・検証 |
| `usi` | USI のマス・手・エンジンの返事の読み取り |
| `usi/client` | USI エンジンの起動とやり取り（将棋ソフトの側） |
| `kifu` | KIF・KI2・CSA・BOD の読み書きと、手の日本語表記 |
| `shogifont` | 駒の字だけのフォントを作る |
| `web` | `<shogi-board>` などの Web Component。Go からは `web.Assets` で配信できる |

## くわしい説明

- [盤の表示（`@shinte/web`）](web/README.md) — 属性と CSS、Go やバンドラからの使い方
- [駒フォントを作る](_docs/shogifont.md) — コマンドの使い方と、フォントに入れる字

## ライセンス

[MIT License](LICENSE)

ただし `web/font.js` と `web/font-gothic.js` に埋め込んだ駒フォントは Noto Serif JP / Noto Sans JP の派生物で、
MIT ではなく SIL Open Font License 1.1 です（全文と権利表記は [web/OFL.txt](web/OFL.txt)）。
