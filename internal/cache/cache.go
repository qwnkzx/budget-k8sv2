package cache

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"
)

var (
	ErrNotFound = errors.New("Person not found, please auth again :)")
)

type User struct {
	Name string
}

type CacheItem[T any] struct {
	value    T
	expireAs time.Time
}

type Cache[T any] struct {
	mtx  sync.RWMutex
	TTL  time.Duration
	HASH map[string]CacheItem[T]
}

func CreateNewCache[T any](ttl time.Duration) *Cache[T] {
	return &Cache[T]{
		TTL:  ttl,
		HASH: make(map[string]CacheItem[T]),
	}
}

func (c *Cache[T]) Set(key string, val T) {
	c.mtx.Lock()
	defer c.mtx.Unlock()
	c.HASH[key] = CacheItem[T]{
		value:    val,
		expireAs: time.Now().Add(c.TTL),
	}
}

func (c *Cache[T]) Get(key string) (T, error) {
	c.mtx.Lock()
	defer c.mtx.Unlock()

	item, found := c.HASH[key]
	if !found {
		var zero T
		return zero, ErrNotFound
	}

	if time.Now().After(item.expireAs) {
		delete(c.HASH, key)
		var zero T
		return zero, ErrNotFound
	}
	return item.value, nil
}

func generateHash() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func main() {
	sessionCache := CreateNewCache[User](10 * time.Second)
	mtu := http.NewServeMux()

	mtu.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if name == "" {
			fmt.Println("Пользователь не авторизован!")
			return
		}
		token := generateHash()
		sessionCache.Set(token, User{Name: name})
	})

}
