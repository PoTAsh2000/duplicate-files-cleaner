
# Duplicate Files Cleaner

### Disclamer
Look, I made this script because my girlfriend's parents handed me three hard drives—each with a ridiculous number of partitions—and expected me to sort through their digital junkyard. They've got files duplicated everywhere, like 200 GB of ancient photos copied across four different directories or partitions for no good reason. I copied everything to one spot on my desktop to make sense of it while keeping the original drives as backups in case my script f's up. They don't need them anymore anyway because they have a new desktop (which I also had to make for them). This tool simply helps by spotting and nuking those repeated files so I can peacefully sort the rest of the files...

### What It Does
* At a high level, the script walks through a directory you point it at, calculates a unique hash for each file, and if it sees the same hash again, it deletes the duplicate. No mercy for the repeats that are wasting space. It's built in Go because I needed something fast to handle this chaos without waiting forever. And I wanted to try out Go anyway.
* The script will spit out some logs so you can see what's happening.
After it's done, manually review what's left—because blindly trusting a script to delete stuff is asking for trouble.

### Warnings
* Back up everything first!. This deletes files for real. If something goes wrong, don't blame me.
* It doesn't handle symlinks or special files. And it wasn't made for system files or anything, mainly just for images, videos, old email backups, Excel files, etc, etc, you know it the type of things non-tech people store on their desktop while instantly forgetting about them.
