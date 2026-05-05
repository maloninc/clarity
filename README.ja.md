# Clarity

Clarity は、**ヒトとAIが協力してソフトウェアを設計するための、Agent Skill を前提にした設計言語**です。

AI に Clarity を使って設計を生成させ、人間がその設計をレビューし、TypeScript や Go などの既存言語へ落とし込むことを目的としています。

## 位置付け

Clarity は次のようなものです。

- 構造化テキストによる詳細設計言語
- AI Agent への実装指示フォーマット
- 既存言語への実装生成の入力

Clarity は次のようなものではありません。

- ネイティブ実行言語
- 独自ランタイムを持つ新しい汎用プログラミング言語
- 図中心のモデリング言語

## 中核コンセプト

Clarity では、主に以下の構成要素を扱います。

- `module`
- `import`
- `external`
- `type`
- `function`
- `intent`
- `assumes`
- `requires`
- `effects`
- `failure`
- `flow`
- `implementation`

各構成要素の意味は次の通りです。

- `module`: そのファイルが属する責務境界。単なる名前空間ではなく、1ファイル1責務を表す
- `import`: 設計上の依存関係。文法上の都合ではなく、どの責務に依存しているかを示す
- `external`: Clarity の外にある能力やライブラリへの依存。実装時に具体化される外部依存を表す
- `type`: ドメイン概念や入出力を表す設計語彙
- `function`: ユースケースや責務を記述する中心単位。低レベル手続きより、レビュー可能な振る舞い単位として扱う
- `intent`: 何を達成するか。実装詳細ではなく、関数の意味を固定する
- `assumes`: 呼び出し側が満たす前提。違反は通常の業務失敗ではなく、バグ寄りに扱う
- `requires`: 関数が成立するために必要で、関数内で検証してよい条件
- `effects`: 外界に対する変更、出力、通知、描画などの副作用。読み取り専用の依存は含めない
- `failure`: 利用者に返りうる業務失敗。`assumes` 違反とは区別する
- `flow`: branch-aware な処理骨格。`implementation` より抽象的に、制御の流れを表す
- `implementation`: 実装に近い疑似コード。主要な制御構造と操作順序を保持しつつ、出力先言語へ落とし込まれる

特に `function` では、次を中心に設計を記述します。

- `intent`: 何を達成するか
- `assumes`: 呼び出し側が満たす前提
- `requires`: 関数が成立するために必要な条件
- `effects`: 外界に対する副作用
- `failure`: 利用者に返りうる業務失敗
- `flow`: branch-aware な処理骨格
- `implementation`: 実装に近い疑似コード

この分離は重要です。

- `assumes`: 呼び出し側責務
- `requires`: 関数成立条件
- `failure`: 利用者に返る業務失敗
- `effects`: 外界に現れる副作用

Clarity では、`File`, `Json`, `Argv`, `HttpRequest` のような一般的な補助機能も暗黙の builtin とは扱いません。Clarity 内で定義されていない能力やライブラリを使う場合は、そのファイルで `external Name: description` の形で明示します。

また、依存注入が必要な場合も専用構文は導入せず、`deps` 用の `struct` と明示的な関数引数で表現します。`main` や handler のような entrypoint 層で依存集合を組み立て、use case に渡す形を基本とします。

初期版の中核型は、`primitive alias`, `struct`, `enum`, `List<T>` です。

詳細な BNF 文法は [skills/clarity-core/references/grammar.md](/Users/hiro/Dropbox/Projects/Private/clarity/skills/clarity-core/references/grammar.md) を参照してください。

## 最小例

```clarity
module Example.SafeDivide

function safeDivide(a: Int, b: Int) -> Int
  intent:
    Divide a by b when b is non-zero.

  requires:
    b != 0

  effects:
    none

  failure:
    DivisionByZero when b == 0

  flow:
    if b is zero:
      fail DivisionByZero
    return quotient

  implementation:
    if b == 0:
      fail DivisionByZero

    return a / b
```

## 文書フォーマット

ファイル単位の基本ルール:

- `module` は必須
- `import` は Clarity module への依存がある場合に必須
- `external` は Clarity 外部の依存がある場合に必須
- `type` は任意

関数単位の基本ルール:

- 必須: `intent`, `effects`, `flow`, `implementation`
- 条件付き必須: `assumes`, `requires`, `failure`
- `effects` は常に明示し、副作用がない場合も `effects: none` と書く

## 配置方針

`.clarity` ファイルは、実装コードと同じディレクトリへ混在させるのではなく、`_design/` 配下にまとめて配置することを想定します。

先頭の `_` は、実装コードのディレクトリ群と視覚的に区別し、一覧の先頭で見つけやすくするためのものです。

ただし、設計と実装の対応関係を保つため、`_design/` 配下の責務構造とディレクトリ構造は、実装側と可能な限り揃えます。

例:

```text
_design/todo-backend/app/create-todo.clarity
server/todo-backend/app/create_todo.go
```

## Agent Skill ベースの実現

Clarity は、厳密なトランスパイラを先に作る前提ではなく、**Agent Skill** による運用を前提としています。

基本構成:

```text
skills/
  clarity-core/
    SKILL.md

  clarity-to-frontend-typescript/
    SKILL.md
    scripts/
    templates/

  clarity-to-go/
    SKILL.md
    scripts/
    templates/
```

- `skills/clarity-core`: Clarity 自体の意味論とレビュー原則
- `skills/clarity-to-frontend-typescript`: React を前提にした frontend TypeScript への落とし込み方
- `skills/clarity-to-go`: Go への落とし込み方

`skills/clarity-core/scripts/clarity_check.py` には、`.clarity` ファイルの構文・構造・簡易参照整合を検査する軽量 checker を置く。
`skills/clarity-core/scripts/clarity_dependencies.py` には、`external` 宣言を集計して外部依存一覧を出力する補助スクリプトを置く。

## VSCode 拡張

`.clarity` ファイル向けの最小 VSCode 拡張を同梱しています。

- 拡張ディレクトリ: `editor-support/vscode-clarity`
- インストール用 VSIX: `editor-support/vscode-clarity/clarity-language-support-0.0.2.vsix`

この拡張では、Clarity の予約語、セクション名、型名、文字列、数値、コメントなどの基本的なシンタックスハイライトを提供します。

## Examples

`examples/` には、Clarity のサンプルを次の2系統で置いています。

- `examples/todo-cli`
  - CLI ベースの Todo アプリ
  - `_design/` 配下に `app/`, `domain/`, `infra/`, `main.clarity` を持つ
- `examples/todo-web`
  - Web ベースの Todo アプリ
  - `_design/frontend/` と `_design/backend/` に分かれ、それぞれが独立した責務構造を持つ
  - 実装例として `frontend/` に React + TypeScript + Vite、`backend/` に Go を持つ

これらは、Clarity ファイルを `_design/` 配下にまとめつつ、実装側と対応づけやすい構造を保つ例でもあります。
`examples/todo-web` の起動方法と構成の詳細は `examples/todo-web/README.md` に分離してある。
