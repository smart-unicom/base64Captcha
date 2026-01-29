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

// Package base64Captcha 验证码包
// 支持数字、字母、算术、音频和数字字母混合验证码
// 用于快速开发Go语言的RESTful API、Web应用和后端服务
// 给定一个字符串标识符，返回base64编码的PNG图片字符串
package base64Captcha

import "strings"

// Captcha 验证码基本信息结构体
type Captcha struct {
	Driver Driver // 验证码驱动
	Store  Store  // 存储后端
}

// NewCaptcha 创建验证码实例
// driver: 验证码驱动(数字、字符串、数学等)
// store: 存储后端(内存、Redis等)
func NewCaptcha(driver Driver, store Store) *Captcha {
	return &Captcha{Driver: driver, Store: store}
}

// Generate 生成验证码
// 返回：验证码ID、base64编码的图片字符串、答案、错误
func (c *Captcha) Generate() (id, b64s, answer string, err error) {
	id, content, answer := c.Driver.GenerateIdQuestionAnswer()
	item, err := c.Driver.DrawCaptcha(content)
	if err != nil {
		return "", "", "", err
	}
	err = c.Store.Set(id, answer)
	if err != nil {
		return "", "", "", err
	}
	b64s = item.EncodeB64string()
	return
}

// Verify 验证验证码
// id: 验证码ID
// answer: 用户输入的答案
// clear: 验证后是否清除存储的验证码
// 返回：是否匹配
// 如果有多个验证码实例共享同一个存储，建议直接调用 store.Verify 方法
func (c *Captcha) Verify(id, answer string, clear bool) (match bool) {
	vv := c.Store.Get(id, clear)
	vv = strings.TrimSpace(vv)
	answer = strings.TrimSpace(answer)
	return strings.EqualFold(vv, answer)
}
