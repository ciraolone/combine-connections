<!-- Linux details, when Linux is the user's computer: binding a link to an adapter, system proxy, autostart. -->

# Linux (user's computer)

- **Adapter names:** `eth0`, `enp2s0`, `wlan0`, `wlp3s0`, `usb0` for a tethered phone.
- **Binding a link to the adapter:** `SO_BINDTODEVICE` with the adapter name (since kernel 5.7 no administrator rights are needed). With only the source address, Linux would still use the default route.
- **Each adapter needs its own route:** NetworkManager usually sets one default route per adapter with different priorities, and that is enough. An adapter without a gateway does not reach the internet.
- **System proxy:** a shared setting exists only on GNOME desktops (`gsettings`, schema `org.gnome.system.proxy`: `mode` = `auto` and `autoconfig-url` = PAC address); elsewhere explain to the user how to set the PAC in the browser. On restore, put the previous values back.
- **Autostart:** a user service (`~/.config/systemd/user/`, `systemctl --user enable --now`).
