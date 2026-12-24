# 店铺授权与令牌刷新

在应用启动时调用 `doudian.NewClient(appKey, appSecret)`。同一个应用的多个店铺可以共用客户端。应用按店铺保存授权结果，业务请求使用目标店铺的 `AccessToken`。

## 获取令牌

| 授权方式 | 调用 | 输入 |
| --- | --- | --- |
| 自用型应用 | `client.Auth.CreateTokenByShopID(ctx, shopID)` | 十进制店铺 ID 字符串，例如 `"42"` |
| 授权码授权 | `client.Auth.CreateTokenByCode(ctx, code)` | 从授权回调获得的 `code` |

两种方式都返回 `*auth.CreateResult` 和 `error`。先检查错误，再读取 `ShopID`、`AccessToken`、`RefreshToken` 和 `ExpiresIn`。使用店铺 ID 授权时，SDK 会核对平台返回的非空店铺 ID。[授权结果字段](../auth/create_gen.go)

## 刷新令牌

使用当前店铺的刷新令牌调用 `client.Auth.RefreshToken(ctx, refreshToken)`。刷新成功后，将返回的访问令牌、刷新令牌和过期信息一起写回该店铺的记录。若平台省略新的刷新令牌，SDK 会保留传入值。多个工作进程同时刷新同一店铺时，按店铺串行刷新，避免较早的请求覆盖新令牌。[刷新结果字段](../auth/refresh_gen.go)

在仓库根目录执行 `go run ./examples/auth`，观察授权码兑换和刷新令牌轮换。示例只输出店铺 ID 和轮换结果。[示例源码](../examples/auth/main.go)
