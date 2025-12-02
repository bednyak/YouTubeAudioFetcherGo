import "./style.css";
import { FetchAudioFromVideo, ChooseFolder, Quit } from "../wailsjs/go/main/App";

// Elements
const urlInput = document.getElementById("url");
const folderInput = document.getElementById("folder");
const fetchBtn = document.getElementById("fetchBtn");
const cancelBtn = document.getElementById("cancelBtn");
const browseBtn = document.getElementById("browseBtn");
const statusLabel = document.getElementById("status");
const progressBar = document.getElementById("progress");

// Select output folder (native dialog via Go)
browseBtn.addEventListener("click", async () => {
    try {
        const folder = await ChooseFolder();
        if (folder) folderInput.value = folder;
    } catch (err) {
        console.error(err);
        alert("Error selecting folder:\n" + err);
    }
});

// Fetch audio from video
fetchBtn.addEventListener("click", async () => {
    const url = urlInput.value.trim();
    const folder = folderInput.value.trim();

    if (!url) {
        alert("Please enter YouTube URL");
        return;
    }
    if (!folder) {
        alert("Please select output folder");
        return;
    }

    fetchBtn.disabled = true;
    browseBtn.disabled = true;
    statusLabel.innerText = "Fetching...";
    progressBar.style.display = "block";

    try {
        const result = await FetchAudioFromVideo(url, folder);
        console.log("[yt-dlp output]:\n" + result);
        alert("Audio has been fetched and converted to MP3.");
    } catch (err) {
        console.error(err);
        alert("Error:\n" + err);
    } finally {
        fetchBtn.disabled = false;
        browseBtn.disabled = false;
        statusLabel.innerText = "";      // прибрали "Idle"
        progressBar.style.display = "none";
    }
});

// Cancel = close the program
cancelBtn.addEventListener("click", async () => {
    try {
        await Quit();
    } catch (err) {
        console.error("Quit failed:", err);
    }
});
