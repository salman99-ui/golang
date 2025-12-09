package test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

var Client = redis.NewClient(&redis.Options{
	Addr:     "localhost:6379",
	DB:       0,
	Password: "",
})

func TestRedis(t *testing.T) {

	assert.NotNil(t, Client)

	ctx := context.Background()

	var cursor uint64
	for {
		// SCAN returns keys in small batches
		keys, newCursor, err := Client.Scan(ctx, cursor, "*", 100).Result()

		fmt.Println(keys)

		if err != nil {
			panic(err)
		}

		for _, key := range keys {
			fmt.Println("Key:", key)
		}

		cursor = newCursor
		if cursor == 0 {
			break
		}
	}

	err := Client.Close()

	assert.Nil(t, err)
}

func TestPing(t *testing.T) {

	ctx := context.Background()

	result, err := Client.Ping(ctx).Result()

	assert.Nil(t, err)

	assert.Equal(t, "PONG", result)
}

func TestSet(t *testing.T) {

	ctx := context.Background()

	Client.Set(ctx, "name", "eko", time.Hour*2)

	result, err := Client.Get(ctx, "name").Result()

	assert.Nil(t, err)

	assert.Equal(t, "eko", result)

}

func TestDelete(t *testing.T) {

	ctx := context.Background()

	_, err := Client.Del(ctx, "name").Result()

	assert.Nil(t, err)

}

func TestList(t *testing.T) {
	ctx := context.Background()

	Client.RPush(ctx, "hobies", "voly")
	Client.RPush(ctx, "hobies", "voly2")
	Client.RPush(ctx, "hobies", "voly3")
}

func TestSets(t *testing.T) {
	ctx := context.Background()

	Client.Set(ctx, "cars", "bmw2", time.Hour*1)
	Client.Set(ctx, "cars", "bmw3", time.Hour*1)

	fmt.Println(Client.SCard(ctx, "cars").Val())
}
