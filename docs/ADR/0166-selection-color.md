# 0166: 選んだ文字の地を、テーマの任意の色にする

決定日: 2026-12-21

状態: 採用

## 背景

選んだ文字の地は、テキストフィールドと選択エリアでは `Accent` の 25%、コードエディタでは `AccentTint` だった。`Accent` や `AccentTint` が地に近いテーマ（暗い地に暗い青の `Accent` など）では、選択がほとんど見えない。エディタの `AccentTint` は選んだ行や差分の行と同じ色にもなり、選択が行の地に埋もれる。

## 選択肢

- **A. `theme.Colors` に任意の `Selection` を足す。** 未設定（ゼロ値）なら今まで通り。`NewColors`、`FromAccent` と組み込みのテーマは設定しない。
- **B. 25% を 45% などに変える。** 見た目がライブラリ全体で変わり、`Accent` が地に近いテーマでは直らない。
- **C. ウィジェットごとに選択の色の欄を足す。** 同じ決めごとを 3 か所に書くことになり、テーマで一度に変えられない。

## 決定

案 A。

- `Colors.Selection` は不透明度のない色（`A == 0`）を未設定とする。見えない選択は選択ではない。
- `Colors.SelectionOr(fallback)` が、設定してあれば `Selection`、なければ引数を返す。
- `field.Input` と `field.SelectionArea` は `Accent` の 25% を、`editor.Editor` は `AccentTint` を引数にする。ほかに文字の選択を描く所はない（`markdown` の選択は `SelectionArea` が渡す色を使う）。
- 行、メニュー、チップの選択の地（`AccentTint`）は文字の選択ではないので触らない。

## 結果

- テスト: `theme/selection_test.go`、`widgets/field/selection_color_test.go`、`widgets/editor/editor_selection_color_test.go`。設定したときは設定した色で、しないときは今までの色で描く。ゴールデンは変わらない。
