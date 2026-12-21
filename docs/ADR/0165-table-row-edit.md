# 0165: 表の行の編集（OnRowCommit、OnRowCancel）

決定日: 2026-12-21

状態: 採用

## 背景

`collection.Table` の編集はセルごとに閉じていた。行の中でも、ほかのセルのクリックや Tab は開いているエディターを確定し、`OnCommit` は 1 つのセルだけを見て決める。

- いくつかの欄がそろって初めて正しい行（たとえば「パス」「固定のプロジェクト」「主のチェック」が互いに合っていなければならない規則）を、行として確かめる場所が無い。
- 「追加」で足した空の行は、最初のエディターが閉じた時点で確定されるか捨てられるかで、欄を好きな順に埋められない。

## 標準

WPF の `DataGrid` の 2 段の編集に従う。

- セルの編集とは別に行の編集がある。行の編集は、行のセルの編集が始まると始まる（`BeginEdit`、行の `IEditableObject.BeginEdit`）。
- 行の中の移動ではセルだけを確定する（`CellEditEnding`）。行を離れると、開いているセルを確定してから行を確定する（`RowEditEnding`、`IEditableCollectionView.CommitEdit`/`CommitNew`）。`RowEditEnding` で `Cancel` にすると、行の編集は続き、フォーカスは行に残る。
- Escape は開いているセルを取り消し、セルが開いていないときの Escape は行を取り消す（`CancelEdit`/`CancelNew`）。

## 選択肢

- **A. `Table` に `OnRowCommit func(row int) bool` と `OnRowCancel func(row int)` を足し、どちらかがあるときだけ行の編集を有効にする。** 行の状態（開いているか、どの行か）は表の中に持ち、`TableController` に `CommitRow`、`CancelRow`、`EditingRow` を足す。コールバックの無い表は今まで通りセルごとに確定する。
- **B. `RowEdit bool` のような切り替えとコールバックを別に持つ。** コールバックがあるのに切り替えが偽、という意味の無い組み合わせができる。
- **C. アプリが `OnCommit` と `OnSelectionChange` で行を追う。** 選択が動いた後に知らされるので、移動を拒めない。キーボードが表を出たことも分からない。

## 決定

案 A。

### 行の編集

- 行の編集は、行のセルのエディターが開いたとき（ダブルクリック、Enter、F2、入力、Tab、`EditCell`）と、行の `CellCheck` のセルのチェックが切り替わったとき（クリック、Space、スクリーンリーダーのタップ）に、その行で開く。開いている間、行の中の移動（Tab と Shift+Tab、行のほかのセルのクリックやダブルクリック、行のチェック）は今まで通りセルを確定し、または開き、行の編集は開いたままにする。
- 行を離れると終わる。フォーカスのセルか選択が別の行に動くとき（クリック、副ボタンのクリック、矢印と Home、End、Page Up、Page Down、見出しへの移動、行の最後の編集できるセルからの Tab、Ctrl+A、別の行まで広がる Shift+Space、別の行のウィジェットのセルにキーボードが入ったとき、`TableController.EditCell` と `Select`）と、キーボードが表を出たとき。終えるときはまず開いているセルを確定し（`OnCommit` が拒めば何も動かない。今まで通り）、次に `OnRowCommit(row)` を呼ぶ。true で行の編集は閉じる。false なら行の編集は開いたままで、表の中の移動は拒む（フォーカスのセルと選択は行に残る）。Tab で次の行に移るときは、閉じたエディターのセルにキーボードを戻す。
- キーボードが表を出たときに `OnRowCommit` が拒むと、行の編集は開いたままで、表はキーボードを取り戻さない。行の編集があるとき、キーボードが表を出た際に `OnCommit` が拒んだセルは、今まで通りその文字を捨て、行の編集は開いたままにする（`OnRowCommit` は呼ばない）。
- セルのエディターが開いているときの Escape はセルを取り消す（今まで通り）。エディターが無く行の編集が開いているときの Escape は `OnRowCancel(row)` を呼び、行の編集を閉じる。セルの確定でアプリが行に入れた値を戻すのは、アプリの仕事である。
- `OnRowCommit` が無く `OnRowCancel` だけあるときは、どの行の確定も受け入れる。

### 並べ替えと絞り込み

- 行の編集は行を添字で持つので、並べ替えの後まで残してはならない。WPF と同じく、並べ替えの前に行の編集を終える。見出しのクリック、見出しの上の Enter、スクリーンリーダーのタップが `OnSort` を呼ぶ前に、開いているセルを確定し、`OnRowCommit` を呼ぶ。どちらかが拒めば `OnSort` は呼ばない（並びは変わらない）。
- 絞り込みも行を替えるので同じにした。フィルターのポップアップが `OnFilter` を呼ぶ前に行の編集を終え、`OnRowCommit` が拒めば `OnFilter` は呼ばない。ポップアップにはキーボードが移るので、ふつうは次のフレームの始めにすでに終わっている。拒まれて開いたままのときに、これが絞り込みを止める。

### キーボードが表を出たこと

- `renderTable` を `core.FocusWithinListener` にし、フォーカスが表の下から出たことを聞く。ただし、エディターが開くときはセルがフォーカスを取れなくなり（`CanFocus` が偽）、次の Build の前（`dropHiddenFocus`）にフォーカスがいったん無くなってから、レイアウトでエディターに移る。そのため、出たかどうかは次のフレームの始め（`StateBase.Poster`）に決める。そのときキーボードが表の下にあれば何もしない。
- 表の外のボタン（「保存」など）を押すと、ボタンの `OnPress` は離したときに走り、次のフレームより前になる。保存の前に行を確定するには `CommitRow` を呼ぶ。

### OnCancel の理由

- `OnCancel func(row, column int)` は型を変えずに残し、理由を持つ `OnCancelEdit func(e TableCancel)` を足した。`TableCancel` は `Row`、`Column`、`Reason`。`Reason` は `TableCancelEscape`（Escape、またはエディターの `Cancel`）、`TableCancelDropped`（キーボードがエディターを出たとき `OnCommit` が拒み、文字を捨てた）、`TableCancelRow`（`CancelRow` がエディターを閉じた）。両方あれば両方を呼ぶ。
- `OnCancel` の godoc は「Escape で出た」と書いていたが、拒まれて捨てたときにも呼ばれていた。godoc を実際の動きに合わせた。

### TableController

- `CommitRow() bool`: 行を離れるときと同じく終える。開いているセルを確定し、`OnRowCommit` を呼ぶ。行の編集が残っていなければ true（開いていなかったときも true）。
- `CancelRow()`: Escape と同じく取り消す。エディターが開いていれば `TableCancelRow` で閉じ、`OnRowCancel` を呼ぶ。
- `EditingRow() (row int, ok bool)`: 編集中の行。
- コントローラーから表へは `editListener` と同じく小さなインターフェース（`rowEditListener`）で知らせる。`GridView` はこれを持たないので、`GridView` のコントローラーでは `CommitRow` は true、`EditingRow` は false を返す。

## WPF との違い

- 行のデータを表は持たない。`IEditableObject` のような、行の値を写して取り消しで戻す仕組みは無い。`OnRowCancel` を受けたアプリが、セルの確定で変えた値を戻す。
- `CommitNew`/`CancelNew` の区別は無い。「追加」で足した行も普通の行で、足したことを知っているのはアプリである。取り消しで行を消すのは `OnRowCancel` の中でアプリが行う。
- WPF の `DataGrid` は、キーボードが表を出ても行の編集を確定しない（論理フォーカスが残る）。ここではキーボードが表の下を出ると行を終える。表の外のメニューやポップアップ（`OnContextMenu` で開いたメニュー、列のフィルター）にキーボードが移るときも同じである。
- 行の編集はセルのエディターと同じく行を添字で持ち、`RowKey` があっても行を追わない（WPF は項目そのものを持つ）。そのため並べ替えと絞り込みの前に終える（上の「並べ替えと絞り込み」）。アプリが `Rows` を替えて行が減り、その添字が無くなると、コールバック無しで閉じる。アプリが表の外から行を替えるときは、先に `CommitRow` を呼ぶ。
- 行の編集を終えるコントローラーのメソッドは `Select` と `EditCell` だけである（WPF のコントローラーには当たるものが無い。決めたことである）。`SetFocusedCell`、`SetSelection`、`AddRange`、`RemoveRange`、`Toggle`、`SelectAll`、`ClearSelection` は行の編集に触れない。アプリが動かすときは先に `CommitRow` を呼ぶ。
- キーボードが表を出たときに拒まれた行の編集は、表がキーボードを取り戻さずに開いたまま残る。WPF にはこの場合が無い。
- 別の行のウィジェットのセルにキーボードが入り、`OnRowCommit` が拒むと、フォーカスのセルは行に残り、表は今まで通りフォーカスのセルにキーボードを戻す。
- 編集中の行に印（WPF の行見出しの鉛筆）は付けない。表に行見出しが無く、見た目は変えない。

## 結果

- テスト（`widgets/collection/datatable_rowedit_test.go`）:
  - `TestDataTable_RowEditStaysOpenInsideTheRow`: F2 で行の編集が開き、Tab、Shift+Tab、行のほかのセルのクリック、チェック、ダブルクリック、フレームをまたいでも開いたままで、`OnRowCommit` は呼ばれない。
  - `TestDataTable_CheckOpensTheRowEdit`: チェックが行の編集を開き、別の行のチェックはその前に行を確定する。
  - `TestDataTable_RowCommitsOnLeavingTheRow`: 別の行のクリック、矢印、行の最後のセルからの Tab（次の行と、表の最後の行）、別の行まで広がる Shift+Space、キーボードが表を出る、Ctrl+A、選択された別の行の副ボタンのクリック、`Select`、`EditCell` のそれぞれで、セルを確定してから `OnRowCommit` が 1 度だけ呼ばれる。
  - `TestDataTable_RefusedRowCommitKeepsTheRow`: 拒まれると、クリック、矢印、`Select`、次の行への Tab でもフォーカスのセルと選択は行に残り、キーボードはセルに戻る。キーボードが表を出たときは行の編集が残り、キーボードは戻らない。
  - `TestDataTable_EscapeCancelsTheCellThenTheRow`: 1 度目の Escape はセルを取り消し（`TableCancelEscape`）、2 度目は `OnRowCancel` を呼ぶ。
  - `TestDataTable_CancelReasons`: 行の編集の無い表で Escape と捨てた編集の理由、行の編集のある表で捨てた編集が行の編集を残すこと。
  - `TestDataTable_SortEndsTheRowEdit`: 見出しのクリックはセルを確定し、`OnRowCommit` の後に `OnSort` を呼ぶ。拒まれると `OnSort` は呼ばれず、行の編集は残る。
  - `TestDataTable_FilterEndsTheRowEdit`: フィルターへの入力は `OnRowCommit` の後に `OnFilter` を呼ぶ。拒まれると `OnFilter` は呼ばれない。
  - `TestTableController_CommitRowAndCancelRow`、`TestDataTable_RowEditNextToWidgetCells`、`TestDataTable_WithoutRowCallbacksEscapeGoesOn`（コールバックの無い表では、セルの確定の後の Escape は表の外に届く）。
- 今までのテストは変えずに通る。
