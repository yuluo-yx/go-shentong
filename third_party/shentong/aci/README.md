# 神通 ACI 客户端文件

最后验证日期：2026-06-03

本目录保存构建 go-shentong 所需的神通 ACI 头文件和客户端库，目的是减少 CI 与集成环境中手工复制 `libaci.so` 的步骤。

## 目录

```text
include/              ACI 头文件
lib/amd64/libaci.so   Linux amd64 客户端库
lib/arm64/libaci.so   Linux arm64 客户端库
lib/loong64/libaci.so Linux loong64 客户端库
lib/mips64/libaci.so  Linux mips64 客户端库
lib/sw64/libaci.so    Linux sw64 客户端库
lib/win64/            Windows x64 客户端库与运行期依赖
```

## 来源

客户端库来自公开仓库：

```text
https://github.com/team-ide/go-driver/tree/main/driver/shentong/go-aci/lib
```

本次下载通过 GitHub sparse checkout 获取上游 `driver/shentong/go-aci/lib` 目录，并使用 `git hash-object` 对每个文件做 Git blob SHA 校验。

| 文件 | 字节数 | 上游 Git blob SHA |
| --- | ---: | --- |
| `lib/amd64/libaci.so` | 2367808 | `916a5c91241193c1337cf089654473a6e8c1d59e` |
| `lib/arm64/libaci.so` | 2343672 | `afd890b9bb28920a1d1e1d2847f92f6ae8f56f1c` |
| `lib/loong64/libaci.so` | 2329488 | `d37be9e507eedfcb81cd99672cf8a3e190e22928` |
| `lib/mips64/libaci.so` | 2556488 | `c2e69ce607b9a596c0675cabde0491d3532dc8be` |
| `lib/sw64/libaci.so` | 2699688 | `e284817f722f86124f47a6e4f9fa8e478a18520a` |
| `lib/win64/aci.dll` | 2323968 | `74fc86d086556e6788a5a822117cc2d742b82abb` |
| `lib/win64/aci.lib` | 90138 | `5ae982713c212f5d3104974fec90cafdd9f71f1c` |
| `lib/win64/pthreadVC2_x64.dll` | 42496 | `8c2904638e5beba20175117db9e521f817045e2e` |

## 使用

默认根目录 `aci.pc` 指向 `lib/amd64/libaci.so`。其他平台需要复制或覆盖 `aci.pc` 中的 `libdir`，并设置对应的动态库搜索路径。

Linux amd64 示例：

```shell
export PKG_CONFIG_PATH="$(pwd)"
export LD_LIBRARY_PATH="$(pwd)/third_party/shentong/aci/lib/amd64:${LD_LIBRARY_PATH:-}"
go test -count=1 ./...
```

## 维护要求

升级这些二进制文件时，需要同步更新本文件中的来源、大小和 Git blob SHA，并在 CI 中至少校验当前默认平台 `amd64/libaci.so`。
