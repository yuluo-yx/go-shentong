# go-shentong

神通数据库 ACI Go 驱动，基于 `database/sql` 使用。当前仓库已适配 Go `1.25.8`，并内置神通 ACI 头文件和常见平台客户端库，外部项目不需要再从数据库容器或安装目录手工复制 `libaci.so`。

## 运行环境

构建此驱动需要启用 cgo，并安装 C 编译工具链与 `pkg-config`。

Linux amd64 推荐环境：

```shell
sudo apt-get update
sudo apt-get install -y build-essential pkg-config
sudo apt-get install -y libaio1 || sudo apt-get install -y libaio1t64
```

当前默认 `aci.pc` 指向 Linux `amd64` 客户端库。其他平台需要将 `libdir` 指向对应目录：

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

macOS 目前没有内置 `.dylib`，建议使用 Linux 容器、Linux 虚拟机或 CI 环境构建运行。

## 外部项目集成

在业务项目中安装依赖：

```shell
go get github.com/Mystery00/go-shentong
```

构建前定位模块目录，并设置 `PKG_CONFIG_PATH` 和动态库搜索路径：

```shell
export SHENTONG_DRIVER_DIR="$(go list -m -f '{{.Dir}}' github.com/Mystery00/go-shentong)"
export PKG_CONFIG_PATH="$SHENTONG_DRIVER_DIR"
export LD_LIBRARY_PATH="$SHENTONG_DRIVER_DIR/third_party/shentong/aci/lib/amd64:${LD_LIBRARY_PATH:-}"
```

如果业务项目使用 `vendor/`，可以改为指向 vendored 模块目录：

```shell
export SHENTONG_DRIVER_DIR="$(pwd)/vendor/github.com/Mystery00/go-shentong"
export PKG_CONFIG_PATH="$SHENTONG_DRIVER_DIR"
export LD_LIBRARY_PATH="$SHENTONG_DRIVER_DIR/third_party/shentong/aci/lib/amd64:${LD_LIBRARY_PATH:-}"
```

`aci.pc` 内容如下，默认随仓库提交在根目录：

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

业务代码需要先注册驱动，再通过 `database/sql` 打开连接：

```go
package main

import (
	"database/sql"

	shentong "github.com/Mystery00/go-shentong"
)

func main() {
	shentong.Init()

	db, err := sql.Open("aci", "sysdba/szoscar55@127.0.0.1:2003/OSRDB?questionph=true")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		panic(err)
	}
}
```

DSN 格式：

```text
[用户名/密码@]主机[:端口][/数据库名][?参数]
```

常用示例：

```text
sysdba/szoscar55@127.0.0.1:2003/OSRDB?questionph=true
```

`questionph=true` 表示启用 `?` 占位符，适合 `database/sql` 常见写法。

## Docker 部署神通数据库

CI 和本地快速验证默认使用以下镜像：

```text
teamide/shentong:7.0.8
```

镜像默认连接信息：

```text
端口：2003
用户名：sysdba
密码：szoscar55
默认数据库：OSRDB
```

启动单节点容器：

```shell
docker pull teamide/shentong:7.0.8
docker run -itd --name shentong-2003 -p 2003:2003 teamide/shentong:7.0.8
docker logs -f shentong-2003
```

停止并删除容器：

```shell
docker stop shentong-2003
docker rm shentong-2003
```

Docker Compose 示例：

```yaml
services:
  shentong:
    image: teamide/shentong:7.0.8
    container_name: shentong-2003
    ports:
      - "2003:2003"
```

启动后使用以下 DSN 连接：

```text
sysdba/szoscar55@127.0.0.1:2003/OSRDB?questionph=true
```

## 本仓库开发验证

普通编译测试：

```shell
export PKG_CONFIG_PATH="$(pwd)"
export LD_LIBRARY_PATH="$(pwd)/third_party/shentong/aci/lib/amd64:${LD_LIBRARY_PATH:-}"
go test -count=1 ./...
```

真实数据库 E2E 测试需要先启动神通数据库容器，再设置 `SHENTONG_E2E_DSN`：

```shell
export PKG_CONFIG_PATH="$(pwd)"
export LD_LIBRARY_PATH="$(pwd)/third_party/shentong/aci/lib/amd64:${LD_LIBRARY_PATH:-}"
export SHENTONG_E2E_DSN='sysdba/szoscar55@127.0.0.1:2003/OSRDB?questionph=true'
go test -tags e2e -count=1 -v ./...
```

E2E 覆盖内容：

- 等待数据库端口和认证可用。
- 建表、插入、查询、删除测试表。
- 使用 `?` 占位符验证参数绑定。
- 使用事务回滚验证 `database/sql` 事务路径。

## CI

GitHub Actions workflow 位于 `.github/workflows/ci.yml`，当前流程：

1. 安装 Go `1.25.8`。
2. 安装 `pkg-config` 与 `libaio`。
3. 校验仓库内置 `third_party/shentong/aci/lib/amd64/libaci.so` 的 Git blob SHA。
4. 启动 `teamide/shentong:7.0.8` 容器。
5. 执行普通 `go test -count=1 ./...`。
6. 使用 `SHENTONG_E2E_DSN='sysdba/szoscar55@127.0.0.1:2003/OSRDB?questionph=true'` 执行 `go test -tags e2e -count=1 -v ./...`。

按照当前项目要求，真实数据库验证优先交给 CI 跑，本地不默认启动数据库容器。

## 目录结构

```text
.
├── .github
│   └── workflows
│       └── ci.yml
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

ACI 客户端库来源、大小和 Git blob SHA 记录见 [third_party/shentong/aci/README.md](third_party/shentong/aci/README.md)。

## MMP/MMPD Docker 探索

当前已确认单节点 Docker E2E 路径，MMP/MMPD 多节点部署还没有进入默认 CI 阻塞路径。后续探索时建议使用 `teamide/shentong:7.0.8` 建立多容器网络：

```yaml
services:
  shentong-mmp-1:
    image: teamide/shentong:7.0.8
    hostname: shentong-mmp-1
    ports:
      - "2003:2003"
    networks: [shentong-mmp]

  shentong-mmp-2:
    image: teamide/shentong:7.0.8
    hostname: shentong-mmp-2
    networks: [shentong-mmp]

networks:
  shentong-mmp:
    driver: bridge
```

待确认项：

- 镜像内是否提供 MMP/MMPD 多节点初始化脚本或配置模板。
- 节点角色、端口矩阵、共享存储和 license 要求。
- 入口节点 DSN 是否仍使用 `OSRDB`，以及是否需要额外调度节点参数。

更详细的探索记录见 [docs/shentong-mmp-docker.md](docs/shentong-mmp-docker.md)。
