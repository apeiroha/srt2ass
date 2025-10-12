# srt2ass

一个简单、健壮的Go库, 用于将SRT字幕格式转换为ASS格式.

## 特性

- **流式处理**: 使用 `io.Reader` 和 `io.Writer` 进行高效的流式转换, 内存占用低.
- **健壮的错误处理**: 能够自动跳过格式错误的SRT块, 并在转换结束时返回所有错误的集合.
- **BOM 兼容**: 自动检测并跳过UTF-8 BOM.
- **灵活的API**: 提供 `Convert` 和 `ConvertFromProducer` 两种函数, 满足不同使用场景.
- **完善的测试**: 包含全面的单元测试和基于文件的测试.

## 安装

```bash
go get github.com/apeiroha/srt2ass
```

## 快速上手

下面是一个基本的使用示例:

```go
package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/apeiroha/srt2ass"
)

func main() {
	srtContent := `
1
00:00:01,000 --> 00:00:02,000
你好, 世界.

2
00:00:03,000 --> 00:00:04,000
这是一个测试.
`

	srtReader := strings.NewReader(srtContent)
	assWriter := &strings.Builder{}

	errors := srt2ass.Convert(srtReader, assWriter)
	if len(errors) > 0 {
		for _, err := range errors {
			log.Printf("转换过程中发生错误: %v", err)
		}
	}

	fmt.Println(assWriter.String())

	// 你也可以轻松地处理文件:
	// srtFile, err := os.Open("input.srt")
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// defer srtFile.Close()

	// assFile, err := os.Create("output.ass")
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// defer assFile.Close()

	// srt2ass.Convert(srtFile, assFile)
}
```

## 许可证

本项目使用 [Mozilla Public License 2.0](LICENSE) 许可证.