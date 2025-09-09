# Simple SNS Application

GoでシンプルなSNSアプリケーションです。

## 機能

- ユーザー登録
- 投稿の作成・閲覧
- いいね機能
- フォロー機能（API実装済み）

## 起動方法

### ローカル実行
```bash
go run main.go
```

### Docker実行
```bash
docker-compose up --build
```

### バイナリビルド
```bash
go build -o sns main.go
./sns
```

## API エンドポイント

- `GET /api/health` - ヘルスチェック
- `POST /api/users` - ユーザー作成
- `GET /api/users/:id` - ユーザー取得
- `POST /api/posts` - 投稿作成
- `GET /api/posts?user_id=1` - ユーザーの投稿一覧
- `GET /api/posts/:id` - 投稿詳細

## 環境変数

- `PORT` - サーバーポート (デフォルト: 9999)
- `DATABASE_URL` - データベースファイルパス (デフォルト: sns.db)
- `JWT_SECRET` - JWT署名用秘密鍵

## デプロイ

Dockerイメージをビルドして任意のコンテナオーケストレーションプラットフォームにデプロイできます。

```bash
docker build -t sns-app .
docker run -p 9999:9999 sns-app
```