// Copyright 2017 Eric Zhou. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package base64Captcha

import (
	"container/list"
	"strings"
	"sync"
	"time"
)

// idByTimeValue 存储验证码的时间戳和ID
// 用于在memoryStore的链表中按时间索引生成的验证码
// 以便对过期验证码进行垃圾回收
type idByTimeValue struct {
	timestamp time.Time // 创建时间戳
	id        string    // 验证码ID
}

// memoryStore 验证码ID和值的内存存储
type memoryStore struct {
	sync.RWMutex                  // 读写锁，保证并发安全
	digitsById map[string]string  // 存储验证码ID到答案的映射
	idByTime   *list.List         // 按时间排序的验证码ID链表
	numStored  int                // 自上次垃圾回收以来存储的条目数
	collectNum int                // 触发垃圾回收的条目数阈值
	expiration time.Duration      // 验证码过期时间
}

// NewMemoryStore 创建新的标准内存存储
// collectNum: 触发垃圾回收的条目数阈值
// expiration: 验证码过期时间
// 返回的存储需要通过 SetCustomStore 注册以替换默认存储
func NewMemoryStore(collectNum int, expiration time.Duration) Store {
	s := new(memoryStore)
	s.digitsById = make(map[string]string)
	s.idByTime = list.New()
	s.collectNum = collectNum
	s.expiration = expiration
	return s
}

// Set 存储验证码ID和答案
// 存储后检查是否需要触发垃圾回收
func (s *memoryStore) Set(id string, value string) error {
	s.Lock()
	s.digitsById[id] = value
	s.idByTime.PushBack(idByTimeValue{time.Now(), id})
	s.numStored++
	needCollect := s.numStored > s.collectNum
	s.Unlock()
	if needCollect {
		go s.collect()
	}
	return nil
}

// Verify 验证验证码答案
// id: 验证码ID
// answer: 用户输入的答案
// clear: 验证后是否清除
func (s *memoryStore) Verify(id, answer string, clear bool) bool {
	if id == "" || answer == "" {
		return false
	}
	v := s.Get(id, clear)
	return strings.EqualFold(v, answer)
}

// Get 获取验证码答案
// id: 验证码ID
// clear: 是否在获取后删除
func (s *memoryStore) Get(id string, clear bool) (value string) {
	if !clear {
		// 不需要清除时使用读锁
		s.RLock()
		defer s.RUnlock()
	} else {
		s.Lock()
		defer s.Unlock()
	}
	value, ok := s.digitsById[id]
	if !ok {
		return
	}
	if clear {
		delete(s.digitsById, id)
	}
	return
}

// collect 垃圾回收，清理过期验证码
func (s *memoryStore) collect() {
	now := time.Now()
	s.Lock()
	defer s.Unlock()
	for e := s.idByTime.Front(); e != nil; {
		e = s.collectOne(e, now)
	}
}

// collectOne 清理单个过期验证码
func (s *memoryStore) collectOne(e *list.Element, specifyTime time.Time) *list.Element {

	ev, ok := e.Value.(idByTimeValue)
	if !ok {
		return nil
	}

	if ev.timestamp.Add(s.expiration).Before(specifyTime) {
		delete(s.digitsById, ev.id)
		next := e.Next()
		s.idByTime.Remove(e)
		s.numStored--
		return next
	}
	return nil
}
