<!-- The client on the computer: settings, safe system proxy, commands to offer, what must happen when it closes. Points to the operating system page for the details. -->

# The program on the computer

## Settings

A JSON file next to the program with: VPS address and port, key, certificate fingerprint, the list of lines by **adapter name** (for example `["Ethernet", "Wi-Fi"]`), links per line (16), local proxy address (127.0.0.1:1080), whether to turn on the system proxy, the list of direct sites.

Each line's adapter is looked up **at every new link**: this way an adapter that is unplugged and plugged back in, or that gets a new address, is found again on its own.

## Safe system proxy

- On start the program saves the current proxy settings in a file next to itself, then sets the system proxy to the address of its PAC file (`http://127.0.0.1:1080/proxy.pac`).
- On a normal exit (Ctrl+C, closing, service stop) it puts the saved settings back and deletes the file.
- On start, if the saved settings file still exists (the last exit was abrupt), it puts them back **before** anything else.
- If the program dies without restoring anything, the PAC does not answer and the system goes direct: the computer is not left without internet. Test it for real: kill the program and check that web pages still open.
- Only the traffic of apps that use the system proxy goes through the program: browsers, downloads, most apps. Video calls and video games go direct on their own, because they use UDP or ignore the proxy: tell the user.

## Direct sites

A site that refuses or distrusts the VPS address (a data center address) must go direct. The settings contain a list of "direct" domains, empty at first; the PAC file answers `DIRECT` for those domains and their subdomains (`dnsDomainIs`). Explain to the user how to add one: edit the list and restart the program, or a dedicated command.

## Tray icon (optional)

If the user wants it, the client shows an icon in the notification area (Windows), in the menu bar (macOS) or in the system tray (Linux desktops that have one). In Go the `fyne.io/systray` library covers all three.

- The icon tells at a glance whether the system is on, off or in trouble (for example a line down), with a different color for each state.
- Hovering shows the speed of each line; the menu lists the lines with their state and offers **On / Off**. Off stops the tunnel and puts the system proxy back as it was; On restarts it.
- The menu has a **line selector**: one check box per line. With two or more lines checked, they are combined through the VPS. With **a single line** checked, traffic goes **direct** on that line, without the VPS: websites and speed tests see the real provider of that line, and no VPS traffic is used. Lines that are not connected at the moment are shown but ignored. The choice is saved in the settings and kept at the next start. The same choice must also be available as a command, for users without the icon.
- The menu also opens the log and closes the program (with the same clean exit as Ctrl+C).
- The icon must never be the only way to stop the program: the command to remove autostart keeps working even without it.
- On Linux some desktops (GNOME without extensions) hide tray icons: tell the user, and fall back to the start and stop commands.

## Uninstall that does not need the AI

Before turning anything on (system proxy, autostart), the user must already have a way to remove everything that works **without the AI**: the AI may not be there when something goes wrong.

- While you work, write every change into an **undo list file** next to the program (what was changed, the value before, how to restore it): files and folders created, system proxy, autostart, Windows or network settings changed (for example `fMinimizeConnections`, IPv6), and on the VPS the service, the program, its folder, the firewall rule, the added SSH key.
- Provide an **uninstall script** next to the program that reads that file and undoes everything, on the computer and, through the project's SSH key, on the VPS. On Windows a `.cmd` file the user can double-click (asking for administrator rights by itself when needed); on macOS and Linux a script that can be run from the file manager or a terminal. It must not depend on the program running, on the AI, or on anything to download.
- **Test it before going live**: once the program works, run the uninstall, check that the computer and the VPS are back to their initial state (settings, proxy, services), then install again and only then turn on the system proxy and autostart. Tell the user where the uninstall script is and what it does.

## Commands to offer

- start the client and the server;
- install and remove **autostart** (removal stops the program and puts the system proxy back as it was; be careful not to kill yourself when stopping the processes with the same name);
- generate a new key;
- **diagnostic**: for each line it opens a connection bound to the adapter, as the real links do, and prints the public exit address.

## Per-system details

- Windows: systems/windows.md
- macOS: systems/macos.md
- Linux: systems/linux.md
