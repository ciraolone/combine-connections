<!-- Problems met while building and measuring the system, with cause and fix. Reread before declaring a problem unsolvable. New pitfalls found by users arrive here through pull requests. -->

# Known pitfalls

## Connecting the lines

- **Same line twice.** Wi-Fi and cable to the same router do not add up: they leave with the same public address. The same provider is fine, as long as the lines are physically separate (two SIMs, two routers).
- **Windows turns off Wi-Fi when a cable is connected.** "General failure" when going out through Wi-Fi: policy `fMinimizeConnections = 0` (04-connections.md).
- **Link not bound to the adapter.** With only the source address, Linux and sometimes Windows leave through the default route: everything seems to work but goes over a single line. Use each system's option (pages in systems/) and watch the per-line statistics.
- **IPv6 bypasses the adapter choice** and makes measurements wrong.
- **A single Wi-Fi adapter:** the second hotspot must be connected via USB, not over Wi-Fi.
- **Checking lines with curl on Windows.** Binding only the address, the request from Wi-Fi may not go out at all and make you think the line is broken: check with the program's diagnostic.
- **JSON settings with a BOM** written by PowerShell 5.1: the program does not start. See systems/windows.md.
- **Phone tethering the home Wi-Fi.** The phone was connected to the home Wi-Fi, so USB tethering shared the same line as the computer's Wi-Fi: both lines each delivered ~300 Mbit/s alone but only ~150 each when combined, and the AI wrongly blamed the VPS. The server logs showed all links arriving from the same public address. Turn off Wi-Fi on the phone.
- **Phone tethering drops.** A phone in standby may stop USB tethering in the middle of the work: the adapter disappears. Ask the user to keep it awake and charging.

## Speed

- **Congestion control.** With CUBIC, the default, a 5G line inside the tunnel delivered 145-229 Mbit/s against 275-332 direct. With **BBR on the server's sockets** the problem disappeared. Set it per socket, not for the whole VPS.
- **Too few links per line.** With 4 links per line the tunnel did not use the lines fully. With 8, two 5G lines combined gave between 270 and 435 Mbit/s on speedtest.net; with **16**, on the same lines the same afternoon, 606, 609 and 620 Mbit/s.
- **Long queues = delay.** A shared queue of 256 chunks or a 2 MB send buffer per link: ping under load above one second. Use a 16-chunk queue, a 128 KB client send buffer, TCP_NOTSENT_LOWAT at 128 KB on the server.
- **Round-robin scheduling.** Handing chunks to the lines in turn makes the fast line wait behind the slow one: each link must take the next chunk when it has room.
- **A single TCP stream per line** does not fill a distant line: that is why there are 16 links per line.
- **A very slow line drags the others down.** With a line ten times slower and with much higher delay under load (Wi-Fi at 27 Mbit/s and 529 ms, phone at 336 Mbit/s and 170 ms), the combined speed came out lower than the fast line alone: the chunks waiting on the slow line hold up the in-order delivery of everything else. The home system this project comes from keeps a line out of the combination when its delay is more than 40 ms above the fastest line's, and lets it back in only after a long stretch of good health. Measure each line's delay under load, and leave out (or give very little to) a line that is much slower or much more delayed than the others.
- **Per-stream window too small for a loaded line.** On mobile lines the delay under load can reach half a second: a 16 MB per-stream window then caps a single download at about 16 MB / 0.5 s ≈ 250 Mbit/s, no matter how many lines there are (with 4 parallel downloads the same lines added up fine). Size the window to at least the combined bandwidth times the delay under load, for example 32-64 MB.
- **Abandoned approaches:** Linux virtual machines on Windows (VirtualBox on top of Hyper-V stopped at about 50 Mbit/s); WSL (Microsoft's kernel has no MPTCP); kernel MPTCP only works if the computer runs Linux and needs an MPTCP server: not used here, to stay the same on every system.

## Reliability

- **A line dropping mid-download.** Without acknowledgments and resending, the chunks traveling on that line are lost and the connections hang forever.
- **Duplicates.** A resent chunk may arrive twice: the receiver drops sequence numbers already delivered.
- **Computer without internet.** A fixed proxy left on by a dead program blocks everything: use the PAC with a `DIRECT` fallback and restore the settings on exit and on the next start.
- **Windows keeps going direct after a crash.** Once the PAC failed to answer, Windows cached the failure and ignored the PAC even after the program restarted: use a different PAC address at each start (systems/windows.md).
- **Removal that kills itself.** Stopping "all the program's processes" from the program itself kills it before it restores the proxy: exclude your own process.
- **Forgotten sessions on the server.** Without cleanup, memory grows over days.

## Measurements

- **Different tools give different numbers.** Always compare the same tool against the same server.
- **Upload counted by curl** includes bytes sitting in buffers and is inflated: look at the program's statistics.
- **The command-line Speedtest does not use the proxy:** measure the combined lines from the browser.
- **Mobile lines** change from minute to minute: measure before and after one right after the other.
- **Downloads too short.** A 50 MB download ends during the slow start of the connection and understates the speed: measure sustained transfers (at least 20-30 seconds) and read the steady-state speed from the program's per-line statistics.
- **Test servers that block repeated tests.** Cloudflare's speed endpoint refuses downloads above about 100 MB (403) and, after many requests from the VPS address, answers 429 (too many requests); some Hetzner test servers were unreachable. OVH (`https://proof.ovh.net/files/`) and thinkbroadband held up to repeated tests. A built-in speed test in the program (the server sends generated data to the client) measures the tunnel without depending on anyone else's server.
