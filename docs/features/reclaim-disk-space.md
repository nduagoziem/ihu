# Reclaim Disk Space

[ihu documentation](../../README.md) / System and storage

Deleting files inside WSL can free space in Linux without making the distro's `ext4.vhdx` file
smaller on Windows. **Reclaim Disk Space** compacts that file. It doesn't find or delete unwanted files.

> [!WARNING]
> Save work in **all** WSL distributions, including editors, terminals, and services outside ihu.
> Reclamation runs `wsl --shutdown`, which stops every running distribution, not just the selected
> one. Back up important data first. ihu can restart its own background shell, not your previous jobs.

## Before you start

Select the intended [distro](distros-and-users.md). ihu normally finds its disk from the distro's
Windows registration. If that lookup fails, it falls back to the first Store-installed `ext4.vhdx`
it finds. With multiple distros, don't proceed if you're unsure the registration identifies the right disk.

## Run the cleaner

1. Click **Reclaim Disk Space** in the top bar. Read the confirmation and check the distro name.
   Choose **Cancel** if you're not ready.
2. Click **Reclaim space**. ihu attempts to trim unused blocks inside Linux with `fstrim`, shuts
   down WSL, and asks Windows DiskPart to compact the virtual disk.
3. Approve the **Windows administrator (UAC)** prompt to allow compaction. The Linux **Super User**
   toggle is not a substitute. Leave ihu open: the other controls are locked and there is no cancel
   button while reclamation runs.
4. Compare **Before**, **After**, and **Saved**, then click **Done**. These are sizes of the Windows
   disk file. `0 B` saved can simply mean there were no blocks to reclaim.

If the operation fails, read the error before choosing **Try again**. For a locked disk, first close
anything that might immediately restart WSL. You can also choose **Close** without retrying.
