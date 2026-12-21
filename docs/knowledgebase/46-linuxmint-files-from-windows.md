# 46. Reaching the LinuxMint box's files from Windows

## Q: How can I access file system in Linux from my windows?

The factory now runs on the LinuxMint box (`<mint-user>@<mint-ip>`, since 2026-12-05). Its SSH server is already on, so every option below goes over SSH. Only the SSH route needs no admin rights on LinuxMint; a Windows share (Samba) needs `sudo` there.

**Step 0: let Windows log in.** Today only the WSL key (`~/.ssh/id_ed25519_mint` in WSL) is authorized on LinuxMint. Windows has its own key, `C:\Users\<you>\.ssh\id_rsa`. Add its public line to `~/.ssh/authorized_keys` on LinuxMint (owner's call there), then add to `C:\Users\<you>\.ssh\config`:

```
Host mint
    HostName <mint-ip>
    User <mint-user>
    IdentityFile ~/.ssh/id_rsa
```

Check in PowerShell: `ssh mint hostname` prints `LinuxMint`.

| Option | What you get | Install |
|---|---|---|
| **VS Code Remote-SSH** (recommended for editing code) | Open `~/_DEV/hivemill` or `~/factory` on LinuxMint as if local: explorer, editor, terminal, git | Extension "Remote - SSH", then "Connect to Host… → mint" |
| **WinSCP** | Two-pane file manager, drag and drop copies | WinSCP; new site: SFTP, host <mint-ip>, the LinuxMint user, private key `id_rsa` (WinSCP converts it to .ppk) |
| **SSHFS-Win** | A drive letter in File Explorer (`\\sshfs.k\mint\` …) | WinFsp + SSHFS-Win; in Explorer "Map network drive" → `\\sshfs.k\<mint-user>@<mint-ip>` |
| **Samba share** | A normal Windows share `\\<mint-ip>\nick` | On LinuxMint: `sudo apt install samba`, a share in `/etc/samba/smb.conf`, `sudo smbpasswd -a <mint-user>` (admin rights there) |
| **scp / sftp in PowerShell** | Copy single files | Already installed: `scp mint:~/factory/db/factory.db .` |

Notes:
- Do not edit `~/factory` by hand while the factory runs (it is the live checkout and DB); read it, or work in `~/_DEV/hivemill`.
- `\\wsl$\Ubuntu\home\dell` is the *WSL* filesystem on this laptop, not LinuxMint.
- The dashboard is separate: `ssh -i ~/.ssh/id_ed25519_mint -N -L 8765:127.0.0.1:8765 <mint-user>@<mint-ip>` in WSL, then `http://127.0.0.1:8765`.
- Not checked: none of these clients was installed or tested from Windows; the Windows key is not yet authorized on LinuxMint.

## Q: On Windows I can access another machine with `\\<ip>\d$`. Can I do the same on Linux Mint?

Yes, with **Samba**, Linux's implementation of the Windows file-sharing protocol (SMB). The difference: Windows creates the hidden admin shares (`C$`, `D$`) by itself; Linux has none until you define a share. Once it is set up, Explorer opens `\\<mint-ip>\<share>` the same way, and "Map network drive" gives it a letter.

On LinuxMint (needs `sudo`, so the owner runs it there):

```bash
sudo apt install -y samba
sudo smbpasswd -a <mint-user>          # a Samba password for that user (separate from the login password)
sudoedit /etc/samba/smb.conf           # add the share below at the end
sudo systemctl restart smbd
sudo ufw allow samba                   # only if the firewall is on (sudo ufw status)
```

Share for the home folder (recommended: you see `_DEV`, `factory`, everything of that user):

```ini
[nick]
   path = /home/nick
   valid users = nick
   read only = no
   browseable = yes
```

Then from Windows: `\\<mint-ip>\nick`, log in as that user with the Samba password.

- A whole-disk share like `d$` (`path = /`) is possible, but files outside the home folder belong to root, so you can read most of them and change almost none; and an open root share on the network is a bigger risk. The home folder share is the usual equivalent.
- Linux Mint also offers a right-click "Sharing Options" on a folder in its file manager (Nemo), which sets up a Samba share without editing the file.
- Not checked: Samba is not installed on LinuxMint yet; nothing above was run.

## Q: Can I access the root folder, and write there too?

Yes, with a second Samba share for `/`. Two levels of write:

1. `read only = no` alone: you act as the LinuxMint user, so you write only where that user may (home, `/tmp`, owned folders). Recommended.
2. `admin users = <mint-user>` as well: Samba acts as `root` for you, so you can change or delete anything, and new files are owned by root. Limit it to the laptop with `hosts allow = <laptop-ip>`.

The owner chose 2 on 2026-12-05. Share as set up:

```ini
[root]
   path = /
   valid users = <mint-user>
   read only = no
   admin users = <mint-user>
   hosts allow = <laptop-ip>
   browseable = yes
```

Traps met on the way: `sudoedit` opens a temp copy under `/var/tmp` (press Enter at "File Name to Write", then Ctrl+X; it copies back on exit); "Windows cannot access \\<ip>\<share>" came first from Samba not being installed (nothing on port 445), then from the `[root]` block never reaching `smb.conf`. `ufw` is active on LinuxMint, so `sudo ufw allow samba` is needed. The agent cannot run these: `sudo` needs the owner's password.

## Q: The share works from the laptop, but another Windows PC on the LAN gets "Windows cannot access \\<mint-ip>\<share>". Why?

Seen 2026-12-05 from a second Windows 10 PC (reached by Remote Desktop) after its address was added to the `[root]` share's `hosts allow`:

- `Test-NetConnection <mint-ip> -Port 445` gave `TcpTestSucceeded : True`, so the network path and `ufw` were fine; the failure was the login.
- Likely cause: Explorer logs in with that PC's own Windows user, which is not a Samba user; Samba's default `map to guest = Bad User` turns it into a guest, and Windows 10 refuses guest logons with only the generic "cannot access" box (not confirmed: Samba logged no reason).
- What worked: `net use \\<mint-ip>\<share> /user:<mint-user>` with the Samba password, typed in a normal PowerShell or Command Prompt window.
- Trap: in **PowerShell ISE** `net use … *` shows no password prompt and looks hung (nothing reaches the server). Use a normal console.
- Do not run `net use * /delete` inside a Remote Desktop session: it also drops the `\\TSCLIENT\…` drives (the client's own drives).
- Optional hardening on LinuxMint: `map to guest = never`, so Windows always asks for a login (not applied).

## Q: How do I open the laptop's drive (`\\<laptop-ip>\D$`) from the second Windows PC?

Seen 2026-12-05, laptop Windows 11 (account linked to a Microsoft account, administrator), second PC Windows 10:

- Log in as `MicrosoftAccount\<account email>` with the Microsoft account **password** (not the PIN). The first "password is invalid" line from `net use` is the client trying its own Windows login; the prompt after it is the real try.
- The laptop's Security log (`Get-WinEvent` IDs 4624/4625, filter on the client IP) tells the two failures apart: 4625 "unknown user name or bad password" = wrong password; 4624 success followed by "System error 5 / Access is denied" = the remote UAC limit on the `C$`/`D$` admin shares, which strips admin rights from local and Microsoft accounts logging in over the network.
- Checking the password on the laptop without logging out: `runas /user:MicrosoftAccount\<email> cmd` (a new window = accepted), or lock with Win+L and unlock with the password.
- Fix chosen: a normal share, `New-SmbShare -Name D -Path D:\ -FullAccess "<PC>\<user>"` in an admin PowerShell, then `\\<laptop-ip>\D`. Then the owner also set `LocalAccountTokenFilterPolicy = 1` (admin PowerShell, `HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System`), so `C$`/`D$`/… open too; it weakens the remote UAC protection (anyone with the password gets remote admin), undo with value `0`. `D$` must use the same login as an open `D` connection, else Windows error 1219 (one user name per server).
- "Network discovery" only makes the PC visible in the Network folder; "File and printer sharing" (Private profile) is what the share needs.
