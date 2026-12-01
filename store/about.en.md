## Your handheld on your tailnet

Tailscale connects your devices into a private network, your *tailnet*, wherever they are. With this service your handheld joins it too: reach it from your laptop or phone by its Tailscale name or address, copy saves and ROMs with `scp`, or open a shell from anywhere, without opening ports on your router.

- **Sign in on the handheld.** Open **Services → Tailscale → Open settings**, press **Sign in** and scan the code with your phone. An auth key works too.
- **Settings at hand.** Its settings show your account, tailnet and Tailscale address, and turns the connection, Tailscale SSH and blocking incoming connections on or off. It also renames the device in your tailnet.
- **Runs in the background.** It starts with the handheld if you want and keeps running while you play.
- **Your own account.** Sign in with the Tailscale account you already use. Nothing is shared with gizlet.
- **Leaves the system alone.** It uses Tailscale's userspace networking, so it changes no routes, firewall rules or DNS settings, and uninstalling it removes everything it stored.

## Getting started

1. Connect the handheld to Wi-Fi and install Tailscale from the Store's **Services**.
2. Open **Services → Tailscale**, choose **Open settings** and press **Sign in**.
3. Scan the code with your phone and sign in to your Tailscale account. The settings then show the handheld's Tailscale address. Press Fn to leave settings.

From another device on your tailnet, `ssh root@<device name>` reaches the handheld while SSH is on in **Settings**, or with **Tailscale SSH** on. The settings need Gizlet OS 0.4.30 or newer; on older releases sign in over SSH as the [guide](https://github.com/gizlet/tailscale#readme) shows, which also covers auth keys, the command line and uninstalling.

This is an unofficial build of the open-source [Tailscale](https://github.com/tailscale/tailscale) client, not made or supported by Tailscale Inc.
