package cache

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"market/services/products/internal/model"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	client *redis.Client
	ttl    time.Duration
}

func New(client *redis.Client, ttl time.Duration) Redis { return Redis{client: client, ttl: ttl} }
func (r Redis) Get(ctx context.Context, id int64) (model.Product, bool) {
	if r.client == nil {
		return model.Product{}, false
	}
	body, err := r.client.Get(ctx, key(id)).Bytes()
	if err != nil {
		return model.Product{}, false
	}
	var product model.Product
	return product, json.Unmarshal(body, &product) == nil
}
func (r Redis) Set(ctx context.Context, product model.Product) {
	if r.client == nil {
		return
	}
	body, err := json.Marshal(product)
	if err == nil {
		_ = r.client.Set(ctx, key(product.ID), body, r.ttl).Err()
	}
}
func (r Redis) Delete(ctx context.Context, id int64) {
	if r.client != nil {
		_ = r.client.Del(ctx, key(id)).Err()
	}
}
func key(id int64) string { return "product:" + strconv.FormatInt(id, 10) }
