<!-- How to measure honestly the speed of the lines on their own and combined, with which tools and which results to expect. -->

# Measurements

The goal is to show the user comparable numbers before and after. Wrong measurements are the first source of wrong conclusions: always compare **the same tool against the same server**.

## Before: each line on its own

- Ookla's command-line Speedtest (free, a single file to download into the program folder), bound to one line at a time with `--ip=<adapter address>` (or `--interface`), against **a fixed server close to the VPS** (`-s <id>`; IDs can be found with `https://www.speedtest.net/api/js/servers?engine=js&search=<city>`). Different servers give numbers that cannot be compared.
- If the command fails with "Cannot open socket", it is almost always IPv6: see 04-connections.md.
- Write down download, upload and ping under load for each line.

## After: combined lines

- Speedtest in the browser (it goes through the system proxy) against **the same server**: on speedtest.net the address `https://www.speedtest.net/server/<id>` pins the server. The command-line Speedtest does not use the proxy and cannot measure the combined lines.
- While it runs, watch the program's per-line statistics: both lines must be working.
- Use sustained transfers (at least 20-30 seconds) from test servers that tolerate repeated requests, and read the steady-state speed: see the Measurements section of 07-pitfalls.md. A built-in speed test (the server sends generated data) is the cleanest way to measure the tunnel itself.
- A steadier backup test: several parallel downloads with curl through the proxy (`--socks5-hostname 127.0.0.1:1080`) and the same downloads bound to one line at a time. Even **a single download** must be faster than the best line on its own: it is the most convincing result to show.

## What to expect

- The ceiling is the **sum of the lines**: double the speed of one line only shows up if the two lines are equal. In the reference tests: download at 99% of the sum, upload at 96%.
- Idle ping goes up slightly (the trip goes through the VPS). Ping under load must stay comparable to that of the lines on their own; if it goes above one second, the queues are too long (07-pitfalls.md).
- Mobile lines change a lot within minutes: measure the lines alone and combined one right after the other, and repeat if the numbers look odd.
- Warn the user about data usage if a line has a cap.

## Reading the results

Below 85% of the sum, something needs fixing. The most useful check: measure **one line at a time inside the tunnel** (program started with a single line) and compare it with the same line direct. If a single line in the tunnel already delivers much less than direct, the problem is not the sum but the path: congestion control, number of links, queues (07-pitfalls.md).
