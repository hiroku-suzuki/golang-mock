# 構造体(struct)とインターフェース(interface)を作る理由まとめ（LEARNING）

このドキュメントでは、Go の認証APIモックサーバで使っている **構造体(struct)** と  
**インターフェース(interface)** をなぜ作るのか、その理由を改めて整理します。  
あわせて、Python で同じ発想を使う場合のイメージもまとめています。

---

## 1. 構造体(struct)を使う理由

### 1-1. 役割ごとの「道具箱」にできる

例：

- `AuthService` 構造体
  - `userRepo` / `clientRepo` をフィールドに持ち、`Authenticate` メソッドで利用
  - 「依存（リポジトリ）」と「ロジック（認証処理）」を 1 つの箱にまとめる
- `AuthController` 構造体
  - `service *AuthService` をフィールドとして持ち、HTTP ハンドラメソッドを複数ぶら下げられる

これにより：

- `main.go` で依存関係を組み立てやすい（DIしやすい）
- コードを「役割ごとの塊」として見やすく整理できる

#### 1-1-1. 「グルーピング」の何がうれしいのか

構造体 + メソッドにする一番のメリットは、  
**関連する処理を“道具箱”ごとに分けられること**です。

すべてを関数だけで書いた場合（イメージ）：

- `AuthAuthenticateHandler(...)`
- `AuthAuthenticateLogic(...)`
- `FindUserByIDFromMemory(...)`
- `FindUserByIDFromDB(...)`
- ...

となり、関数が増えるほど、

> どれがハンドラで、どれがサービスで、どれがリポジトリなのか

が読み手からは見えづらくなります。

一方、構造体を使うと：

- `AuthController` の中に **HTTPハンドラ関連** のメソッドがまとまる
- `AuthService` の中に **認証ロジック関連** のメソッドがまとまる
- `MemoryUserRepository` の中に **ユーザ取得関連** のメソッドがまとまる

という形で、**“役割ごとの道具箱”としてコードが物理的にまとまる**ため、  
あとから自分や他人がコードを読むときに「見るべき場所」が分かりやすくなります。

#### 1-1-2. 依存関係をフィールドに「閉じ込められる」

構造体にするもう 1 つの大きな理由は、  
**依存関係（リポジトリなど）をフィールドとして持てること**です。

```go
type AuthService struct {
    userRepo   UserRepository
    clientRepo ClientRepository
}
```

こうしておくと、`Authenticate` の中で毎回：

```go
user, err := s.userRepo.FindByID(ctx, req.UserID)
```

と書くだけで済みます。もし構造体を使わずに全部関数で書くと：

```go
func Authenticate(ctx context.Context,
    userRepo UserRepository,
    clientRepo ClientRepository,
    req AuthenticateRequest,
) (*AuthenticateResult, error) {
    user, err := userRepo.FindByID(ctx, req.UserID)
    ...
}
```

- 呼び出し側も毎回 `userRepo, clientRepo` を渡す必要がある  
- 関数の引数がどんどん増えていく  

という状態になります。

構造体に依存を閉じ込めておけば：

- `main` で一度だけ `NewAuthService(userRepo, clientRepo)` すればよく
- その後はメソッド呼び出しのたびに依存を渡さなくていい

というメリットがあります。

#### 1-1-3. 差し替え・テストがしやすい

`AuthService` は `UserRepository` / `ClientRepository` インターフェースしか見ていないため：

- 本番: `DBUserRepository`
- 開発用: `MemoryUserRepository`
- テスト用: `StubUserRepository`

といった実装を **`NewAuthService()` に渡すだけで簡単に差し替え**られます。  
`AuthService.Authenticate` の中身はそのままです。

> 「構造体だから」ではなく、
> 「構造体が依存をフィールドに持ち、インターフェース経由で扱う」ことで、
> DI（依存注入）とテストのしやすさが実現されているイメージです。

---

## 2. インターフェース(interface)を使う理由

- `repositories.UserRepository` / `ClientRepository` インターフェース
  - services 層から見たときに「FindByID できる人」という契約だけを意識すればよい
  - 実装は Memory / DB など何でもよく、差し替えやすい
- テスト時には `UserRepository` を満たすスタブ実装を差し込むだけで、
  DB なしでサービス層のロジックを検証できる

インターフェースを使うことで：

- 上位層（サービス）はストレージの種類や接続方法を意識せずに済む
- 下位層（リポジトリ）の実装変更が上位に波及しにくくなる

という **責務分離と拡張性** のメリットが得られます。

---

## 3. apperrors の役割（おさらい）

- エラーコードとエラー型を 1 箇所にまとめ、
  - services 層: 「どのコードを返すか」を決める
  - controllers 層: 「どの HTTP ステータスにするか」を決める
- これにより、今後 `/auth/refresh` など API が増えても、
  エラー設計を共通化しやすい。

構造体 / インターフェース と同じく、**「責務をどこに集約するか」** を意識すると理解しやすいポイントです。

---

## 4. 他言語（Python）の場合との比較イメージ

「構造体でグルーピングする」という発想は、他の言語だと  
**クラスでグルーピングする** のとほぼ同じです。  
Python での例を挙げるとイメージしやすくなります。

### 4-1. Python 版 AuthService のイメージ

```python
# services/auth_service.py

class AuthService:
    def __init__(self, user_repo, client_repo):
        self.user_repo = user_repo
        self.client_repo = client_repo

    def authenticate(self, auth_header, request):
        # ここに RP認証 + ユーザ認証 + トークン生成のロジックを書く
        ...
```

- Go の `AuthService` struct + メソッド  
- Python の `AuthService` class + メソッド  

は、どちらも：

> 依存（リポジトリ）をフィールドとして持ち、
> その依存を使って処理を行う“道具箱”

という意味でよく似ています。

Webフレームワーク（Flask / FastAPI など）からは、こんな感じで呼び出します：

```python
auth_service = AuthService(user_repo, client_repo)

@app.post("/auth/authenticate")
def authenticate_endpoint():
    req = parse_request()  # JSONをパースしてリクエストDTOを作るイメージ
    auth_header = request.headers.get("Authorization")
    result = auth_service.authenticate(auth_header, req)
    return jsonify(result)
```

この構造は、Go で

- `AuthController` が HTTP を受け取り、
- `AuthService.Authenticate` を呼んでいる

のとほぼ同じパターンです。

### 4-2. Python ではモジュール単位のグルーピングもある

Python では、クラスを使わずに  
**モジュール単位で関数をグルーピング** するパターンもよくあります：

```python
# services/auth_service.py

def authenticate(user_repo, client_repo, auth_header, request):
    ...
```

ただ、規模が大きくなると：

- クラス（`class AuthService:`）にまとめる
- 依存（`user_repo` / `client_repo`）をコンストラクタで受け取る

という形にした方が、Go の struct と同じように  
**「役割ごとの道具箱」として扱いやすくなる** ことが多いです。

---

## 5. まとめ：グルーピングの本質

- Go の **構造体 + メソッド**
- Python の **クラス + メソッド**

どちらも本質的には：

> 関連する状態（フィールド）と処理（メソッド）を 1 つの“道具箱”にまとめて、  
> 役割ごとにコードを整理しやすくする仕組み

です。

今回の認証APIモックサーバでは：

- `AuthController` = HTTP 用の道具箱
- `AuthService`   = 認証ロジック用の道具箱
- `MemoryUserRepository` / `MemoryClientRepository` = データ取得用の道具箱

という形で、役割ごとに構造体を分けています。

これにより、

- 認証ロジック → `services/auth_service.go`
- HTTP レスポンス処理 → `controllers/auth_controller.go`
- ユーザ・クライアントの取得 → `repositories/memory.go`

と、**自然に「見るべきファイル」が決まる**ようになるのが、一番のメリットです。
