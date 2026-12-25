# 0168: 描画中の panic を、アプリが置いた境界の中に閉じ込める

決定日: 2026-12-25

状態: 採用

## 背景

プラグインのパネルのように、アプリが中身を保証できない部品がウィンドウの中にある。その部品の `Build`、`Layout`、`Paint` が panic すると、プロセス全体が落ちる。ライブラリは recover しないので（CODING_STYLE）、アプリの側から防ぐ手段がなかった。`Layout` や `Paint` を呼ぶのはツリーなので、アプリが `Build` を recover で包んでも足りない。

## 選択肢

- **A. `core.ErrorBoundary` を足す。** アプリが置いた場所だけで panic を受け、その下を捨て、代わりのウィジェットを出す。
- **B. ツリー全体で recover する。** どこが壊れたか分からないまま描き続けることになり、アプリの不具合も隠れる。
- **C. `StatelessWidget` と `StatefulWidget` の `Build` だけを包む。** `Layout` と `Paint` の panic、下の状態が自分で組み立て直したときの panic が残る。

## 決定

案 A。

- 受けるのは、ツリーが描くために呼ぶもの: 状態の `Build`、`InitState`、`DidUpdateWidget`、`Dispose` と、レンダーオブジェクトの `Layout`、`Paint`、`HitTest`、`Semantics`。コールバック、ticker、`Poster` の関数、goroutine は受けない。
- 境界がなければ、これまで通り panic はそのまま伝わる。境界のないツリーは recover の道を通らない。
- 一番近い、まだ壊れていない境界が受ける。`Fallback` の panic は、その上の境界が受ける。
- 境界は自分からはやり直さない。壊れた部品が毎フレーム panic し、毎回報告されるのを避けるため。やり直すときは `Keyed` でキーを変える。
- 壊れた部分木は次の `Build` で捨てる。それまでは、寸法 0 で何も描かず、当たり判定もない。途中まで作った要素も `Dispose` し、ticker を止める。`Dispose` がまた panic したら slog に書く。
- 描きかけの絵は `paint.Canvas.Mark` と `Rewind` で取り消す。
- 新しいウィジェットだが見た目を持たないので、カタログには載せない（`Keyed`、`Inherited` と同じ）。

## 結果

- テスト: `core/errorboundary_test.go`、`paint/canvas_test.go`。
