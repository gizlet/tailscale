## 让掌机加入你的 tailnet

Tailscale 把你的设备连成一个私有网络（tailnet），无论它们在哪里。安装这个服务后，掌机也会加入：在电脑或手机上用 Tailscale 名称或地址访问它，用 `scp` 拷贝存档和 ROM，或者随时随地打开终端，无需在路由器上开放端口。

- **在掌机上登录。** 打开 **服务 → Tailscale → 打开设置**，按 **登录**，再用手机扫描二维码。也可以使用 Auth Key 登录。
- **设置一目了然。** 设置里显示你的账户、tailnet 和 Tailscale 地址，可以开关连接、Tailscale SSH 和阻止传入连接，还能修改设备在 tailnet 中的名称。
- **在后台运行。** 可以随掌机开机启动，玩游戏时继续运行。
- **使用你自己的账号。** 用你已有的 Tailscale 账号登录，不会与 gizlet 共享任何信息。
- **不改动系统。** 它使用 Tailscale 的用户态网络，不修改路由、防火墙规则或 DNS 设置，卸载时会删除它保存的全部内容。

## 开始使用

1. 让掌机连上 Wi-Fi，在商店的 **服务** 中安装 Tailscale。
2. 打开 **服务 → Tailscale**，选择 **打开设置**，按 **登录**。
3. 用手机扫描二维码并登录你的 Tailscale 账号。之后设置里会显示掌机的 Tailscale 地址。按 Fn 退出设置。

在 tailnet 中的其他设备上，用 `ssh root@<设备名称>` 即可连接掌机（需在 **设置** 中打开 SSH，或打开 **Tailscale SSH**）。设置需要 Gizlet OS 0.4.30 或更新版本；在旧版本上，请按[使用指南](https://github.com/gizlet/tailscale#readme)通过 SSH 登录，指南还介绍了 Auth Key、命令行和卸载。

这是开源 [Tailscale](https://github.com/tailscale/tailscale) 客户端的非官方构建，并非由 Tailscale Inc. 制作或提供支持。
