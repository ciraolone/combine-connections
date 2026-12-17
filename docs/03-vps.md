<!-- How to prepare the VPS: access, server program, key and certificate, firewall, system service, checks. -->

# The VPS

## Requirements

- **Tested provider:** the system was built and measured on Hostinger VPS (KVM plan with 2 vCPU and 8 GB RAM, Frankfurt data center), where it reached 611 Mbit/s combined: on that kind of VPS the server is not a bottleneck. Other providers work too, but have not been tested. If the combined speed stops below the sum, check that the lines are really separate (04-connections.md) before blaming the VPS.

- Recent Linux (Ubuntu 24.04 or later, Debian 12 or later), root SSH access, a public IPv4 address.
- The BBR kernel module (present in all recent Ubuntu and Debian kernels).
- Plenty of bandwidth in both directions, at least the sum of the user's lines.

## Steps

1. **Access.** Create an SSH key on the computer, dedicated to the project. The cleanest way to authorize it is for the user to paste it in the provider's panel (on Hostinger: the VPS panel, SSH keys section): this way the password never goes through the chat. If the user gives you the root password, use it only once to add the key to `/root/.ssh/authorized_keys`, then only the key; remind them that the password is now written in the chat history and that they should change it when the work is done. On Windows the SSH client does not accept a password from a program, only from the keyboard: for that one login you need a small helper (for example a Go program with the golang.org/x/crypto/ssh library).
2. **Check what is already there.** A VPS hosting other services must not be turned upside down: do not change global kernel settings, do not rewrite the firewall from scratch. The program's network settings (BBR, TCP_NOTSENT_LOWAT) go on its sockets, not on the system.
3. **Build the program** for Linux on the computer and copy it to the VPS (for example to `/usr/local/bin`).
4. **Shared key:** 32 random bytes, written as 64 hex digits, in the server and client settings. It is a secret: whoever knows it can use the VPS as a way out to the internet.
5. **Certificate:** the server creates it on first start in its settings folder and prints the SHA-256 fingerprint, to copy into the client settings. If the certificate is lost, the new fingerprint must be copied again.
6. **Firewall:** TCP port 8443 must be open for incoming connections. If the VPS has an active firewall (ufw, nftables, or the firewall in the provider's panel), add only that rule and note how to remove it.
7. **Service:** a systemd service with automatic restart and a high open-file limit (`LimitNOFILE=1048576`), started at boot.

## Checks

- The service is active and listening on 8443.
- The links' sockets use BBR: `ss -tin sport = :8443` shows `bbr`.
- From the VPS itself, downloading with several streams (for example 6 parallel curl downloads from a fast test server) gives much more than the sum of the user's lines: otherwise the VPS is the bottleneck.
