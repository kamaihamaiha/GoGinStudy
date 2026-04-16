## curl 用法

### 发POST请求
```text
curl -i -X POST http://127.0.0.1:8080/index \
  -H 'Content-Type: application/json' \
  -d '{"name":"zhangsan","age":18}'
```