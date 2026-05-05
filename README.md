# Todo App

GoとミドルウェアのシンプルなTODO APIアプリ。

## アーキテクチャ

```
クライアント
　↓
Nginx（ポート80）
　- レートリミット（1r/s、burst=5）
　- 死活監視（/health）
　↓
Goアプリ（ポート8080）
　- Echo フレームワーク
　- CRUD API
　↓
┌─────────────┬─────────────┐
MySQL（3306）　　Redis（6379）
永続化　　　　　　キャッシュ
```

## 技術スタック

| 技術           | 役割             | 選んだ理由                       |
| -------------- | ---------------- | -------------------------------- |
| Go + Echo      | APIサーバー      | CybozuやLayerXで使われているため |
| MySQL          | データ永続化     | 構造化データの保存               |
| Redis          | キャッシュ       | メモリ上で動作するため高速       |
| Nginx          | リバースプロキシ | レートリミット・死活監視         |
| Docker Compose | 環境構築         | 複数コンテナの管理               |

## 起動方法

```bash
docker compose up --build
```

## APIエンドポイント

| メソッド | パス       | 説明                            |
| -------- | ---------- | ------------------------------- |
| GET      | /todos     | 一覧取得（Redisキャッシュあり） |
| POST     | /todos     | 作成                            |
| PUT      | /todos/:id | 更新                            |
| DELETE   | /todos/:id | 削除                            |
| GET      | /health    | Nginx死活監視                   |

## 動作確認

```bash
# 作成
curl -X POST http://localhost:80/todos -d "title=買い物"

# 一覧取得
curl http://localhost:80/todos

# 更新
curl -X PUT http://localhost:80/todos/1 -d "title=買い物完了&done=true"

# 削除
curl -X DELETE http://localhost:80/todos/1
```

## キャッシュの仕組み

```
GET /todos
　↓
Redisにキャッシュある？
　→ ある → そのまま返す（MySQLアクセスなし）
　→ ない → MySQLから取得 → Redisに30秒保存 → 返す

POST/PUT/DELETE /todos
　↓
MySQLを更新
　↓
Redisのキャッシュ削除
```

## 学んだこと

- Nginxのリバースプロキシとレートリミットの設定
- RedisをキャッシュとしてGoから使う方法
- Docker Composeで複数のミドルウェアを管理する方法
- MySQLのデータ永続化（volumes）
