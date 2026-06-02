package main

import (
	"errors"
	"time"

	bolt "go.etcd.io/bbolt"
)

// bucket 划分:
//   linksBucket: code  -> long URL (短链解析使用)
//   metaBucket:  long URL -> code  (反查避免同一 URL 重复入库)
var (
	linksBucket = []byte("links")
	metaBucket  = []byte("meta")
)

// ErrNotFound 表示短码不存在。
var ErrNotFound = errors.New("short link not found")

// Store 封装 bbolt 数据库,提供短链相关的最小存取能力。
type Store struct {
	db *bolt.DB
}

// OpenStore 打开或创建 bbolt 数据库文件。
func OpenStore(path string) (*Store, error) {
	db, err := bolt.Open(path, 0o600, &bolt.Options{Timeout: 3 * time.Second})
	if err != nil {
		return nil, err
	}
	if err := initBuckets(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func initBuckets(db *bolt.DB) error {
	return db.Update(func(tx *bolt.Tx) error {
		for _, name := range [][]byte{linksBucket, metaBucket} {
			if _, err := tx.CreateBucketIfNotExists(name); err != nil {
				return err
			}
		}
		return nil
	})
}

// Close 关闭数据库。
func (s *Store) Close() error {
	return s.db.Close()
}

// Save 保存 URL 并返回短码。
//
// 流程在一个写事务中完成:
//  1. 若 URL 已存在(meta 反查命中),直接返回已有短码,existed=true。
//  2. 否则取下一个自增 ID,通过传入的 encode 函数生成短码,写入 links / meta。
//
// 把编码函数作为依赖注入,store 不耦合具体编码算法。
func (s *Store) Save(url string, encode func(id uint64) string) (code string, existed bool, err error) {
	err = s.db.Update(func(tx *bolt.Tx) error {
		meta := tx.Bucket(metaBucket)
		if v := meta.Get([]byte(url)); v != nil {
			code = string(v)
			existed = true
			return nil
		}
		links := tx.Bucket(linksBucket)
		id, err := links.NextSequence()
		if err != nil {
			return err
		}
		code = encode(id)
		if err := links.Put([]byte(code), []byte(url)); err != nil {
			return err
		}
		return meta.Put([]byte(url), []byte(code))
	})
	return
}

// Lookup 根据短码查询原始 URL。
func (s *Store) Lookup(code string) (string, error) {
	var url string
	err := s.db.View(func(tx *bolt.Tx) error {
		v := tx.Bucket(linksBucket).Get([]byte(code))
		if v == nil {
			return ErrNotFound
		}
		url = string(v)
		return nil
	})
	return url, err
}
