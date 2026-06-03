# 神通 MMP Docker 部署探索

最后验证日期：2026-06-03

## 结论

当前仓库可以确认的事实只有两类：

- 驱动侧头文件暴露了 MPP 相关 ACI 属性：`ACI_ATTR_MPP_IMP`、`ACI_ATTR_MPP_LOAD_NODENUM` 和 `ACI_ATTR_ENABLE_DISPATCH`。
- 本次 CI 采用的单节点镜像为 `teamide/shentong:7.0.8`，目标是验证 go-shentong 在 Go 1.25.8 下可以通过仓库内置 ACI 客户端连接单节点神通数据库。
- 单节点镜像默认连接信息来自当前验证参考：端口 `2003`，用户名 `sysdba`，密码 `szoscar55`，默认数据库 `OSRDB`。

尚未确认的部分：

- `teamide/shentong:7.0.8` 是否内置 MMP/MMPD 多节点启动脚本。
- MMP 模式需要的节点角色、配置文件名、端口矩阵和共享存储要求。
- 单镜像多容器部署时是否支持通过环境变量声明节点编号、调度节点和数据节点。

因此，MMP 暂不纳入默认 CI 阻塞路径。等单节点 E2E 在 CI 通过后，再基于容器日志、镜像内配置目录和官方文档补充可运行的多节点 workflow。

## 建议的 Docker 验证路径

1. 先拉起单节点容器，确认基础目录：

   ```bash
   docker run -d --name shentong-single -p 2003:2003 teamide/shentong:7.0.8
   docker exec shentong-single sh -lc 'env | sort; find "${SZ_OSCAR_HOME:-/}" -maxdepth 4 -type f | sort | head -200'
   ```

2. 在容器内搜索 MMP/MPP 配置线索：

   ```bash
   docker exec shentong-single sh -lc 'grep -RniE "mmp|mpp|dispatch|node|cluster" "${SZ_OSCAR_HOME:-/}" 2>/dev/null | head -200'
   ```

3. 若镜像内存在节点配置模板，使用 Docker Compose 建立一个最小网络：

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

4. 将镜像内确认过的 MMP 配置挂载到每个节点，避免在 workflow 中动态改容器内部状态。

5. 使用 go-shentong 的 E2E DSN 指向调度/入口节点：

   ```text
   sysdba/szoscar55@127.0.0.1:2003/OSRDB?questionph=true
   ```

   如果 MMP 入口节点要求显式服务名或库名，再在端口后追加 `/数据库名`。

## 后续验收标准

- MMP workflow 至少启动 2 个容器节点。
- E2E 可以通过入口节点完成建表、插入、查询和事务回滚。
- CI 日志需要输出节点配置摘要、监听端口和仓库内置 `third_party/shentong/aci/lib/amd64/libaci.so` 校验结果。
- 若 MMP 需要 license、共享存储或专用初始化命令，workflow 必须通过 GitHub Actions secret 或显式环境变量接入，不能在仓库中硬编码敏感信息。
