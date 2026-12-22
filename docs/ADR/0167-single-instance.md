# 0167. Single-instance activation

Applications sharing writable state can claim a name before opening files.
The caller holds the claim through shutdown; the UI accepts activation only
while the first window is live. A second launch waits for the UI to acknowledge
activation. An unresponsive owner prevents a second writer.

Linux binds an abstract Unix socket. macOS uses a private directory and an
advisory lock held across stale socket removal, listening and unlinking. Both
peers check the effective user ID. The only request is an activation token
prefixed by a two-byte length (maximum 4096 bytes); the reply is one byte.
No commands or paths are executed. Wayland uses xdg-activation-v1 when offered.
