# cm-detect

日本の地上波の録画やライブの映像から CM の区間を見つける Go のライブラリ。Linux で動く。
録画は無音・局ロゴ・局のウォーターマークから CM の区間を決め、ライブは集めておいた CM の音と映像の指紋と照らし合わせて見つける。
外部のモジュールには依存しない。

## インストール

必要なもの: Go 1.27 以上、ffmpeg（`cmsignal` で録画から手がかりを取り出すときだけ）。

```sh
go get github.com/pithos-day/cm-detect@latest
```

## 使い方

| パッケージ | 説明 |
| --- | --- |
| `cmsignal` | 録画から手がかり（無音・シーンチェンジ・局ロゴ・局のウォーターマーク）を ffmpeg で取り出し、CM の区間を決める |
| `cmprint` | CM の音の指紋。集めた CM の指紋と、流れている音を照らし合わせる |
| `cmvprint` | CM の映像の指紋。コマ 1 つで、どの CM のどの位置かを見つける |

録画ファイルの CM の区間を出す例:

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/pithos-day/cm-detect/cmsignal"
)

func main() {
	// 録画ファイルから、無音・局ロゴの有無などの手がかりを ffmpeg で取り出す
	analyzer := cmsignal.Analyzer{FFmpeg: "ffmpeg"}
	signals, err := analyzer.Run(context.Background(), []string{"-i", "recorded.mp4"},
		cmsignal.Options{KeyframesOnly: true, Logo: true})
	if err != nil {
		log.Fatal(err)
	}
	// 手がかりから CM の区間を決める。1800 は録画ファイルの長さ（秒）
	for _, cm := range cmsignal.RecordedCM(signals, 1800, false) {
		fmt.Printf("%.1f 秒〜%.1f 秒\n", cm.From, cm.To)
	}
}
```

- `RecordedCM` の 3 つめの引数は、番組の途中から録れた録画なら `true`（先頭を前の枠の CM の残りとみなさない）
- 区間の決め方と、実際の録画で確かめたことは `cmsignal/detect.go` の先頭に書いてある

## 開発

```sh
# テスト（ffmpeg がなければ、ffmpeg を使うテストは飛ばす）
go test ./...
# 見分け方を変えたときに、実際の録画の結果の記録を作り直す
go test ./cmsignal -run TestDetectCMGolden -update
```

## ライセンス

MIT
