<!-- macOS details: binding a link to an adapter, system proxy, autostart. Not yet tested on a real Mac: verify every step. -->

# macOS

This page has not been tested on a Mac yet: verify every step and tell the user.

- **Adapter names:** `en0`, `en1`… (`networksetup -listallhardwareports` tells which is Wi-Fi and which is the cable or the phone).
- **Binding a link to the adapter:** the socket option `IP_BOUND_IF` (level IPPROTO_IP, value 25) with the adapter index, plus binding to the IPv4 address.
- **System proxy:** with `networksetup`, for each active network service (`-listallnetworkservices`; those with an asterisk are disabled): read `-getautoproxyurl`, set `-setautoproxyurl <service> <PAC address>`, and on restore put back the previous address and state (`-setautoproxystate on|off`).
- **Autostart:** a user LaunchAgent in `~/Library/LaunchAgents` with `RunAtLoad` and `KeepAlive`, loaded with `launchctl`.
- **Permissions:** on first run macOS may block an unsigned program; the user unblocks it from System Settings → Privacy & Security.
