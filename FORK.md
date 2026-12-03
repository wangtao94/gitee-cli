# Fork 安全策略与维护

## API 白名单

默认只允许 Gitee 官方服务 `https://gitee.com:443`。CLI 在选定基础地址时验证其属于当前凭据主机，并在每次实际请求发出前检查协议、主机和端口，再添加令牌。重定向不能换源。来自 `--api-url` 或 `GITEE_API_URL` 的地址不会自动获准。已信任的企业源也不能成为另一个客户端的重定向目标。

企业实例需要由操作者在 `~/.gitee-cli/settings.json` 加入准确的源，例如：

```json
{
  "trusted_api_origins": ["https://gitee.example.com:9443"],
  "hosts": {
    "gitee.example.com:9443": {"token": "<该企业实例的令牌>"}
  }
}
```

保留现有配置项，并使用 `gitee --hostname gitee.example.com:9443` 或在配置中切换活跃主机。在不使用默认 `/api/v5` 时，可传同源的 `--api-url`。不得配置通配域或省略非默认端口。远程实例必须使用 HTTPS。仅为本地开发，显式配置的回环 IP 可用 HTTP，请勿使用真实令牌。

`GITEE_TOKEN` 仅用于官方源；企业实例用各自的配置项。已有的 `--token` 仍是显式传入当前实例令牌的覆盖选项，避免在共享终端或脚本命令行使用。若将 CLI 交给 Agent，仍要限制它访问或改写配置与凭据；该规则不是进程沙箱。

## GitHub Actions

- `CI` 保留上游质量门禁。 `Fork builds` 在 PR、master push 和手动触发时编译五个平台，并上传二进制与 SHA256 校验值，不自动发 Release。
- `master` 推送会触发上游同步的只读检查；也可手动运行 **Upstream sync**，不勾 `apply` 就不会写入。计划任务每天 02:23 UTC 运行，`wangtao94/gitee-cli` 默认在检查通过后更新 `master`。如要暂停定时写入，设仓库变量 `AUTO_SYNC_ENABLED=false`；其他 fork 需显式设为 `true`。GitHub Actions 和定时工作流须处于启用状态。无需配置个人 PAT。
- 同步从指定 upstream 的 `master` 创建候选合并提交。遇到冲突、构建或测试失败、工作流或核心来源策略变更、目标分支移动时，不发布。构建与测试任务只读，写入任务不执行候选代码，并仅推送已验证的提交，不强推。
- GitHub 的内建 token 不会在同步 push 后再触发 push workflows；同步在更新之前单独跑 vet、race tests 和相同五个平台的编译，并在同步运行里上传候选提交的构建产物。仓库分支规则仍生效。若 master 只准通过 PR 合入，直推会被拒绝，交给人工评审，不应关闭保护。
