# go-shentong

神通数据库 ACI Go 驱动。

## 安装

```shell
go get github.com/Mystery00/go-shentong
```

本仓库已内置神通 ACI 头文件和常见平台客户端库，来源记录见 [third_party/shentong/aci/README.md](third_party/shentong/aci/README.md)。

默认 `aci.pc` 指向 Linux `amd64` 客户端库：

```text
prefix=${pcfiledir}
includedir=${prefix}/third_party/shentong/aci/include
libdir=${prefix}/third_party/shentong/aci/lib/amd64

Name: aci
Description: ShenTong Database Client
Version: 7.0.8
Cflags: -I${includedir}
Libs: -L${libdir} -laci
```

如果目标平台不是 Linux `amd64`，复制一份 `aci.pc` 或在本地构建环境中覆盖 `libdir`，指向对应目录：

```text
third_party/shentong/aci/lib/amd64/libaci.so
third_party/shentong/aci/lib/arm64/libaci.so
third_party/shentong/aci/lib/loong64/libaci.so
third_party/shentong/aci/lib/mips64/libaci.so
third_party/shentong/aci/lib/sw64/libaci.so
third_party/shentong/aci/lib/win64/aci.dll
third_party/shentong/aci/lib/win64/aci.lib
third_party/shentong/aci/lib/win64/pthreadVC2_x64.dll
```

## 编译

设置 `PKG_CONFIG_PATH` 指向仓库根目录，并设置运行期动态库路径：

```shell
export PKG_CONFIG_PATH="$(pwd)"
export LD_LIBRARY_PATH="$(pwd)/third_party/shentong/aci/lib/amd64:${LD_LIBRARY_PATH:-}"
go build ./...
```

在 macOS 上交叉或本地编译 Linux 目标时，仍需要可用的 Linux C 工具链和目标平台动态库；本仓库内置库只减少 ACI 文件准备成本，不替代系统级 cgo 交叉编译环境。

## 使用

注册驱动后通过 `database/sql` 打开连接：

```go
package main

import (
	"database/sql"

	shentong "github.com/Mystery00/go-shentong"
)

func main() {
	shentong.Init()

	db, err := sql.Open("aci", "SYSDBA/SYSDBA@127.0.0.1:2003?questionph=true")
	if err != nil {
		panic(err)
	}
	defer db.Close()
}
```

如果数据库实例必须显式指定服务名或库名，可以在端口后追加 `/数据库名`：

```text
SYSDBA/SYSDBA@127.0.0.1:2003/OSCRDB?questionph=true
```

## 目录结构

```text
.
├── aci.go
├── aci.go.h
├── aci.pc
├── c_helpers.go
├── connection.go
├── connector.go
├── docs
│   └── shentong-mmp-docker.md
├── dsn.go
├── e2e_test.go
├── globals.go
├── go.mod
├── rows.go
├── statement.go
└── third_party
    └── shentong
        └── aci
            ├── README.md
            ├── include
            │   ├── aci.h
            │   ├── aciapi.h
            │   ├── acidef.h
            │   ├── aciext.h
            │   ├── acitype.h
            │   └── oci.h
            └── lib
                ├── amd64
                ├── arm64
                ├── loong64
                ├── mips64
                ├── sw64
                └── win64
```

## CI 与 E2E

本仓库的 GitHub Actions 固定使用 Go `1.25.8`，并在 CI 中启动神通数据库容器：

```text
shentongdata/shentongdb:7.0.8.191204-342
```

CI 会校验仓库内置 `third_party/shentong/aci/lib/amd64/libaci.so` 的 Git blob SHA，使用根目录 `aci.pc` 编译驱动，再执行普通构建测试和带 `e2e` build tag 的真实数据库测试。

E2E 默认不会在本地运行，只有设置 `SHENTONG_E2E_DSN` 时才会连接数据库：

```shell
PKG_CONFIG_PATH="$(pwd)" \
LD_LIBRARY_PATH="$(pwd)/third_party/shentong/aci/lib/amd64:${LD_LIBRARY_PATH:-}" \
SHENTONG_E2E_DSN='SYSDBA/SYSDBA@127.0.0.1:2003?questionph=true' \
go test -tags e2e -count=1 -v ./...
```

当前 CI 默认端口使用 `2003`，默认 DSN 不显式指定库名，由容器内数据库实例决定连接目标。如果镜像初始化参数要求显式库名，只需要在 `.github/workflows/ci.yml` 的 `SHENTONG_E2E_DSN` 中追加 `/数据库名`。

MMP/MMPD Docker 部署仍处于探索阶段，记录见 [docs/shentong-mmp-docker.md](docs/shentong-mmp-docker.md)。
