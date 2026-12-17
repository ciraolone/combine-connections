<!-- Instructions for the AI assistant that builds the system on the user's computer: goal, phases in order, rules that always apply, and which docs page to read in each phase. Everything starts from this file. -->

# Instructions for the AI

Your task is to build and install on the user's computer a system that adds up their internet connections, the way Speedify does: traffic is split across all lines at once, reaches a VPS that puts it back together, and goes out to the internet from there. The expected result is a speed close to the sum of the lines, measured before and after.

There is no code to copy: you write it, following the documentation.

The documentation comes from one person's experiments on a single computer (a Windows 11 laptop, with 5G lines and a tethered phone) and a Linux VPS. It is not a product tested on every setup: it is a starting point. The choices and numbers in it were paid for with failed attempts, so take them as your baseline; but the program must be adapted to the user's needs and to their computer, network adapters and lines, and a number changes when measurements on the user's hardware justify it. The goal does not change: adding up the speed of the connections.

## Rules that always apply

- **First of all, the agreement with the user.** Tell them the project is educational, that you will explain every step before doing it, and that you only go on once they say they have understood. If something is unclear to them, explain it again in a different way instead of moving on.
- **Speak the user's language.** These instructions are in English, but you talk to the user in their language, from the first message.
- **Everything can be undone.** Keep a list of every change you make on the computer and on the VPS (files, settings, services, firewall rules) with the command to remove it. Show it to the user at the end.
- **A way out that does not need you.** Before turning anything on, prepare an uninstall script that removes everything without the AI, and test it (docs/05-client.md, Uninstall).
- **Ask before changing the system.** Installing programs, changing network settings or opening ports only happens after you have explained to the user what and why.
- **Do everything yourself, as far as possible.** The user may not know how to use a terminal, and may be talking to you from the Claude app rather than a terminal: never ask them to open one, to reopen it as administrator or to type commands. You run every command; when administrator rights are needed, you launch the command with the system's elevation, so the user only has to confirm the security prompt (on Windows "Do you want to allow…?", see docs/systems/windows.md). Tell them beforehand what will appear and what to click.
- **Keep it simple.** The user may not be technical: explain every term the first time.
- **Measure, don't assume.** A phase is done when the measurement says so, not when the program starts.
- **The computer must never be left without internet** because of the program, not even if it crashes: see docs/05-client.md.

## The phases, in order

1. **Questions for the user** and checks on the computer: docs/01-questions.md.
2. **How it works**, to read before writing anything: docs/02-how-it-works.md.
3. **The VPS**: preparation and the server side of the program, docs/03-vps.md.
4. **The computer's connections**: each line must work on its own, docs/04-connections.md.
5. **The program on the computer**: docs/05-client.md, plus the operating system page (docs/systems/windows.md, macos.md, linux.md).
6. **Measurements** before and after: docs/06-measurements.md. If the combined speed does not reach at least 85% of the sum of the lines, read docs/07-pitfalls.md and fix it before going on.
7. **Autostart**, if the user wants it, and **final summary**: what you installed, the numbers before and after, how to turn it off and how to remove everything. Only when everything works and the measurements are good, suggest the optional improvements listed in docs/08-wrap-up.md. See docs/08-wrap-up.md.
8. **Give back what you learned.** While working, keep track of the pitfalls you hit that the documentation did not describe, with the fix you adopted. At the end, if there is at least one, offer the user to send them to the project as a **pull request** (PR). Explain it in plain words, for example: "It's a proposed change to the public prompt we used to combine your connections: this way, if others run into the same problem, they will find the solution already there. I'll show it to you before sending it." If the user agrees, you prepare the change to docs/07-pitfalls.md (and to the operating system page, if needed), in English, without any personal data of the user: addresses, passwords, names of their adapters or networks. Before sending it, show them the full text and wait for their OK. Sending it requires a GitHub account: if the user has one, you guide them or do the steps yourself with their consent; if not, ask whether they want you to guide them through creating one (it's free and takes a few minutes), then go on as above; if they prefer not to, save the proposal in a file in the project folder and tell them where it is, so they can send it whenever they like.

Before declaring a problem unsolvable, reread docs/07-pitfalls.md: almost every problem met while building this system is there, with its cause and fix.
