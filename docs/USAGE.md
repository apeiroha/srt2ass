# 详细使用指南

本指南提供了 `srt2ass` 库的更详细用法, 包括错误处理和一些最佳实践.

## 核心函数: `Convert`

库的核心是 `Convert` 函数:

```go
func Convert(srtSource io.Reader, assDest io.Writer) []error
```

- `srtSource`: 任何实现了 `io.Reader` 接口的对象, 例如 `os.File`, `strings.Reader`, 或网络连接 `http.Response.Body`. 这是SRT数据的来源.
- `assDest`: 任何实现了 `io.Writer` 接口的对象, 例如 `os.File`, `bytes.Buffer`, 或 `strings.Builder`. 这是转换后的ASS数据的写入目标.
- `[]error`: 函数返回一个错误切片. 如果在转换过程中没有发生任何问题, 它将返回 `nil` 或一个空切片.

## 错误处理

`srt2ass` 的一个关键特性是其健壮的错误处理. 当在 `srtSource` 中遇到格式不正确的SRT块时, `Convert` 函数不会立即停止. 相反, 它会:
1.  记录一个描述该问题的 `error`.
2.  跳过整个格式错误的块.
3.  继续解析输入的其余部分.

所有在转换过程中遇到的错误都会被收集起来, 并在函数返回时一次性提供. 这种设计对于处理不完全规范或损坏的SRT文件非常有用.

### 错误处理示例

你应该始终检查 `Convert` 函数返回的错误切片.

```go
package main

import (
	"log"
	"os"

	"github.com/apeiroha/srt2ass"
)

func convertFile(inputPath, outputPath string) {
	srtFile, err := os.Open(inputPath)
	if err != nil {
		log.Fatalf("无法打开输入文件: %v", err)
	}
	defer srtFile.Close()

	assFile, err := os.Create(outputPath)
	if err != nil {
		log.Fatalf("无法创建输出文件: %v", err)
	}
	defer assFile.Close()

	errors := srt2ass.Convert(srtFile, assFile)

	if len(errors) > 0 {
		log.Printf("在转换文件 '%s' 时检测到 %d 个问题:", inputPath, len(errors))
		for i, e := range errors {
			log.Printf("  - 错误 %d: %v", i+1, e)
		}
	} else {
		log.Printf("文件 '%s' 已成功转换为 '%s'", inputPath, outputPath)
	}
}

func main() {
	// 假设我们有一个名为 "bad.srt" 的文件, 其中包含一些错误
	// convertFile("bad.srt", "output.ass")
}
```

## 预留的并发可能性

尽管当前版本的 `Convert` 函数是单线程顺序执行的, 但其基于 `io.Reader` 和 `io.Writer` 的接口设计为未来的并发优化预留了可能性. 例如, 可以实现一个包装器, 它在内部使用 goroutines 来并行化解析和转换步骤, 同时仍然向调用者暴露相同的简单接口.

目前, 简单的顺序执行模型对于大多数用例来说已经足够高效, 并且保证了输出的顺序与输入一致.

## 从数据生产者进行转换

在某些高级用例中, SRT数据可能不是来自一个现成的 `io.Reader` (如文件), 而是由另一个函数动态生成的. 为了简化这种情况, `srt2ass` 提供了 `ConvertFromProducer` 辅助函数.

### `SRTProducer` 类型

首先, 定义了生产者函数的类型:
```go
type SRTProducer func(writer io.Writer) error
```
任何符合此签名的函数都可以作为数据生产者. 它接收一个 `io.Writer`, 并应将其生成的SRT数据写入其中. 如果在生成过程中出错, 它应该返回一个 `error`.

### `ConvertFromProducer` 函数

该函数将你的生产者与转换器连接起来:
```go
func ConvertFromProducer(producer SRTProducer, assDest io.Writer) (parseErrors []error, producerError error)
```
它在内部处理了 `io.Pipe` 和 goroutine, 你无需关心这些细节.

### 使用示例

假设你有一个函数, 它从某个API获取数据并将其格式化为SRT.

```go
package main

import (
	"bytes"
	"fmt"
	"io"
	"log"

	"github.com/apeiroha/srt2ass"
)

// aFakeApiProducer 模拟一个函数, 它生成SRT数据.
func aFakeApiProducer(writer io.Writer) error {
	// 在真实场景中, 这里可能是复杂的逻辑, 如网络请求.
	srtData := `1
00:00:05,000 --> 00:00:07,000
这是由生产者动态生成的数据.
`
	_, err := io.WriteString(writer, srtData)
	if err != nil {
		// 如果写入管道时出错, 返回错误.
		return fmt.Errorf("写入时出错: %w", err)
	}
	return nil // 表示成功
}

func main() {
	var assOutput bytes.Buffer // 将转换后的ASS结果写入内存中的缓冲区

	parseErrors, producerError := srt2ass.ConvertFromProducer(aFakeApiProducer, &assOutput)

	if producerError != nil {
		log.Fatalf("数据生产者本身失败了: %v", producerError)
	}

	if len(parseErrors) > 0 {
		log.Println("在解析生产者数据时遇到以下问题:")
		for _, e := range parseErrors {
			log.Printf(" - %v", e)
		}
	}

	fmt.Println("转换成功!")
	fmt.Println(assOutput.String())
}
```
这个函数对于将 `srt2ass` 集成到更复杂的处理流水线中非常有用.