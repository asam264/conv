# Conv

`conv` 是一个面向 Go 的泛型数据转换库，用于在基础类型、指针、结构体、切片、Map、`any` 和 Protocol Buffers 表示之间进行映射。

它适合 DTO、数据库模型、配置、RPC 消息和 API 响应之间的转换，减少重复的字段赋值与类型断言代码。

## 特性

- 泛型 API：`Convert`、`ConvertTo`、`OstrichConvert` 和两阶段转换。
- 基础类型互转：布尔、整数、浮点、复数、`uintptr`、字符串、`[]byte` 与 `[]rune`。
- 自动处理值与多级指针、`any` 和命名类型。
- 结构体字段映射：标签、别名、黑白名单、匿名字段、嵌套字段和无参方法。
- 切片与 Map 元素递归转换，支持 `struct -> map[string]string` 和 `struct -> map[string]any`。
- 可选的时间格式、最小时间、序列化、自定义转换器和 protobuf 转换器。
- 泛型工具函数位于 `internal/generics`，按 `gvalue`、`gslice`、`gmap`、`gptr` 和 `set` 分类。

## 安装

```bash
go get github.com/asam264/conv
```

要求 Go 1.24 或更高版本。

## 快速开始

```go
package main

import (
	"fmt"

	"github.com/asam264/conv"
)

type UserEntity struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type UserDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Age  string `json:"age"`
}

func main() {
	user, err := conv.Convert[UserDTO](UserEntity{ID: 1, Name: "Ada", Age: 37})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v\n", user) // {ID:1 Name:Ada Age:37}
}
```

`OstrichConvert` 会忽略错误并返回目标类型零值；仅适合允许失败降级的场景。

```go
id := conv.OstrichConvert[int]("42") // 42
```

## 常用转换

### 基础类型与指针

```go
number, err := conv.Convert[int64]("42")
enabled, err := conv.Convert[bool](1)
text, err := conv.Convert[string](123)

value := 7
asString, err := conv.Convert[*string](&value) // *string("7")
```

`nil` 指针转换到值类型时会得到零值；结构体和集合内部的 nil 指针可通过 `option.NilValuePolicy` 控制跳过或按零值继续转换。

### any 与集合

```go
data := map[string]any{
	"id":   "42",
	"tags": []any{"go", "conv"},
}

id, err := conv.Convert[int](data["id"])
tags, err := conv.Convert[[]string](data["tags"])

scores, err := conv.Convert[[]string]([]int{1, 2, 3})
// []string{"1", "2", "3"}
```

当需要稳定地以静态 `any` 类型预编译转换器时，使用 `NewConverterOf` 并提供 `*any` 原型：

```go
var source any = "42"
c, err := conv.NewConverterOf(int(0), &source)
var target int
err = c.Convert(&target, &source)
```

### 结构体字段映射

默认使用 `json` 标签；目标字段的 `conv` 标签优先级更高，用于指定源字段或方法名。

```go
type Source struct {
	UserID int `json:"user_id"`
}

type Target struct {
	ID string `json:"id" conv:"user_id"`
}

result, err := conv.Convert[Target](Source{UserID: 42})
// result.ID == "42"
```

可通过 option 控制映射：

```go
result, err := conv.Convert[Target](source,
	option.TagName("bson"),
	option.Alias("id", "user_id"),
	option.Banned("internal_field"),
	option.WhiteList("id", "profile.name"),
)
```

支持 `struct -> map[string]string` 和 `struct -> map[string]any`。当前不支持 `map -> struct` 或数组转换；这类转换会返回错误。

### 时间

```go
formatted, err := conv.Convert[string](time.Now(), option.TimeFormat(time.RFC3339))
parsed, err := conv.Convert[time.Time]("2025-01-02 03:04:05")

// 早于阈值的时间不写入目标。
formatted, err = conv.Convert[string](time.Now(), option.MinUnixBy(minTime))
```

可通过 `RegisterTimeWrapper[T]` 注册可转换为 `time.Time` 的自定义时间类型。

### Protocol Buffers

protobuf 转换需要显式启用：

```go
import (
	convextend "github.com/asam264/conv/extend"
	"github.com/asam264/conv/option"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

value, err := conv.Convert[*wrapperspb.StringValue]("hello", option.ConvProto())
text, err := conv.Convert[string](value, option.ConvProto())

// 也可一次性启用全局 protobuf 转换器；应在程序启动时调用。
convextend.ConvProto()
```

支持 protobuf wrappers、`structpb.Struct`、`structpb.ListValue`、`structpb.Value`、`timestamppb.Timestamp` 和 `durationpb.Duration`。

### 两阶段转换与自定义转换器

当源、目标之间没有直接转换器时，可通过中间类型转换：

```go
result, err := conv.TwoPhaseConv[Target, Intermediate](source,
	option.Phase(/* 第一阶段 option */),
	option.Phase(/* 第二阶段 option */),
)
```

`option.CustomConverter` 和 `option.CustomConverterV2` 可注册自定义转换规则；V2 转换器返回 `false` 时会跳过赋值。

## 实现与性能

Conv 会按源类型、目标类型和 option 缓存转换计划。基础类型转换使用预注册操作；结构体、切片和 Map 仅在构建计划时解析类型信息，执行时直接复用计划。相同类型的结构体转换采用浅拷贝，能够保留指针引用关系。

这是一套性能优先的实现，但性能仍取决于数据形状、指针层级、是否使用 `any`、序列化或 protobuf。请以实际工作负载编写 benchmark，而不要假设它一定优于手写代码。

## 注意事项

- Conv 主要用于读模型映射。转换后的对象与源对象可能共享引用；不要把它当作通用深拷贝工具。
- 除同类型浅拷贝场景外，不支持运行时循环引用数据；递归转换会无限展开。
- `StrBytesZeroCopy` 默认启用，`string` 与 `[]byte` 互转结果可能依赖源内存。需要隔离时使用 `option.StrBytesZeroCopy(false)`。
- `OstrichConvert` 会隐藏转换错误。生产关键路径优先使用 `Convert` 或 `ConvertTo` 并检查错误。
- Map 遍历没有顺序保证；如需稳定顺序，请在转换后排序。
- 自定义转换器和全局配置应在并发使用前完成注册与初始化。

## 测试

```bash
go test ./... -count=1
```

测试覆盖基础标量、指针、`any`、结构体、切片、Map、时间、转换选项和 protobuf 双向转换。详情见 [AI usage guide](docs/AI_USAGE.md) 中的支持边界。

## AI 与编码代理

仓库中的 AI/编码代理应先阅读 [docs/AI_USAGE.md](docs/AI_USAGE.md)，再评估是否可以使用 Conv 或已有泛型工具减少重复转换代码。

## License

本项目后续代码采用 [Apache License 2.0](LICENSE)。它源自 [petersunbag/coven](https://github.com/petersunbag/coven) 的 MIT 许可代码；上游版权和 MIT 许可全文保留在 [NOTICE](NOTICE)。
