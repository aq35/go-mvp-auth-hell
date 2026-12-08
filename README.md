# go-mvp-auth-hell

社内ドキュメント管理ツールの認可を、2つの設計で比較する Go の実行サンプルです。
Go 1.25 以降で実行できます。標準ライブラリのみ使用します。

## 実行

```sh
go run .
go test ./...
go vet ./...
```

`main.go` は両方の実装で Admin・Member の全3操作を実行し、ALLOW / DENY を表示します。
ドキュメントの作成者は Member ですが、初期要件には作成者への特別な権限はありません。

| ロール | View | Edit | Delete |
| --- | --- | --- | --- |
| Admin | 許可 | 許可 | 許可 |
| Member | 許可 | 拒否 | 拒否 |
| 未知・空のロール | 拒否 | 拒否 | 拒否 |

業務処理は操作名・文書名を含むメッセージを返すデモです。実際の保存・編集・削除や認証、HTTP API は実装していません。
拒否時は空文字列と `domain.ErrForbidden` を返します。

## 2つの設計

| 観点 | mvp_hardcode | policy_abac |
| --- | --- | --- |
| 認可の置き場所 | 各業務関数の冒頭にロール判定を直接記述 | `Authorizer.Can` に集約 |
| 業務関数 | パッケージ関数 | Authorizer を保持する Service のメソッド |
| ルールの変更 | 対象となる各業務関数を修正 | ポリシー関数・構成を修正 |
| 初期の構造 | 小さく、処理を一か所で読める | 型・配線が増えるが、認可を独立して検証できる |

`domain/model.go` の `User`・`Document`・`Action`・`ErrForbidden` は共通です。
業務処理自体は各パッケージに置き、認可の配置を比較しやすくしています。

### mvp_hardcode

`ViewDocument(user, doc)` は Admin / Member を直接許可します。
`EditDocument(user, doc)` と `DeleteDocument(user, doc)` は、それぞれ `if user.Role != "Admin"` で拒否します。
共通の認可ヘルパーには抽出していません。

### policy_abac

```go
auth := policy_abac.NewAuthorizer(
    policy_abac.Environment{Now: time.Now()},
    policy_abac.AdminPolicy,
    policy_abac.MemberViewPolicy,
)
service := policy_abac.NewService(auth)
message, err := service.EditDocument(user, doc)
```

各業務メソッドは `if !s.auth.Can(user, domain.ActionEdit, doc)` のように判定を委譲します。
ポリシーのシグネチャは `func(User, Action, Document, Environment) bool` です。

- ユーザー属性：ID / Name / Role
- リソース属性：ID / Title / AuthorID
- 環境属性：Now（リクエスト時刻のスナップショット）

初期ポリシーが使用する属性は Role と Action のみです。**初期のルール自体は RBAC であり、属性ベースのルールへ拡張できる構造**になっています。
作成者や時間帯による追加制限は設けていません。環境属性は信頼できるアプリ側がリクエストごとに渡す想定です。

ポリシーのどれかが `true` を返せば許可し、全て `false` なら拒否します。
`false` は拒否優先ではなく「このポリシーでは許可しない」という意味です。
例えば将来、編集可能な時間帯を制限するなら、独立した許可ポリシーを追加するだけでは既存の Admin 許可を制限できません。既存ポリシーへの条件追加や合成方法の見直しが必要です。

未知の操作は Admin でも拒否します。ポリシー未指定・Authorizer のゼロ値も全て拒否します。

## テスト

`authorization_test.go` は両設計それぞれを期待結果と照合します。
Admin / Member / 未知・空・小文字のロール × 全3操作 × 作成者本人・他人を検証します。
Member は自分の文書でも編集・削除できないことを確認します。

`policy_abac/authorizer_test.go` は未設定時の拒否、未知の操作の拒否、業務関数から認可への委譲を検証します。
テスト専用ポリシーでユーザー・リソース・環境の全属性を評価できることも確認します。
