<!-- The architecture of the system and the protocol between computer and VPS, described as requirements: what each piece must do and with which numbers. Read it before writing the program. -->

# How it works

## The big picture

```
browser and apps ──► local proxy on the computer ──► 16 encrypted links per line ──► VPS ──► real website
                     (127.0.0.1:1080)                 (each link bound to the           (reassembles and
                                                        adapter of its line)              opens the connection)
```

A single program acts as **client** on the computer and as **server** on the VPS. **Go** is recommended: one codebase builds executables for Windows, macOS and Linux with nothing to install, and the standard library has everything (TLS, proxy, sockets).

## The client on the computer

- It opens a **local proxy** on 127.0.0.1:1080 that speaks both **SOCKS5** and **HTTP** (CONNECT for https, plain requests for http), telling them apart by the first byte (5 = SOCKS5).
- On the same address it serves a **PAC file** (`/proxy.pac`) saying: local and private addresses and the sites in the "direct" list go `DIRECT`, everything else `PROXY 127.0.0.1:1080; DIRECT`. The system proxy is set to this PAC, not to a fixed proxy: if the program stops, the PAC does not answer and the system goes direct on its own.
- For each line it opens **16 TCP links** to the VPS, each bound to the line's adapter (see the operating system page). With 4 links per line, on 5G lines the tunnel performed much worse than the direct line; with 8 it was uneven (between 270 and 435 Mbit/s on speedtest.net with two lines); with 16 it went above 600.
- Small send buffer on each link, **128 KB**; large receive buffer, 8 MB.

## The links

- **TLS 1.3** with a self-made certificate created by the server; the client recognizes it by its **SHA-256 fingerprint**, written in the settings (no certificate authority).
- As soon as a link opens, the client sends a **greeting**: 32 bytes of shared key (the same on client and server, compared in constant time) and a 16-byte session ID. The server groups by session all the links coming from the same computer, over any line.

## The chunks

Every connection opened by an app (a website, a download) becomes a numbered **stream**. Data travels in **chunks** with this header: type (1 byte), stream number (4), sequence number within the stream (4), length (2), then the data, 16 KB at most.

Chunk types: open (data = "host:port", sequence 0), data, close (end of data in that direction), stream acknowledgment (total bytes delivered, unordered), refusal (connection not opened or broken, unordered), link signal (see below).

## Scheduling

- All chunks to send go into **one short shared queue** (16 chunks). Each link takes the next chunk as soon as it has room: the faster line carries more on its own, with no calculations. A long queue (256 chunks) pushed the ping under load above one second.
- The receiver **puts the chunks of each stream back in order** using the sequence number and delivers them in the right order; it drops duplicates (sequence already delivered).
- **Flow control** per stream: a cap on the bytes sent and not yet delivered by the other end (16 MB in the first tests; on mobile lines with high delay under load it must be larger, see 07-pitfalls.md); the receiver sends an acknowledgment every 1 MB. This keeps memory bounded.
- Closing is half-close: "close" only closes the direction that has finished; the stream is removed when both have finished.

## Line health

- Every **250 ms** each link sends a signal with the number of chunks received on that link: it works as heartbeat and acknowledgment.
- The sender keeps chunks until they are acknowledged. If a link is silent for **4 seconds**, or one of its chunks stays unacknowledged for 4 seconds (line alive but stuck), the link is closed and the unacknowledged chunks are **resent over the other lines**.
- The client reopens dropped links every 2 seconds; a line with **three drops in two minutes** rests for one minute.
- Tested: cable unplugged for 15 seconds during a 1.5 GB download; the download continues on the other line and the file arrives identical.

## The server on the VPS

- It listens on TCP port 8443, receives the chunks and opens the connections to the real websites.
- It uses **BBR** congestion control **only on its own sockets** (TCP_CONGESTION option) and keeps the queue of unsent data short with **TCP_NOTSENT_LOWAT at 128 KB**. With CUBIC, the default, each 5G line in the tunnel delivered about two thirds of the direct line.
- It **refuses non-public addresses** (the VPS itself, private networks, 100.64.0.0/10, link-local, multicast), checking the real address at connection time, after name resolution.
- It closes sessions left without links for two minutes, with all their streams.

## Settings and log

- Settings in JSON files: on the computer next to the program (server, key, fingerprint, adapter names), on the VPS in /etc. On the command line, key and fingerprint are too long for Windows scheduled tasks.
- Log file with a cap (for example 5 MB, then start over). Per-line statistics (Mbit/s down and up every 2 seconds) are written only while traffic flows: they are also the best tool to see whether all lines are working.
