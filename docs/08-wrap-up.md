<!-- What to leave the user at the end: summary, how to turn it off, how to remove everything, keeping secrets safe. -->

# Final summary and undo

At the end give the user, in plain words:

- **The numbers**: each line on its own and the combined lines, download, upload and ping under load, against the same server.
- **How to turn it on and off**, and whether it starts on its own at boot.
- **The list of everything you changed**, on the computer and on the VPS, with the command to remove it: program and settings, autostart, system proxy, Windows or network settings changed for the measurements (Wi-Fi with cable, IPv6), service and firewall port on the VPS, added SSH key.
- **The secrets**: the shared key is in the computer's and the VPS's settings; whoever knows it can use the VPS as a way out. It must not be shared. If the root password went through the chat, suggest changing it.
- **The limit to remember**: with combined lines you go out with the VPS address; a site that causes trouble is added to the direct sites (05-client.md).

To remove everything: the uninstall script next to the program (05-client.md), already tested before going live. Tell the user where it is and that it works without you.

## Improvements to suggest at the end

Only when everything works and the measurements are good, offer the user these improvements, one line each, and build the ones they choose. Do not build them earlier: each one adds code that can break what already works.

1. **Phone as backup only.** The phone line stays idle and takes over only if the main line goes down: uninterrupted internet without spending the phone's data when it isn't needed. One click (or command) switches to "combined" when speed is needed.
2. **Data cap on the phone line.** After a set amount per day or month, the phone line leaves the combination on its own. Pairs well with the backup mode for limited plans.
3. **One-click speed test.** A built-in test in which the server sends generated data, so it does not depend on other people's test servers; in the tray menu if there is one.
4. **Notifications** when a line goes down or comes back.
5. **A small local web page with charts** of each line's speed and state over time.
