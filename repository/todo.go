package repository

import (
	"context"
	"encoding/json"
	"time"
	"todo-app/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type TodoRepository struct {
	db  *gorm.DB
	rdb *redis.Client
}

func NewTodoRepository(db *gorm.DB, rdb *redis.Client) *TodoRepository {
	return &TodoRepository{db: db, rdb: rdb}
}

func (r *TodoRepository) GetAll() []model.Todo {
	ctx := context.Background()

	// Redisからキャッシュを取得
	cached, err := r.rdb.Get(ctx, "todos").Result()
	if err == nil {
		var todos []model.Todo
		json.Unmarshal([]byte(cached), &todos) // JSON文字列をGoの構造体に変換
		return todos
	}

	// キャッシュがなければMySQLから取得
	var todos []model.Todo
	r.db.Find(&todos)

	// Redisにキャッシュを保存
	data, _ := json.Marshal(todos)
	r.rdb.Set(ctx, "todos", data, 30*time.Second) // 30秒後に自動削除

	return todos
}

func (r *TodoRepository) Create(title string) model.Todo {
	todo := model.Todo{
		Title: title,
		Done:  false,
	}
	r.db.Create(&todo)

	// キャッシュを削除（次のGETで最新データを取得させる）
	ctx := context.Background()
	r.rdb.Del(ctx, "todos")

	return todo
}

func (r *TodoRepository) Delete(id int) error {
	result := r.db.Delete(&model.Todo{}, id)
	if result.Error != nil {
		return result.Error
	}

	ctx := context.Background()
	r.rdb.Del(ctx, "todos")

	return nil
}

func (r *TodoRepository) Update(id int, title string, done bool) (model.Todo, error) {
	var todo model.Todo
	result := r.db.First(&todo, id)
	if result.Error != nil {
		return model.Todo{}, result.Error
	}

	todo.Title = title
	todo.Done = done
	r.db.Save(&todo)

	ctx := context.Background()
	r.rdb.Del(ctx, "todos")

	return todo, nil
}
