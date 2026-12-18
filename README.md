<!-- Repository home page, for people: what it is, what you need, the sentence to give your AI. The instructions for the AI are in AGENTS.md and in the docs folder. -->

# Combine connections

> **Before you start.** This project is educational. Your AI assistant will change network settings on your computer and set up a server: ask it to explain every step, and only go on once you have understood everything it is doing. Every change can be undone, but you remain responsible for what you install on your computer. The project comes from one person's experiments on a single computer: your AI will have to adapt it to your computer and your connections, and your results may differ from the ones in the video.

The project is explained step by step in [this video](https://youtu.be/XH8uLKCbWbk) (in Italian).

It adds up two or more internet connections on the same computer (for example your home Wi-Fi and your phone's hotspot, or two home lines) to download and upload faster, even a single file. It is the same idea as Speedify, but your AI builds it, on your computer and on a server of yours.

This repository contains no code: it contains the instructions and documentation an AI assistant working on your computer (Claude Code or similar) needs to build and install the system for you, on your operating system.

## What you need

- A Windows, macOS or Linux computer. So far it has been tested only on Windows 11: on macOS and Linux your AI will have to verify every step.
- At least two **separate** internet connections: two links to the same router do not add up.
- A Linux VPS, that is a small rented server acting as the other end: any provider works. Hostinger sponsors the video: if you choose Hostinger, [this link](https://www.hostg.xyz/SHKX1) and the code **CIRAOLO** give you a 10% discount, and using the affiliate link supports my free educational work.
- An AI assistant that can run commands on your computer, for example Claude Code.

## How to use it

Open your AI assistant and write:

> Clone https://github.com/ciraolone/combine-connections and follow the instructions in AGENTS.md to combine the internet connections of this computer.

You can write it in your own language: the AI will talk to you in it. It will ask you a few questions, prepare the VPS, write the program, measure the speed before and after and, if you want, make it start on its own when the computer turns on. Every change can be undone, and at the end it tells you how to remove everything.

## What to expect

The ceiling is the sum of your lines: with two similar lines the speed almost doubles, with one line much slower than the other the gain is smaller. In the video's test, on Windows with two 5G lines: 346 and 271 Mbit/s on their own, 611 combined.

## Contributing

If your AI runs into a problem the documentation does not cover, it will offer to send the fix as a pull request: that is how the next person finds the solution already there.

## License

The documentation is released under [Creative Commons Attribution 4.0](LICENSE): you can use, share and adapt it, also commercially, as long as you credit the author (Andrea Ciraolo, [@ciraolone](https://www.youtube.com/@ciraolone)).
