# System Stats

[ihu documentation](../../README.md) / System and storage

Click **System Stats** (the eye in the top bar) to take a snapshot. The card names the distribution
and kernel and shows when it took the reading. Close and reopen it for a new sample; it doesn't
refresh continuously while open.

![System Stats showing CPU, memory, disk use, architecture, and the time of the sample](../images/system-stats.png)

| Reading | What it measures |
| --- | --- |
| **CPU** | The share of CPU time spent busy between two samples from `/proc/stat`. |
| **Memory** | The percentage of Linux memory in use, excluding memory Linux reports as available. |
| **Disk** | The percentage of the Linux root filesystem (`/`) in use, as reported by `df -P /`. |
| **Architecture** and **Timestamp** | The machine architecture and the local time of the snapshot. |

The measurements come from ihu's background shell in the **Windows default distro**. Switching the
[Distro selector](distros-and-users.md) changes file operations and new terminals, not this data source.
If the shell or a measurement is unavailable, the card can show `unknown` or `0%`.

Low Linux disk usage doesn't mean Windows has already recovered the space occupied by the virtual
disk. See [Reclaim Disk Space](reclaim-disk-space.md) for that separate operation.
