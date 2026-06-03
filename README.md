# go-shentong
神通数据库官方驱动

# 安装
```shell
go get github.com/Mystery00/go-shentong
```

新建文件 aci.pc，内容如下：
```
includedir=%aci头文件%
libdir=%aci库文件%

Name: aci
Description: ShenTong Database Client
Version: 7.0.8
Cflags: -I${includedir}
Libs: -L${libdir} -laci
```

- aci头文件项目中已经带了，修改路径指向include就行，假设仓库源码存放在 /root/shentong 下，那么 includedir=/root/shentong/include/
- aci库文件需要根据部署平台从数据库中的安装目录中拷贝$SZ_OSCAR_HOME/aci/，比如在arm平台下，将$SZ_OSCAR_HOME/aci/arm64/libaci.so文件拷贝到仓库源码目录下，然后指定libdir为正确路径

如下，是一个示例：
```
includedir=/root/shentong/include/
libdir=/root/shentong/lib/linux64

Name: aci
Description: ShenTong Database Client
Version: 7.0.8
Cflags: -I${includedir}
Libs: -L${libdir} -laci
```
示例文件路径树如下，当前路径为仓库目录。
```
.
├── aci.go
├── aci.go.h
├── aci.pc
├── c_helpers.go
├── connection.go
├── connector.go
├── dsn.go
├── globals.go
├── go.mod
├── include
│   ├── aciapi.h
│   ├── acidef.h
│   ├── aciext.h
│   ├── aci.h
│   ├── acitype.h
│   └── oci.h
├── lib
│   ├── linux64
│   │   └── libaci.so
│   └── win64
│       ├── aci.dll
│       └── aci.lib
├── rows.go
├── statement.go
└── test
    └── test.go
```

# 编译
设置环境变量 `PKG_CONFIG_PATH` ，值为aci.pc所在目录，然后执行 go build 即可。

# 运行
记得先执行以下代码
```go
shentong.Init()
```

# CI 与 E2E
本仓库的 GitHub Actions 固定使用 Go `1.25.8`，并在 CI 中启动神通数据库容器：

```text
shentongdata/shentongdb:7.0.8.191204-342
```

CI 会从容器内探测并复制 `libaci.so`，生成临时 `aci.pc`，再执行普通构建测试和带 `e2e` build tag 的真实数据库测试。

E2E 默认不会在本地运行，只有设置 `SHENTONG_E2E_DSN` 时才会连接数据库：

```shell
SHENTONG_E2E_DSN='SYSDBA/SYSDBA@127.0.0.1:2003/OSCRDB?questionph=true' go test -tags e2e -count=1 -v ./...
```

当前 CI 默认端口参考本地已有 Oscar JDBC 配置示例，使用 `2003`；默认库名使用 `OSCRDB`。如果镜像实际初始化参数不同，只需要在 `.github/workflows/ci.yml` 的环境变量中调整 `SHENTONG_E2E_DSN`。

MMP/MMPD Docker 部署仍处于探索阶段，记录见 [docs/shentong-mmp-docker.md](docs/shentong-mmp-docker.md)。
