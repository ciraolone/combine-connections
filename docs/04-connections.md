<!-- How to prepare and check the computer's connections before combining them: one line per adapter, each working on its own, and the system settings that get in the way. -->

# The computer's connections

Before combining the lines, each one must reach the internet **on its own** through its adapter. If this does not work, the program will look like it works but will carry everything over one line.

## Checks

- Each adapter has an IPv4 address and its own route to the internet (gateway).
- Going out through each adapter reaches the internet, with that line's public address. On Linux and macOS, curl bound to the adapter (`--interface <name>`) is enough. On Windows, curl `--interface <address>` is not reliable: it only binds the source address, Windows may route through another adapter, and the request fails or leaves from the wrong line. The right check uses the same binding as the program (see systems/windows.md): give the program a **diagnostic** command that, for each line, opens a connection bound to the adapter and prints the public exit address. It is also useful later, when something goes wrong.
- To read the public address use a service that tolerates repeated requests, for example `https://api.ipify.org` or `https://www.cloudflare.com/cdn-cgi/trace`: ifconfig.co rate-limits close requests and stops answering.
- The lines must be **physically separate** (different routers, different SIM cards), not necessarily from different providers: two SIMs from the same provider, or home Wi-Fi and a phone from the same provider, still add up. The sign that two adapters are the same line is an **identical public exit address**, as happens with Wi-Fi and cable connected to the same router. Two different addresses are enough: no need to check the provider.

## Things that get in the way

- **Windows turns off Wi-Fi when a cable is connected.** The Wi-Fi adapter stays "connected" but Windows lets no traffic through (sends bound to its address fail with "General failure", and `Get-NetIPInterface` shows it Disconnected). It is fixed with the policy `fMinimizeConnections = 0` (DWORD) in `HKLM:\SOFTWARE\Policies\Microsoft\Windows\WcmSvc\GroupPolicy`, then restarting the WcmSvc service. Note it for the undo list.
- **IPv6.** If a line gets an IPv6 address, many programs leave from there over IPv6, bypassing the adapter choice; some measurements become wrong too (the command-line Speedtest bound to an IPv4 address fails with "Cannot open socket", or measures another line). The program works over IPv4: to measure the lines one by one, it is best to turn IPv6 off on the adapters involved during the measurements, asking the user and noting how to turn it back on.
- **Phone connected to the home Wi-Fi.** A phone in USB tethering shares the connection it is using at that moment: if it is connected to the same home Wi-Fi as the computer, the "second line" is the home line again, and the two lines share one cap (each one drops to half when combined). Turn off Wi-Fi on the phone so it uses mobile data, and check again.
- **Checking from the server side.** The surest check that the lines are separate is on the VPS: the server logs the public address each link comes from, and the links of different lines must come from different addresses.
- **Phone in USB tethering:** on Android it appears as a network adapter as soon as USB tethering is turned on; on iPhone the computer needs Apple's drivers (on Windows they come with the Apple Devices app or iTunes). Keep the phone unlocked or at least awake and charging: some phones stop tethering in standby.
