# go-pingdom

想确认几个站点还活着不，还得一个个开浏览器刷？太费劲了。

对多个 URL 做 HTTP 健康检查，报告每个的可用状态和响应耗时。

## 安装

```bash
go build -o go-pingdom.exe
```

## 用法

```bash
go-pingdom https://example.com https://gitee.com
go-pingdom -t 3s https://example.com     # 超时 3 秒
```

输出示例：

```
OK    https://example.com  200 84ms
FAIL  https://不存在的域名   dial tcp: ...
```

## 测试

```bash
go test ./...
```

用 `httptest` 起了假服务，正常 200、404、超时、连不上四种情况都测了。

## 说明

零依赖纯 Go，用标准库 `net/http` 发 GET。
