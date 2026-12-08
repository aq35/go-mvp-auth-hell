# go-mvp-auth-hell

社内ドキュメント管理ツールの認可を、直接ロール判定とポリシー分離の2つの設計で比較する Go サンプルです。
MVPから、所有者・部署・機密区分・課金プラン・フロントエンド用権限一覧の5要件を追加しました。
Go 1.25 以降、標準ライブラリのみで動きます。

## 結論：どう設計するとよいか

**認可を副作用のない `Can(user, action, doc)` に切り出し、業務処理と権限一覧で同じ判定を共有する設計を推奨します。今回の成長後の要件には `policy_abac` の構造が適しています。**

MVPの段階でも、小さな `Can` 関数を用意すれば、この分離はできます。
ルールが少ない間は、その中に単純な `if` や `switch` を書けば十分です。
所有者・部署・機密区分・課金プランなどの条件が増えた段階で、意味ごとに名前を付けたポリシーへ分割します。
最初から汎用的なルールエンジンや外部サービスを導入する必要はありません。

責務は次のように分けます。

| 責務 | 推奨する設計 |
| --- | --- |
| 認可の判断 | `Authorizer.Can` がユーザー・文書・組織・環境の属性を受け取り、操作せずに判定する |
| 業務処理 | 冒頭で `Can` を呼び、拒否なら終了する。認可の条件式は書かない |
| フロント用の権限一覧 | 全アクションを同じ `Can` に通し、許可されたものを返す。業務関数を試しに実行しない |
| 属性の取得 | アプリ側が信頼できるデータから取得する。画面から渡された Role や Plan をそのまま信用しない |
| ルールの構成 | `NewDefaultAuthorizer` に既定のポリシー一式を集め、操作と一覧で同じ構成を使う |
| 正しさの検証 | 仕様の期待値・操作の可否・権限一覧の3つを照合する |

**許可と禁止の優先順位も、設計として明文化します。**
今回は「いずれかのポリシーが許可すれば許可」のため、各許可の対象操作と例外条件を明示しました。
Admin の許可は View / Edit / Delete に限定し、Member の削除許可には非機密条件を含めています。
将来、全ての許可に優先する禁止条件が加わるなら、共通の必須条件や拒否優先の合成方法を導入します。
単にポリシーを増やすだけで制限が守られるとは考えません。

直接判定版では、Manager の部署条件が業務3か所と権限一覧3か所の計6か所に重複しました。
ポリシー版では1か所です。**採用の判断基準はコードの短さだけでなく、「同じ認可仕様を何か所で維持する必要があるか」です。**
具体的な変更負担と限界は [設計比較](docs/design-comparison.md) に記載しています。

## 実行

```sh
go run .
go test ./...
go vet ./...
```

`main.go` は両実装で Admin / Member / Manager、Free / Pro、所有者 / 他人、同部署 / 他部署、通常 / 機密文書を組み合わせた代表例を実行します。
まず権限一覧をJSONで表示し、その後、全4操作の許可・拒否を表示します。

業務処理は操作名・文書名を返すデモです。実際の保存・編集・削除・PDF生成、認証、HTTP API は実装していません。
拒否時は空文字列と `domain.ErrForbidden` を返します。

## 現在の認可仕様

| ユーザーと文書の関係 | View | Edit | Delete | ExportPDF |
| --- | --- | --- | --- | --- |
| Admin | 許可 | 許可 | 許可 | Pro のみ |
| Manager・同部署 | 許可 | 許可 | 許可 | Pro のみ |
| Manager・他部署 | 拒否 | 拒否 | 拒否 | Pro のみ |
| Member・作成者本人・通常文書 | 許可 | 許可 | 許可 | Pro のみ |
| Member・作成者本人・機密文書 | 許可 | 許可 | 拒否 | Pro のみ |
| Member・他人の文書 | 許可 | 拒否 | 拒否 | Pro のみ |
| 未知・空のロール | 拒否 | 拒否 | 拒否 | Pro のみ |

- Member の閲覧・所有者権限には部署制限を加えていません。
- Manager は作成者本人でも、他部署の文書を閲覧・編集・削除できません。ロールの継承はありません。
- 機密フラグによる制限は Delete のみです。Admin と同部署の Manager は機密文書も削除できます。
- `ExportPDF` は指定どおり **Plan だけで判定**します。Free の Admin は拒否、Pro の他部署 Manager や未知ロールは許可します。したがって **View が拒否でも ExportPDF は許可され得ます**。閲覧権限を追加条件にする仕様にはしていません。
- 未設定・未知の Plan は Pro ではないため ExportPDF を拒否します。Role / Plan / Department の比較は大文字小文字を区別します。
- IDや部署が両方空というだけでは、本人・同部署とは扱いません。所有者権限には空でない User.ID、Manager権限には空でない User.Department を必要とします。

`User.Plan` は組織の課金プランをアプリ側が解決した値という想定です。ユーザー・文書・組織属性は信頼できるデータから取得して渡します。

## 構成

| ファイル | 内容 |
| --- | --- |
| `domain/model.go` | 共通の User / Document / Action / ErrForbidden、全アクションの一覧 |
| `mvp_hardcode/document.go` | 各業務関数内の直接判定と、同じ条件を重複して記述した権限一覧 |
| `policy_abac/authorizer.go` | Can と、Can を再利用する権限一覧 |
| `policy_abac/policies.go` | 6つの許可ポリシーと既定の構成 |
| `policy_abac/document.go` | 認可を Authorizer に委譲する業務メソッド |
| `authorization_test.go` | 仕様の期待値と、両実装・権限一覧・Can の照合 |
| `policy_abac/authorizer_test.go` | 未設定・未知操作の拒否、独自ポリシーの委譲など |
| [docs/design-comparison.md](docs/design-comparison.md) | 5要件を追加した後の設計比較と変更箇所の数 |

## フロントエンド用の権限一覧

```go
user := domain.User{ID: "u1", Role: "Member", Plan: "Free"}
doc := domain.Document{AuthorID: "u1", IsConfidential: true}

// 直接判定版
hardcoded := mvp_hardcode.AllowedActions(user, doc)

// ポリシー分離版
// 環境はリクエストごとのスナップショット。現在のルールに時刻制限はありません。
auth := policy_abac.NewDefaultAuthorizer(policy_abac.Environment{Now: time.Now()})
service := policy_abac.NewService(auth)
policies := service.AllowedActions(user, doc) // auth.AllowedActions でも取得可能

// どちらも []domain.Action{"View", "Edit"}
// json.Marshal すると ["View","Edit"]
_, _ = hardcoded, policies
```

一覧の順序は `View`, `Edit`, `Delete`, `ExportPDF` で固定し、重複を含めません。
許可がなければ空スライスを返すため、JSONは `null` でなく `[]` になります。
一覧取得では業務関数を実行しません。

**ボタン表示用の一覧は、操作時の認可の代わりにはなりません。**
一覧取得後に Plan や機密フラグが変わることがあるため、業務関数も渡された属性で毎回判定します。
実際のAPIでは、そのリクエストで取得した信頼できる最新の属性を使う必要があります。

## ポリシーの合成方法

ポリシーは `func(User, Action, Document, Environment) bool` です。
`NewDefaultAuthorizer` は次の6つを登録します。

| ポリシー | 許可する対象 |
| --- | --- |
| AdminPolicy | Admin の View / Edit / Delete |
| ManagerDepartmentPolicy | 同部署 Manager の View / Edit / Delete |
| MemberViewPolicy | Member の View |
| MemberOwnerEditPolicy | 作成者 Member の Edit |
| MemberOwnerDeletePolicy | 作成者 Member の、機密でない文書の Delete |
| ProExportPolicy | Pro の ExportPDF |

どれかが `true` なら許可し、全て `false` なら拒否します。`false` は他の許可を打ち消す強制拒否ではありません。
機密文書の制限は Member の削除許可に組み込み、Admin / Manager の許可対象から ExportPDF を除外しています。
そのため、許可順序に頼らず、Free の Admin に ExportPDF を許可しない構成です。

**新しい許可ポリシーを足すときも既存の制限を迂回しないか検討が必要です。**
「拒否を返すポリシーを追加すれば既存の許可を取り消せる」という仕組みではありません。
`NewAuthorizer(env, policies...)` は独自ルールを構成する低レベルのAPIです。アプリの仕様を適用する場合は `NewDefaultAuthorizer` を使います。
ポリシー未指定・Authorizer のゼロ値は全操作拒否、未知の Action は常に拒否です。

## 検証

`TestAuthorizationMatrix` は、6ロール表現 × 5プラン表現 × 2部署関係 × 2所有関係 × 2機密区分 × 2実装の **480ケース** を検証します。
各ケースで4操作、権限一覧の正確な内容・順序・空配列JSON、および `Authorizer.Can` を仕様の期待値と照合します。
両実装の結果が一致するだけでなく、同じ誤りを持っていても検出できるように期待値表を別に用意しています。

追加で、空のID・部署、一覧取得後の機密フラグ変更・プラン降格、独自ポリシーの属性評価と業務処理・一覧への反映を検証します。
