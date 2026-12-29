# xgem
**A simple terminal based media player**

xgem is a terminal based media player I made in go so that when playing tracks or watching AJ's Life episodes, I can just call xgem and the media file I want to listen to or watch.

## How to Install

I have provided the xgem binaries for various OSes and architecture in the github releases. You can also get the program by running `go install github.com/xylecara/xgem@latest`. this will work regardless of OS as long as you have go installed in your machine. If not, follow these guides:

### Windows
- Download the zip file, extract app.exe, and either run it from a folder or add that folder to User/System `PATH`.

### MacOS
- Download the matching zip file to your OS and architecture, extract it, and move the binary to a `PATH` directory(It can be either `usr/local/bin` or `~/.local/bin`).

### Linux
- Download the zip file, extract it, use `chmod +x` if permission is needed, and move to either `/usr/local/bin` if you want system wide use or `~/.local/bin` if you only want user level usage.

## How to Use
xgem is pretty simple, first you just run `xgem init`, run `xgem settings` and check the configs with `display` or `d` to display the current configs, change it to your liking and you are good to use it.

Here are some extra tips though:
- Place all audio or video files in one directory/folder and call it as an argument in xgem to play an entire playlist instead of using `xgem playlist` and manually putting in each file.
- Use `h` or `help` on any player if you get lost.
- Always include the extension of your file, xgem needs to know whether it is an .mp4 or a .ogg file of course.

## Features
Well it's a pretty simple thing as it just plays audio and video via gopxl/beep and whatever web browser is sitting in your machine at the moment so don't expect any fancy features or anything.

It does support these extensions:
### Audio
- .wav
- .mp3
- .ogg
- .flac(This one may sound buggy)

### Video
- .mp4
- .webm

## XYLEWARE EXTRAS!
Alright, you maybe asking: "Why is this written in Go and not Rust or C++?" or "Why does it use a web browser to render videos?" All I can say is that Go is a very well written language that is very easy to work with, Go works really well with web technologies(plus I am learning how to make backends so I took that opportunity), and well I specifically made xgem so that I dont have to whip out vlc to play songs or watch AJ's Life episodes I have animated so I just took whatever tool I liked and fit in with my workflow.

Other than that, I have only tested this on a Linux machine with Firefox so xgem might not work too well on other setups. If you do encounter bugs, feel free to issue it here on github so that I can quickly fix it or contribute to it directly.

\- XYLEWARE@2026 