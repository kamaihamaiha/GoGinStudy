## 错误处理

- 启动服务后，可能之前的端口被占用，查看端口进程: ``lsof -nP -iTCP:8080 -sTCP:LISTEN``
    - 强制杀死进程: ``kill -9 xxx(pid)``
- 安装 gin 框架后，在代码中引入 gin, 无法识别 "github.com/gin-gonic/gin"
  - 搞了好久，原来是因为 goproxy 代理问题
    - IDE 中设置 GOPROXY=https://goproxy.cn,direct 就好了