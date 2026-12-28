package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/xylecara/xgem/configs"
)

func Initialize(home string) error {
	bt := "`"

	html := `<!DOCTYPE html>
<html>
    <head>
		<meta charset="UTF-8">
        <title>xgem</title>
        <link rel="stylesheet" href="style.css" type="text/css">
    </head>

    <body>
        <video controls>
            <source id="videoSource" src="http://localhost:4321/stream/" type="video/mp4">
            Your web browser does not support video playing
        </video>

        <script src="script.js"></script>
        <script src="video-end-checker.js"></script>
    </body>
</html>
`

	css := `body {
    background-color: rgb(45, 45, 45);
    display: flex;

    flex-direction: column;
    gap: 10px;
    justify-content: center;
    align-items: center;
    min-height: 100vh;
}

video {
    max-width: 100%;
    height: auto;
}`

	script := `const source = document.getElementById("videoSource");
const activeVideo = document.querySelector("video");

source.src = ` + bt + `http://localhost:4321/stream?t=${Date.now()}` + bt + `;
activeVideo.load();

const handlers = {
    ps: () => {
        if (!activeVideo.paused) activeVideo.pause();
    },
    
    pl: () => {
        if (activeVideo.paused) activeVideo.play().catch(() => {});
    },
    
    f: () => {
        activeVideo.currentTime += 5;
    },

    rw: () => {
        activeVideo.currentTime = Math.max(0, activeVideo.currentTime - 5);
    },

    rp: () => {
        activeVideo.currentTime = 0;
    },

    rl: () => {
        source.src = ` + bt + `http://localhost:4321/stream?t=${Date.now()}` + bt + `;
        activeVideo.load();
        activeVideo.play().catch(() => {});
    },
}

function connectEvents() {
    const events = new EventSource("http://localhost:4321/command/");

    events.onmessage = (e) => {
        try {
            const { command } = JSON.parse(e.data);
            handlers[command]?.();
        } catch (err) {
            console.error("Invalid event payload: ", err);
        }
    };
    
    events.onerror = (err) => {
        console.error("SSE connection error: ", err);
    };
}

connectEvents();
`

	videoEndChecker := `const video = document.querySelector("video")

video.addEventListener("ended", () => {
    fetch("http://localhost:4321/videoFinished",
        {
        method: "POST",
        headers: {"Content-Type": "appliication/json"},
        body: JSON.stringify({isFinished: true})
        }
    )
});`

	frontEndDir := filepath.Join(home, ".xgem", "front-end")

	err := os.MkdirAll(frontEndDir, 0755)
	if err != nil {
		return err
	}

	jsonPath := filepath.Join(home, ".xgem", "configs.json")
	htmlPath := filepath.Join(frontEndDir, "index.html")
	cssPath := filepath.Join(frontEndDir, "style.css")
	scriptPath := filepath.Join(frontEndDir, "script.js")
	videoEndCheckerPath := filepath.Join(frontEndDir, "video-end-checker.js")
	frontEndFiles := map[string]string {
		html: htmlPath,
		css: cssPath,
		script: scriptPath,
		videoEndChecker: videoEndCheckerPath,
	}

	for file, path := range frontEndFiles {
		err := os.WriteFile(path, []byte(file), 0644)
		if err != nil {
			return fmt.Errorf("Couldn't build %s \n err: %w", path, err)
		}
	}

	userConfigs := configs.Configs{
		UserBrowser: "firefox",
		Autoplay: false,
		PlaylistMode: "audio",
		CustomBrowserPath: "unused",
	}

	if err := configs.Write(jsonPath, &userConfigs); err != nil {
		return err
	}

	fmt.Println("All done!, check your initialized settings with \"xgem settings\" and the \"display\" or \"d\" command.")

	return nil
}
