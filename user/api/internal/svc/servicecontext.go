// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"github.com/Dawanyezhi/my-go-im/user/api/internal/config"
)

type ServiceContext struct {
	Config config.Config
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config: c,
	}
}

type User struct {
	Id   int64  `json:"id"`
	Name string `json:"name"`
	Age  int64  `json:"age"`
}

var Users map[int64]User

// 初始化用户数据
func init() {
	// 初始化Users映射
	Users = make(map[int64]User)

	// 添加初始数据
	Users[1] = User{
		Id:   1,
		Name: "张三",
		Age:  25,
	}

	Users[2] = User{
		Id:   2,
		Name: "李四",
		Age:  30,
	}

	Users[3] = User{
		Id:   3,
		Name: "王五",
		Age:  28,
	}

	Users[4] = User{
		Id:   4,
		Name: "赵六",
		Age:  32,
	}

	Users[5] = User{
		Id:   5,
		Name: "钱七",
		Age:  27,
	}
}
